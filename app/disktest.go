package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"time"
	"unsafe"
)

func aligned(n int) []byte {
	b := make([]byte, n+4096)
	o := 4096 - int(uintptr(unsafe.Pointer(&b[0]))%4096)
	return b[o : o+n]
}

// testDisk only ever opens the disk read-only; nothing on it is changed.
func testDisk(ctx context.Context, j *Job) {
	f, err := os.OpenFile("/dev/"+j.Target, os.O_RDONLY|syscall.O_DIRECT, 0)
	if err != nil {
		j.set(func() { j.Verdict.add("bad", "The drive could not be opened: %v", "دیسک باز نشد: %v", err) })
		return
	}
	defer f.Close()
	size, _ := f.Seek(0, 2)
	const cells = 400
	const block = 1 << 20
	if size < cells*block {
		j.set(func() {
			j.Verdict.add("unknown", "The drive is too small to test.", "دیسک برای تست خیلی کوچک است.")
		})
		return
	}
	buf := aligned(4 * block)
	j.set(func() { j.Cells = make([]int, cells) })
	full := j.Mode == "full"

	// Sequential speed at the start, middle and end of the disk.
	per := 3 * time.Second
	var speeds []float64
	var ioErrs int64
	for i, at := range []int64{0, size / 2, size - size/20} {
		j.phase(float64(i)*0.05, "Sequential read speed", "سرعت خواندن پیوسته")
		at = at / block * block
		t0, n := time.Now(), int64(0)
		for time.Since(t0) < per && ctx.Err() == nil && at+n+4*block <= size {
			r, err := f.ReadAt(buf, at+n)
			if err != nil {
				ioErrs++
				break
			}
			n += int64(r)
		}
		speeds = append(speeds, float64(n)/1e6/time.Since(t0).Seconds())
	}
	// Random 4K reads: what makes a machine feel fast or slow.
	j.phase(0.15, "Random read speed", "سرعت خواندن تصادفی")
	var lat []float64
	small := buf[:4096]
	for t0 := time.Now(); time.Since(t0) < per && ctx.Err() == nil; {
		s := time.Now()
		if _, err := f.ReadAt(small, rand.Int63n(size/4096)*4096); err != nil {
			// A drive that has gone away fails instantly, thousands of times a second.
			if ioErrs++; ioErrs >= 20 {
				break
			}
		}
		lat = append(lat, float64(time.Since(s).Microseconds()))
	}
	if ctx.Err() != nil {
		return
	}
	slices.Sort(lat)
	sum := 0.0
	for _, l := range lat {
		sum += l
	}
	best := slices.Max(speeds)
	j.set(func() {
		j.Metrics["readMBs"], j.Metrics["readMinMBs"] = int(best), int(slices.Min(speeds))
		j.Metrics["iops"] = int(float64(len(lat)) / (sum / 1e6))
		j.Metrics["p99ms"] = float64(int(lat[len(lat)*99/100]/10)) / 100
	})

	// Surface scan. Quick mode reads a sample from each of 400 regions.
	phase := Text{"Sampling the drive's surface", "نمونه‌برداری از سطح دیسک"}
	if full {
		phase = Text{"Reading the whole drive", "خواندن کل سطح دیسک"}
	}
	region := size / cells / block * block
	slow, covered := 0, int64(0)
	scan := time.Now()
	const sampleFor = 14 * time.Second
	slots, shift := region/(4*block), make([]int64, cells)
	for i := range shift {
		shift[i] = rand.Int63n(max(slots, 1))
	}
	// A fast drive finishes the sample early and uses the time left for more rounds.
	for i := int64(0); ctx.Err() == nil && ioErrs <= 200 && (i < cells || !full && i < cells*slots && time.Since(scan) < sampleFor); i++ {
		c := i % cells
		state := 1
		start, end := c*region, (c+1)*region
		if c == cells-1 {
			end = size / block * block
		}
		if !full {
			start += sampleSlot(i/cells, shift[c], slots) * 4 * block
			end = min(end, start+4*block)
		}
		for at := start; at < end && ctx.Err() == nil; at += 4 * block {
			s := time.Now()
			if _, err := f.ReadAt(buf[:min(4*block, end-at)], at); err != nil {
				state = 3
				ioErrs++
				if ioErrs > 200 {
					break
				}
			} else if covered += min(4*block, end-at); time.Since(s) > 600*time.Millisecond && state < 2 {
				state = 2
			}
			if full && (at/block)%64 == 0 {
				p := float64(at) / float64(size)
				j.phase(0.2+0.8*p, phase.En, phase.Fa)
				if p > 0.002 {
					j.set(func() { j.Metrics["etaSec"] = int(time.Since(scan).Seconds() / p * (1 - p)) })
				}
			}
		}
		if state == 2 {
			slow++
		}
		j.set(func() { j.Cells[c] = max(j.Cells[c], state) })
		if !full {
			done := min(float64(i)/cells, max(time.Since(scan).Seconds()/sampleFor.Seconds(), float64(i)/cells-0.02))
			j.phase(0.2+0.79*min(done, 1), phase.En, phase.Fa)
		}
	}
	j.set(func() {
		delete(j.Metrics, "etaSec")
		j.Metrics["slow"], j.Metrics["errors"] = slow, ioErrs
		pct := float64(covered) / float64(size) * 100
		j.Metrics["scannedGB"], j.Metrics["scannedPct"] = round1(float64(covered)/1e9), math.Round(pct*10)/10
		if ioErrs > 0 {
			j.Verdict.add("bad", "Unreadable places on the drive: %d. Back up the data and replace it.", "دیسک در %d نقطه خوانده نشد. از اطلاعات بکاپ بگیرید و دیسک را عوض کنید.", ioErrs)
			return
		}
		if slow > 4 {
			j.Verdict.add("watch", "Regions that were very slow to read: %d.", "%d ناحیه از دیسک خیلی کند خوانده شد.", slow)
		} else if full {
			j.Verdict.add("ok", "The whole drive was read without errors.", "کل دیسک بدون خطا خوانده شد.")
		} else {
			j.Verdict.add("ok", "A sample of %.1f GB (%.1f%% of the drive) was read without errors.", "نمونه‌ای به اندازه %.1f گیگابایت (%.1f%% از دیسک) بدون خطا خوانده شد.", float64(covered)/1e9, pct)
		}
	})
}

