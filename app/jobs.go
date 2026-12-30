package main

import (
	"context"
	"math"
	"sync"
	"time"
)

type Sample struct {
	T    float64 `json:"t"`
	Temp float64 `json:"temp"`
	MHz  float64 `json:"mhz"`
	Watt float64 `json:"watt"`
}

// Job is one running or finished test. Kind: cpu, ram, gpu, disk, battery, smart,
// and erase, which only the erase page can add.
type Job struct {
	mu       sync.Mutex
	serial   string         // of the drive that was tested
	disk     Disk           // the drive to erase, as the person chose it
	stopAt   time.Time      // when the person first asked to stop it
	heldAt   time.Time      // when NoStop was set
	NoStop   bool           `json:"noStop"`   // while a drive erases itself
	Stopping bool           `json:"stopping"` // asked to stop, but not there yet
	Stuck    bool           `json:"stuck"`    // so long that the power may be cut; only set in a snapshot
	Failed   bool           `json:"-"`        // it could not run at all
	Kind     string         `json:"kind"`
	Target   string         `json:"target"`
	Mode     string         `json:"mode"`  // quick, full
	State    string         `json:"state"` // running, done, failed, stopped
	Progress float64        `json:"progress"`
	Phase    Text           `json:"phase"`
	Started  time.Time      `json:"started"`
	Seconds  float64        `json:"seconds"`
	Verdict  Verdict        `json:"verdict"`
	Metrics  map[string]any `json:"metrics"`
	Samples  []Sample       `json:"samples"`
	Cells    []int          `json:"cells"` // per-region state for RAM and disk maps
	cancel   context.CancelFunc
}

func (j *Job) key() string { return j.Kind + ":" + j.Target }

func (j *Job) set(f func()) { j.mu.Lock(); f(); j.mu.Unlock() }

func (j *Job) phase(progress float64, en, fa string) {
	j.set(func() { j.Progress, j.Phase = math.Min(progress, 1), Text{en, fa} })
}

// hold marks the time in which a drive erases itself and cannot be stopped.
func (j *Job) hold(on bool) {
	j.set(func() { j.NoStop, j.heldAt = on, time.Now() })
}

const stopPatience = 10 * time.Second // for one write to end after a stop
const holdPatience = 2 * time.Minute  // for a drive that erases itself

// stuck says whether an erase takes so long to end that the person may switch
// the machine off all the same. j.mu held.
func (j *Job) stuck(now time.Time) bool {
	switch {
	case j.Kind != "erase" || j.State != "running":
		return false
	case j.NoStop:
		return now.Sub(j.heldAt) >= holdPatience
	}
	return j.Stopping && now.Sub(j.stopAt) >= stopPatience
}

func (j *Job) snapshot() *Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	c := &Job{Kind: j.Kind, Target: j.Target, Mode: j.Mode, State: j.State, Progress: j.Progress, Phase: j.Phase,
		Started: j.Started, Seconds: j.Seconds, Metrics: map[string]any{}, NoStop: j.NoStop, Stopping: j.Stopping, Stuck: j.stuck(time.Now())}
	c.Verdict = Verdict{j.Verdict.Level, append([]Text{}, j.Verdict.Reasons...)}
	for k, v := range j.Metrics {
		c.Metrics[k] = v
	}
	c.Samples = append([]Sample{}, j.Samples...)
	c.Cells = append([]int{}, j.Cells...)
	if j.State == "running" {
		c.Seconds = time.Since(j.Started).Seconds()
	}
	return c
}

// Runner holds the latest job per part and a queue. Tests run one at a time so
// that one test's load never distorts another's numbers.
type Runner struct {
	mu      sync.Mutex
	jobs    map[string]*Job
	queue   []*Job
	current *Job
}

var runner = &Runner{jobs: map[string]*Job{}}

func (r *Runner) add(kind, target, mode, serial string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.put(&Job{serial: serial, Kind: kind, Target: target, Mode: mode})
}

