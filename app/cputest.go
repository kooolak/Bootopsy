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

// workUnit is a fixed computation mixing integer, hash and floating-point
// work. Every healthy core returns the same value, so any difference is a fault.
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
	verify, heat := 20*time.Second, 70*time.Second
	if j.Mode == "full" {
		verify, heat = 2*time.Minute, 10*time.Minute
	}
	total := (verify + heat).Seconds()
	start := time.Now()
	base := getLive()
	hbase := base.Throttle

	sampleCtx, stopSampling := context.WithCancel(ctx)
	defer stopSampling()
	var maxTemp, watt float64
	var heatMHz []float64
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
				heatMHz = append(heatMHz, l.CPUMHz)
			}
			j.set(func() {
				j.Samples = append(j.Samples, Sample{t, l.CPUTemp, l.CPUMHz, l.CPUWatt})
				j.Progress = min(t/total, 0.99)
			})
		}
	}()

	// Phase 1: each logical core repeats a computation with a known answer.
	j.phase(0, "Checking each core's calculations", "بررسی درستی محاسبات هر هسته")
	n := runtime.NumCPU()
	want := workUnit()
	bad := make([]atomic.Int64, n)
	var ops atomic.Int64
	vctx, cancel := context.WithTimeout(ctx, verify)
	var w sync.WaitGroup
	for c := 0; c < n; c++ {
		w.Add(1)
		go func() {
			defer w.Done()
			pin(c) // the thread is discarded with the goroutine
			for vctx.Err() == nil {
				if workUnit() != want {
					bad[c].Add(1)
				}
				ops.Add(1)
			}
		}()
	}
	w.Wait()
	cancel()
	faulty := []string{}
	for c := range bad {
		if bad[c].Load() > 0 {
			faulty = append(faulty, fmt.Sprint(c))
		}
	}

	// Phase 2: heaviest vector load, to see cooling and sustained speed.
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
	stopSampling()
	wg.Wait()
	if len(heatMHz) > 6 {
		heatMHz = heatMHz[len(heatMHz)/2:] // settled half
	}
	sum := 0.0
	for _, v := range heatMHz {
		sum += v
	}
	throttled := getLive().Throttle - hbase
	limit, baseMHz, sustained := cpuTempLimit(), float64(readCPU().BaseMHz), 0.0
	if len(heatMHz) > 0 {
		sustained = math.Round(sum / float64(len(heatMHz)))
	}
	j.set(func() {
		j.Metrics["cores"], j.Metrics["maxTemp"], j.Metrics["maxWatt"] = n, maxTemp, watt
		j.Metrics["throttle"], j.Metrics["checks"] = throttled, ops.Load()
		j.Metrics["tempLimit"] = limit
		if sustained > 0 {
			j.Metrics["sustainedMHz"] = sustained
		}
		if len(faulty) > 0 {
			j.Verdict.add("bad", "Core %s calculates wrongly. The processor or motherboard is faulty.", "هسته %s جواب محاسبات را اشتباه می‌دهد. پردازنده یا برد مشکل دارد.", strings.Join(faulty, ", "))
		} else if stressFailed {
			j.Verdict.add("bad", "The processor gave a wrong result under full load.", "پردازنده زیر فشار کامل، نتیجه اشتباه داد.")
		} else {
			j.Verdict.add("ok", "All %d threads calculated correctly under load.", "همه %d رشته پردازشی زیر فشار، درست محاسبه کردند.", n)
		}
		j.Verdict.merge(heatVerdict(maxTemp, limit, sustained, baseMHz))
	})
}

// heatVerdict judges cooling. Modern processors are built to run close to their
// limit at full load, so a high temperature alone is not a fault. It is one when
// the processor also cannot hold its rated base speed.
func heatVerdict(maxTemp, limit, sustained, baseMHz float64) Verdict {
	var v Verdict
	switch {
	case maxTemp < limit-5:
	case baseMHz > 0 && sustained > 0 && sustained < baseMHz*0.9:
		v.add("watch", "Reached %.0f °C and slowed to %.1f GHz, below its rated %.1f GHz. Check the fan and thermal paste.",
			"دما به %.0f درجه رسید و سرعت تا %.1f گیگاهرتز افت کرد، کمتر از سرعت پایه %.1f گیگاهرتز. فن و خمیر حرارتی را چک کنید.", maxTemp, sustained/1000, baseMHz/1000)
	case baseMHz == 0:
		v.add("watch", "Reached %.0f °C under load, close to its limit. Listen to the fan and check that air flows freely.",
			"دما زیر فشار به %.0f درجه رسید که نزدیک حد مجاز است. صدای فن و مسیر هوا را چک کنید.", maxTemp)
	default:
		v.add("ok", "Peaked at %.0f °C under load (limit %.0f °C) and still held its rated speed.",
			"دما زیر فشار به %.0f درجه رسید (حد مجاز %.0f) و سرعت پایه حفظ شد.", maxTemp, limit)
	}
	return v
}