// sampleSlot picks which 4 MB piece of a region to read in each round. Pieces are
// spread out and none repeats within slots rounds, so coverage is counted once.
func sampleSlot(round, shift, slots int64) int64 {
	if slots < 2 {
		return 0
	}
	step := slots*618/1000 + 1
	for a, b := step, slots; ; step++ {
		for a, b = step, slots; b != 0; a, b = b, a%b {
		}
		if a == 1 {
			return (shift + round*step) % slots
		}
	}
}

// testSmart runs the disk's own short self-test and waits for its result.
func testSmart(ctx context.Context, j *Job) {
	dev := "/dev/" + j.Target
	j.phase(0.02, "Drive self-test", "تست داخلی دیسک")
	run(20*time.Second, "smartctl", "-t", "short", dev)
	type st struct {
		ATA struct {
			SelfTest struct {
				Status struct {
					Value     int    `json:"value"`
					String    string `json:"string"`
					Remaining int    `json:"remaining_percent"`
				} `json:"status"`
			} `json:"self_test"`
		} `json:"ata_smart_data"`
		NVMe struct {
			Op struct {
				Value int `json:"value"`
			} `json:"current_self_test_operation"`
			Done  int `json:"current_self_test_completion_percent"`
			Table []struct {
				Result struct {
					Value int `json:"value"`
				} `json:"self_test_result"`
			} `json:"table"`
		} `json:"nvme_self_test_log"`
	}
	t0 := time.Now()
	for sleep(ctx, 5*time.Second) {
		var s st
		json.Unmarshal([]byte(run(20*time.Second, "smartctl", "-j", "-c", "-l", "selftest", dev)), &s)
		el := time.Since(t0).Seconds()
		j.phase(min(0.95, el/130), "Drive self-test", "تست داخلی دیسک")
		ata := s.ATA.SelfTest.Status
		running := ata.Value>>4 == 15 || s.NVMe.Op.Value != 0
		if running && el < 600 {
			continue
		}
		j.set(func() {
			switch {
			case running:
				j.Verdict.add("unknown", "The drive's self-test did not finish in the expected time.", "تست داخلی دیسک در زمان مورد انتظار تمام نشد.")
			case ata.String != "":
				// 0 passed; 3 to 8 are the failure codes of the ATA standard.
				if c := ata.Value >> 4; c == 0 {
					j.Verdict.add("ok", "The drive's self-test passed.", "تست داخلی دیسک بدون خطا تمام شد.")
				} else if c >= 3 && c <= 8 {
					j.Verdict.add("bad", "The drive's self-test failed. Back up the data and replace the drive.", "تست داخلی دیسک رد شد. از اطلاعات بکاپ بگیرید و دیسک را عوض کنید.")
				} else {
					j.Verdict.add("unknown", "The drive's self-test did not complete.", "تست داخلی دیسک کامل نشد.")
				}
			case len(s.NVMe.Table) > 0:
				if r := s.NVMe.Table[0].Result.Value; r == 0 {
					j.Verdict.add("ok", "The drive's self-test passed.", "تست داخلی دیسک بدون خطا تمام شد.")
				} else if r >= 5 && r <= 7 {
					j.Verdict.add("bad", "The drive's self-test failed. Back up the data and replace the drive.", "تست داخلی دیسک رد شد. از اطلاعات بکاپ بگیرید و دیسک را عوض کنید.")
				} else {
					j.Verdict.add("unknown", "The drive's self-test did not complete.", "تست داخلی دیسک کامل نشد.")
				}
			default:
				j.Verdict.add("unknown", "This drive has no self-test.", "این دیسک تست داخلی ندارد.")
			}
		})
		return
	}
}

