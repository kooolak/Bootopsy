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
	noStop   bool           // while a drive erases itself
	Failed   bool           `json:"-"` // it could not run at all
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

func (j *Job) snapshot() *Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	c := &Job{Kind: j.Kind, Target: j.Target, Mode: j.Mode, State: j.State, Progress: j.Progress, Phase: j.Phase,
		Started: j.Started, Seconds: j.Seconds, Metrics: map[string]any{}}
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
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.current != nil && r.current.Kind == "erase"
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
				j.State, j.Phase = "stopped", Text{"Stopped", "متوقف شد"}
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

// stop cancels one job, or everything when key is empty.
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
		busy := false
		if c.set(func() { busy = c.noStop }); !busy {
			c.cancel()
		}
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
