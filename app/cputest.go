package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"syscall"
)

func pin(cpu int) {
	runtime.LockOSThread()
	var mask [16]uint64
	mask[cpu/64] = 1 << (cpu % 64)
	syscall.RawSyscall(syscall.SYS_SCHED_SETAFFINITY, 0, uintptr(len(mask)*8), uintptr(unsafe.Pointer(&mask[0])))
}

// workAnswer is the correct result of workUnit, worked out in advance on other
// machines. The processor under test is never asked to mark its own work.
const workAnswer = 0x9bd1a102d8e914c

// workUnit is a fixed computation mixing integer, hash and floating-point
// work. Every healthy core returns workAnswer, so any other value is a fault.
func workUnit() uint64 {
	var buf [4096]byte
	x := uint64(0x9E3779B97F4A7C15)
	for i := 0; i < len(buf); i += 8 {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		binary.LittleEndian.PutUint64(buf[i:], x)
	}
	for i := 0; i < 64; i++ {
		h := sha256.Sum256(buf[:])
		copy(buf[(i*32)%4096:], h[:])
	}
	const n = 48
	var a, b, c [n * n]float64
	for i := range a {
		a[i] = float64(buf[i%4096]) / 7
		b[i] = float64(buf[(i*3)%4096]) / 11
	}
	for i := 0; i < n; i++ {
		for k := 0; k < n; k++ {
			v := a[i*n+k]
			for j := 0; j < n; j++ {
				c[i*n+j] += v * b[k*n+j]
			}
		}
	}
	s := 0.0
	for _, v := range c {
		s += math.Sqrt(v)
	}
	return math.Float64bits(s) ^ binary.LittleEndian.Uint64(buf[:8])
}