// testBattery measures real drain with the charger unplugged.
func testBattery(ctx context.Context, j *Job) {
	dur := 3 * time.Minute
	if j.Mode == "full" {
		dur = 10 * time.Minute
	}
	j.phase(0, "Unplug the charger", "شارژر را از دستگاه جدا کنید")
	pick := func() *Battery {
		for _, b := range readBatteries() {
			if b.Name == j.Target {
				return &b
			}
		}
		return nil
	}
	var b0 *Battery
	for wait := 0; ; wait++ {
		b := pick()
		if b != nil && !acOnline() && b.Status != "Charging" {
			b0 = b
			break
		}
		if wait > 120 {
			j.set(func() {
				j.Verdict.add("unknown", "The charger was not unplugged, so the test did not run.", "شارژر جدا نشد و تست انجام نشد.")
			})
			return
		}
		if !sleep(ctx, time.Second) {
			return
		}
	}
	if b0.Charge < 15 {
		j.set(func() {
			j.Verdict.add("unknown", "The battery is at only %.0f%%. Charge it to at least 15%% first, or the machine may turn off during the test.", "شارژ باتری فقط %.0f%% است. اول آن را دست‌کم تا 15%% شارژ کنید، وگرنه ممکن است دستگاه وسط تست خاموش شود.", b0.Charge)
		})
		return
	}
	// A steady load so that results of different machines can be compared.
	c := exec.CommandContext(ctx, "stress-ng", "--cpu", "0", "--cpu-load", "40", "--timeout", fmt.Sprintf("%ds", int(dur.Seconds())))
	c.WaitDelay = time.Second
	if c.Start() == nil {
		defer func() { c.Process.Signal(syscall.SIGINT); c.Wait() }()
	}
	t0 := time.Now()
	var watts []float64
	minV, drop, last := 99.0, 0.0, b0.Charge
	for time.Since(t0) < dur {
		if !sleep(ctx, 2*time.Second) {
			return
		}
		b := pick()
		if b == nil {
			j.set(func() {
				j.Verdict.add("bad", "The battery disconnected during the test.", "اتصال باتری وسط تست قطع شد.")
			})
			return
		}
		if acOnline() {
			j.set(func() {
				j.Verdict.add("unknown", "The charger was plugged in during the test. Run it again.", "شارژر وسط تست وصل شد. تست را دوباره اجرا کنید.")
			})
			return
		}
		if b.PowerW > 0 {
			watts = append(watts, b.PowerW)
		}
		drop, last = max(drop, last-b.Charge), b.Charge
		minV = min(minV, b.Volt)
		el := time.Since(t0)
		j.set(func() {
			j.Phase, j.Progress = Text{"Running on battery, keep the charger unplugged", "در حال مصرف باتری، شارژر را وصل نکنید"}, el.Seconds()/dur.Seconds()
			j.Samples = append(j.Samples, Sample{T: el.Seconds(), Temp: b.Charge, Watt: b.PowerW})
		})
	}
	b1 := pick()
	if b1 == nil {
		return
	}
	avg := 0.0
	for _, w := range watts {
		avg += w / float64(len(watts))
	}
	if avg == 0 {
		avg = (b0.NowWh - b1.NowWh) / time.Since(t0).Hours()
	}
	j.set(func() {
		j.Metrics["watts"], j.Metrics["minVolt"], j.Metrics["dropPct"] = round1(avg), minV, b0.Charge-b1.Charge
		if avg > 0 {
			j.Metrics["runtimeMin"] = int(b1.FullWh / avg * 60)
		}
		switch {
		case drop >= 5:
			j.Verdict.add("bad", "The charge suddenly dropped by %.0f%%; the battery cells are failing.", "درصد شارژ یک‌باره %.0f%% افت کرد؛ سلول‌های باتری خراب شده‌اند.", drop)
		case avg <= 0 && len(readBatteries()) > 1:
			j.Verdict.add("unknown", "This machine ran on its other battery during the test. Run the test again when that one is empty.", "دستگاه هنگام تست از باتری دیگرش استفاده کرد. وقتی آن یکی خالی شد، تست را تکرار کنید.")
		case avg <= 0:
			j.Verdict.add("unknown", "This machine does not report battery power use.", "این دستگاه مصرف باتری را گزارش نمی‌کند.")
		default:
			j.Verdict.add("ok", "At this load a full charge lasts about %d minutes.", "با این بار، شارژ کامل حدود %d دقیقه دوام می‌آورد.", int(b1.FullWh/avg*60))
		}
	})
}
