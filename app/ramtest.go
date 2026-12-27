package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const chunkBytes = 64 << 20

func mix(x uint64) uint64 {
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}

func fill(w []uint64, kind int, base uint64) {
	switch kind {
	case 4: // address in address: catches faulty address lines
		for i := range w {
			w[i] = base + uint64(i)
		}
	case 5:
		for i := range w {
			w[i] = mix(base + uint64(i))
		}
	case 6:
		for i := range w {
			w[i] = 1 << ((base + uint64(i)) & 63)
		}
	case 7:
		for i := range w {
			w[i] = ^(uint64(1) << ((base + uint64(i)) & 63))
		}
	default:
		v := constPattern[kind]
		for i := range w {
			w[i] = v
		}
	}
}

var constPattern = [4]uint64{0, ^uint64(0), 0xAAAAAAAAAAAAAAAA, 0x5555555555555555}

func expect(kind int, base uint64, i int) uint64 {
	n := base + uint64(i)
	switch kind {
	case 4:
		return n
	case 5:
		return mix(n)
	case 6:
		return 1 << (n & 63)
	case 7:
		return ^(uint64(1) << (n & 63))
	}
	return constPattern[kind]
}

// check returns the index of the first mismatch at or after from, or -1.
func check(w []uint64, kind int, base uint64, from int) int {
	if kind < 4 {
		v := constPattern[kind]
		for i := from; i < len(w); i++ {
			if w[i] != v {
				return i
			}
		}
		return -1
	}
	for i := from; i < len(w); i++ {
		if w[i] != expect(kind, base, i) {
			return i
		}
	}
	return -1
}

func physAddr(ptr unsafe.Pointer) uint64 {
	f, err := os.Open("/proc/self/pagemap")
	if err != nil {
		return 0
	}
	defer f.Close()
	var b [8]byte
	v := uint64(uintptr(ptr))
	if _, err := f.ReadAt(b[:], int64(v/4096*8)); err != nil {
		return 0
	}
	return (binary.LittleEndian.Uint64(b[:])&(1<<55-1))*4096 + v%4096
}