func testCPU(ctx context.Context, j *Job) {
	verify, heat, hot := 14*time.Second, 70*time.Second, 6*time.Second
	if j.Mode == "full" {
		verify, heat, hot = 100*time.Second, 10*time.Minute, 20*time.Second
	}
	total := (verify + heat + hot).Seconds()
	start := time.Now()
	base := getLive()
	hbase, faults := base.Throttle, hardwareErrors()
	limits := getInventory(false).CPU.Limits

	sampleCtx, stopSampling := context.WithCancel(ctx)
	defer stopSampling()
	var maxTemp, watt float64
	var heatMHz, heatWatt []float64
	battery := false
	var heating atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for sleep(sampleCtx, time.Second) {
			l := getLive()
			t := time.Since(start).Seconds()
			maxTemp, watt = max(maxTemp, l.CPUTemp), max(watt, l.CPUWatt)
			if heating.Load() {
				heatMHz, heatWatt = append(heatMHz, l.CPUMHz), append(heatWatt, l.CPUWatt)
				battery = battery || (len(l.Batteries) > 0 && !l.AC)
			}
			j.set(func() {
				j.Samples = append(j.Samples, Sample{t, l.CPUTemp, l.CPUMHz, l.CPUWatt})
				j.Progress = min(t/total, 0.99)
			})
		}
	}()

	// Each logical core repeats a computation with a known answer, first cold and
	// again straight after the heat, when a marginal core is most likely to fail.
	n := runtime.NumCPU()
	bad := make([]atomic.Int64, n)
	var ops atomic.Int64
	checkCores := func(d time.Duration) {
		vctx, cancel := context.WithTimeout(ctx, d)
		defer cancel()
		var w sync.WaitGroup
		for c := 0; c < n; c++ {
			w.Add(1)
			go func() {
				defer w.Done()
				pin(c) // the thread is discarded with the goroutine
				for vctx.Err() == nil {
					if workUnit() != workAnswer {
						bad[c].Add(1)
					}
					ops.Add(1)
				}
			}()
		}
		w.Wait()
	}
	j.phase(0, "Checking each core's calculations", "بررسی درستی محاسبات هر هسته")
	checkCores(verify)

	// The heaviest vector load, to see cooling and sustained speed.
	stressFailed := false
	if ctx.Err() == nil {
		j.set(func() {
			j.Phase = Text{"Full load on every core, measuring cooling", "فشار کامل روی همه هسته‌ها و سنجش خنک‌کننده"}
		})
		heating.Store(true)
		c := exec.CommandContext(ctx, "stress-ng", "--cpu", fmt.Sprint(n), "--cpu-method", "matrixprod", "--verify", "--timeout", fmt.Sprintf("%ds", int(heat.Seconds())), "--temp-path", "/tmp")
		c.WaitDelay = 3 * time.Second
		c.Cancel = func() error { return c.Process.Signal(syscall.SIGINT) }
		out, err := c.CombinedOutput()
		if err != nil && ctx.Err() == nil {
			// Exit status 2 is a failed stressor (wrong result); others mean it could not run.
			if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 2 && strings.Contains(string(out), "fail") {
				stressFailed = true
			} else {
				hctx, cancel := context.WithTimeout(ctx, heat)
				var w sync.WaitGroup
				for i := 0; i < n; i++ {
					w.Add(1)
					go func() {
						defer w.Done()
						for hctx.Err() == nil {
							workUnit()
						}
					}()
				}
				w.Wait()
				cancel()
			}
		}
	}
	heating.Store(false)
	if ctx.Err() == nil {
		j.set(func() {
			j.Phase = Text{"Checking the calculations again while hot", "بررسی دوباره محاسبات در حالت داغ"}
		})
		checkCores(hot)
	}
	faulty := []string{}
	for c := range bad {
		if bad[c].Load() > 0 {
			faulty = append(faulty, fmt.Sprint(c))
		}
	}
	stopSampling()
	wg.Wait()
	settled := func(v []float64) float64 { // average of the second half
		if len(v) > 6 {
			v = v[len(v)/2:]
		}
		sum := 0.0
		for _, x := range v {
			sum += x / float64(len(v))
		}
		return sum
	}
	throttled := getLive().Throttle - hbase
	logged := max(hardwareErrors()-faults, 0)
	load := Load{MaxTemp: maxTemp, MHz: math.Round(settled(heatMHz)), Watt: round1(settled(heatWatt)), Battery: battery}
	j.set(func() {
		j.Metrics["cores"], j.Metrics["maxTemp"], j.Metrics["maxWatt"] = n, maxTemp, watt
		j.Metrics["throttle"], j.Metrics["checks"] = throttled, ops.Load()
		j.Metrics["idleTemp"], j.Metrics["tempLimit"], j.Metrics["watt"] = base.CPUTemp, limits.TempC, load.Watt
		j.Metrics["hardwareErrors"], j.Metrics["battery"] = logged, battery
		if load.MHz > 0 {
			j.Metrics["sustainedMHz"] = load.MHz
		}
		if len(faulty) > 0 {
			j.Verdict.add("bad", "Core %s calculates wrongly. The processor or motherboard is faulty.", "هسته %s جواب محاسبات را اشتباه می‌دهد. پردازنده یا برد مشکل دارد.", strings.Join(faulty, ", "))
		} else if stressFailed {
			j.Verdict.add("bad", "The processor gave a wrong result under full load.", "پردازنده زیر فشار کامل، نتیجه اشتباه داد.")
		} else {
			j.Verdict.add("ok", "All %d threads gave the known correct answers, cold and hot.", "همه %d رشته پردازشی، سرد و داغ، جواب درست و از پیش معلوم را دادند.", n)
		}
		if logged > 0 {
			j.Verdict.add("watch", "The processor logged hardware errors of its own during the test: %d. Run the full test and Memtest86+.", "پردازنده هنگام تست %d خطای سخت‌افزاری ثبت کرد. تست کامل و Memtest86+ را اجرا کنید.", logged)
		}
		j.Verdict.merge(heatVerdict(load, limits))
	})
}