// erase adds the erasing of one drive, only if nothing else is running or waiting.
func (r *Runner) erase(d Disk, mode string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current != nil || len(r.queue) > 0 {
		return false
	}
	r.put(&Job{serial: d.Serial, disk: d, Kind: "erase", Target: d.Name, Mode: mode})
	return true
}

// erasing says whether a drive is being erased, countdown included.
func (r *Runner) erasing() bool {
	on, _ := r.eraseState()
	return on
}

// eraseState also says whether that erase is stuck.
func (r *Runner) eraseState() (on, stuck bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c := r.current; c != nil && c.Kind == "erase" {
		c.set(func() { on, stuck = c.State == "running", c.stuck(time.Now()) })
	}
	return on, stuck
}

func (r *Runner) put(j *Job) { // r.mu held
	j.State, j.Verdict, j.Metrics = "queued", Verdict{"unknown", []Text{}}, map[string]any{}
	if old := r.jobs[j.key()]; old != nil {
		if s := old.snapshot().State; s == "running" || s == "queued" {
			return
		}
	}
	r.jobs[j.key()] = j
	r.queue = append(r.queue, j)
	if r.current == nil {
		r.next()
	}
}

func (r *Runner) next() { // r.mu held
	r.current = nil
	if len(r.queue) == 0 {
		return
	}
	j := r.queue[0]
	r.queue = r.queue[1:]
	r.current = j
	ctx, cancel := context.WithCancel(context.Background())
	j.set(func() { j.State, j.Started, j.cancel = "running", time.Now(), cancel })
	go func() {
		switch j.Kind {
		case "cpu":
			testCPU(ctx, j)
		case "ram":
			testRAM(ctx, j)
		case "disk":
			testDisk(ctx, j)
		case "gpu":
			testGPU(ctx, j)
		case "erase":
			eraseDisk(ctx, j)
		case "battery":
			testBattery(ctx, j)
		case "smart":
			testSmart(ctx, j)
		}
		j.set(func() {
			j.Seconds = time.Since(j.Started).Seconds()
			switch {
			case ctx.Err() != nil:
				j.State, j.Phase, j.Stopping = "stopped", Text{"Stopped", "متوقف شد"}, false
				// Errors found before the stop still count.
				if j.Verdict.Level != "bad" && j.Kind != "erase" {
					j.Verdict = Verdict{"unknown", []Text{{"The test was stopped before it finished.", "تست پیش از پایان متوقف شد."}}}
				}
			case j.Verdict.Level == "bad" || j.Failed:
				j.State, j.Progress = "failed", 1
			default:
				j.State, j.Progress = "done", 1
			}
		})
		cancel()
		r.mu.Lock()
		r.next()
		r.mu.Unlock()
	}()
}

// keepOnly drops finished drive tests whose drive is no longer the one that was
// tested, so that a result never passes to a drive swapped in afterwards.
func (r *Runner) keepOnly(disks []Disk) {
	serial := map[string]string{}
	for _, d := range disks {
		serial[d.Name] = d.Serial
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, j := range r.jobs {
		if j.Kind != "disk" && j.Kind != "smart" {
			continue
		}
		s, here := serial[j.Target]
		if st := j.snapshot().State; st != "running" && st != "queued" && (!here || s != j.serial) {
			delete(r.jobs, k)
		}
	}
}

// stop cancels one job, or everything when key is empty. A drive that erases
// itself goes on, but the wish is kept: nothing more is written after that.
func (r *Runner) stop(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	keep := r.queue[:0]
	for _, j := range r.queue {
		if key == "" || j.key() == key {
			delete(r.jobs, j.key())
		} else {
			keep = append(keep, j)
		}
	}
	r.queue = keep
	if c := r.current; c != nil && (key == "" || c.key() == key) {
		c.set(func() {
			if !c.Stopping && c.State == "running" {
				c.Stopping, c.stopAt = true, time.Now()
			}
		})
		c.cancel()
	}
}

func (r *Runner) snapshot() map[string]*Job {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]*Job{}
	for k, j := range r.jobs {
		out[k] = j.snapshot()
	}
	return out
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