func testRAM(ctx context.Context, j *Job) {
	totalMB := meminfo("MemTotal") / 1024
	installedMB := max(totalMB, int64(getInventory(false).Memory.TotalMB))
	faults := hardwareErrors()
	freeMB := meminfo("MemAvailable") / 1024
	// Leave room for the interface; the rest is claimed for the test.
	useMB := freeMB - max(500, totalMB/20)
	kinds := []int{0, 1, 2, 3, 4, 5, 6, 7}
	passes := 1
	if j.Mode == "full" {
		passes = 3
	} else {
		kinds = []int{2, 3, 4, 5}
	}
	nChunks := int(useMB << 20 / chunkBytes)
	if nChunks < 1 {
		j.set(func() {
			j.Verdict.add("unknown", "There is not enough free memory to test.", "رم آزاد کافی برای تست وجود ندارد.")
		})
		return
	}
	j.phase(0, "Reserving memory", "رزرو کردن حافظه")
	chunks := make([][]uint64, 0, nChunks)
	defer func() {
		for _, c := range chunks {
			syscall.Munmap(unsafe.Slice((*byte)(unsafe.Pointer(&c[0])), chunkBytes))
		}
	}()
	for len(chunks) < nChunks && ctx.Err() == nil {
		if meminfo("MemAvailable")/1024 < 400 {
			break
		}
		b, err := syscall.Mmap(-1, 0, chunkBytes, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS|syscall.MAP_POPULATE)
		if err != nil {
			break
		}
		syscall.Mlock(b)
		chunks = append(chunks, unsafe.Slice((*uint64)(unsafe.Pointer(&b[0])), chunkBytes/8))
	}
	n := len(chunks)
	if n == 0 {
		j.set(func() {
			j.Verdict.add("unknown", "There is not enough free memory to test.", "رم آزاد کافی برای تست وجود ندارد.")
		})
		return
	}
	j.set(func() { j.Cells = make([]int, n); j.Metrics["testedMB"] = n * chunkBytes >> 20 })

	var errs atomic.Int64
	var flipped atomic.Uint64
	var first sync.Once
	var firstAddr uint64
	names := []Text{Text{"All zeros", "همه صفر"}, Text{"All ones", "همه یک"}, Text{"1010 pattern", "الگوی 1010"}, Text{"0101 pattern", "الگوی 0101"}, Text{"Address in address", "آدرس در آدرس"}, Text{"Random data", "داده تصادفی"}, Text{"Walking one", "یک متحرک"}, Text{"Walking zero", "صفر متحرک"}}
	steps := float64(passes * len(kinds) * 2 * n)
	var done atomic.Int64
	var bytes atomic.Int64
	t0 := time.Now()

	each := func(f func(i int)) {
		var next atomic.Int64
		var wg sync.WaitGroup
		for range runtime.NumCPU() {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for ctx.Err() == nil {
					i := int(next.Add(1)) - 1
					if i >= n {
						return
					}
					f(i)
					bytes.Add(chunkBytes)
					d := float64(done.Add(1))
					j.set(func() { j.Progress = min(d/steps, 0.99) })
				}
			}()
		}
		wg.Wait()
	}
	for pass := 0; pass < passes && ctx.Err() == nil; pass++ {
		for _, k := range kinds {
			if ctx.Err() != nil {
				break
			}
			j.set(func() {
				j.Phase = names[k]
				if passes > 1 {
					j.Phase = Text{fmt.Sprintf("Pass %d of %d: %s", pass+1, passes, names[k].En), fmt.Sprintf("دور %d از %d، %s", pass+1, passes, names[k].Fa)}
				}
				for i := range j.Cells {
					if j.Cells[i] != 3 {
						j.Cells[i] = 0
					}
				}
			})
			mark := func(i, s int) {
				j.set(func() {
					if j.Cells[i] != 3 {
						j.Cells[i] = s
					}
				})
			}
			// The whole region is written before any of it is read back, so
			// the read comes from the modules and not from the CPU cache.
			base := func(i int) uint64 { return uint64(pass)<<40 + uint64(i)*chunkBytes/8 }
			each(func(i int) { fill(chunks[i], k, base(i)); mark(i, 1) })
			each(func(i int) {
				state, found := 2, 0
				for at := check(chunks[i], k, base(i), 0); at >= 0 && found < 1000; at = check(chunks[i], k, base(i), at+1) {
					found++
					flipped.Or(chunks[i][at] ^ expect(k, base(i), at))
					first.Do(func() { firstAddr = physAddr(unsafe.Pointer(&chunks[i][at])) })
					state = 3
				}
				errs.Add(int64(found))
				mark(i, state)
			})
			if errs.Load() > 0 {
				j.set(func() { j.Metrics["errors"] = errs.Load() })
			}
		}
	}
	gbps := round1(float64(bytes.Load()) / 1e9 / time.Since(t0).Seconds())
	j.set(func() {
		mb := int64(n * chunkBytes >> 20)
		logged := max(hardwareErrors()-faults, 0)
		j.Metrics["patterns"], j.Metrics["passes"], j.Metrics["hardwareErrors"] = len(kinds), passes, logged
		j.Metrics["errors"], j.Metrics["gbps"] = errs.Load(), gbps
		j.Metrics["coverage"] = min(100, mb*100/max(installedMB, 1))
		if e := errs.Load(); e > 0 {
			j.Metrics["address"], j.Metrics["bits"] = fmt.Sprintf("0x%X", firstAddr), bits.OnesCount64(flipped.Load())
			j.Verdict.add("bad", "Memory errors found: %d. Test the modules one at a time to find the faulty one.", "%d خطا در رم پیدا شد. ماژول‌ها را تک‌تک تست کنید تا ماژول خراب مشخص شود.", e)
		} else {
			j.Verdict.add("ok", "No errors in %.1f GB, %d%% of the installed memory.", "در %.1f گیگابایت، یعنی %d%% از رم نصب‌شده، خطایی پیدا نشد.", float64(mb)/1024, min(100, mb*100/max(installedMB, 1)))
			if logged > 0 {
				j.Verdict.add("watch", "The machine corrected memory or processor errors during the test: %d. Run Memtest86+.", "دستگاه هنگام تست %d خطای رم یا پردازنده را خودش اصلاح کرد. Memtest86+ را اجرا کنید.", logged)
			}
		}
	})
}
