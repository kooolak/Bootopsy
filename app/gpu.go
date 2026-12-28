package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// gpuTool draws the test pictures. It is a program of its own, so that a
// graphics driver that crashes cannot take the app with it.
var gpuTool = "/opt/bench/gputest"

// gpuDrivers are the kernel drivers whose 3D side is on the stick. NVIDIA cards
// run on the free driver, nouveau.
var gpuDrivers = map[string]bool{"i915": true, "xe": true, "amdgpu": true, "radeon": true, "nouveau": true, "virtio-pci": true}

// ask puts one question to a graphics driver.
func (g *GPU) ask(request uintptr, data unsafe.Pointer) bool {
	f, err := os.OpenFile(g.Node, os.O_RDWR, 0)
	if err != nil {
		return false
	}
	defer f.Close()
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), request, uintptr(data))
	return e == 0
}

// nouveau answers a DRM_NOUVEAU_GETPARAM question.
func (g *GPU) nouveau(param uint64) uint64 {
	q := [2]uint64{param}
	if !g.ask(0xC0106440, unsafe.Pointer(&q)) {
		return 0
	}
	return q[1]
}

// ownPower tells if an NVIDIA card runs NVIDIA's own firmware, which raises the clock
// under load. Cards from Turing (GTX 16, RTX 20) on do, unless it failed to start.
func ownPower(log, slot string) bool {
	return strings.Contains(log, "nouveau "+slot+": gsp: RM version: ")
}

// kernelLog is everything the kernel still remembers since the start.
func kernelLog() string {
	b := make([]byte, 4<<20)
	n, err := syscall.Klogctl(3, b)
	if err != nil {
		return ""
	}
	return string(b[:n])
}

// ownDriver adds what only the chip's driver tells.
func (g *GPU) ownDriver() {
	if g.Node == "" || fixture != "" {
		return
	}
	switch g.Driver {
	case "nouveau":
		g.MemoryMB = int(g.nouveau(8) >> 20)
		g.Slow = !ownPower(kernelLog(), g.Slot)
	case "radeon":
		var q [3]uint64 // shared memory, own memory, the part of it that the processor sees
		if g.ask(0xC018645C, unsafe.Pointer(&q)) {
			g.MemoryMB = int(q[1] >> 20)
		}
	}
}

// details adds what the kernel knows about a graphics chip.
func (g *GPU) details(slot string) {
	dev := "/sys/bus/pci/devices/" + slot
	g.Slot = slot
	for _, n := range glob(dev + "/drm/renderD*") {
		g.Node = "/dev/dri/" + filepath.Base(n)
	}
	for _, n := range glob(dev + "/virtio*/drm/renderD*") {
		g.Node = "/dev/dri/" + filepath.Base(n)
	}
	g.Testable = g.Node != "" && gpuDrivers[g.Driver]
	if v, ok := readInt(dev + "/mem_info_vram_total"); ok {
		g.MemoryMB = int(v >> 20)
	}
	for _, f := range glob(dev + "/tile*/physical_vram_size_bytes") { // Intel Arc
		if v, err := strconv.ParseInt(readStr(f), 0, 64); err == nil {
			g.MemoryMB = int(v >> 20)
		}
	}
	g.ownDriver()
	for _, f := range glob(dev + "/hwmon/hwmon*/temp1_crit") {
		if v, ok := readInt(f); ok && v >= 60000 && v <= 130000 {
			g.LimitC = int(v / 1000)
		}
	}
}

func gpuTemp(slot string) float64 {
	for _, f := range glob("/sys/bus/pci/devices/" + slot + "/hwmon/hwmon*/temp1_input") {
		if v, ok := readInt(f); ok && v > 0 && v < 150000 {
			return float64(v) / 1000
		}
	}
	return 0
}

// gpuStep is what gputest prints; see there.
type gpuStep struct {
	Step                    string
	Progress                float64
	Done                    bool
	Renderer, Version       string
	Pixels, Wrong, MemWrong int64
	MemoryMB                int
	Rate, RateMax           float64
	Error                   string
	Reset, Skewed, Software bool
	Old                     bool
}

var gpuPhases = map[string]Text{
	"calc":   {"Drawing pictures with known answers", "کشیدن تصویرهایی با جواب معلوم"},
	"memory": {"Filling video memory and reading it back", "پر کردن حافظه گرافیک و خواندن دوباره آن"},
	"heat":   {"Full load, comparing every picture", "فشار کامل و مقایسه همه تصویرها"},
	"again":  {"Drawing the known pictures again while hot", "کشیدن دوباره تصویرهای معلوم در حالت داغ"},
}

var gpuHang = regexp.MustCompile(`(?i)gpu hang|gpu reset|ring \S+ timeout|vm_l2_protection_fault|gpu fault detected|xe \S+ .*(timedout job|engine reset|gt\d+: reset)|nouveau \S+ .*(gsp: rc |fifo: fault|errored|killed|sched_error)`)

func testGPU(ctx context.Context, j *Job) {
	var g *GPU
	for _, x := range getInventory(false).GPUs {
		if x.Slot == j.Target {
			g = &x
		}
	}
	if g == nil || !g.Testable {
		j.set(func() {
			j.Verdict.add("unknown", "This graphics card cannot be tested here.", "این کارت گرافیک اینجا قابل تست نیست.")
		})
		return
	}
	limit := 90 * time.Second
	if j.Mode == "full" {
		limit = 8 * time.Minute
	}
	// Free video memory on cards that have their own; a slice of the normal memory on others.
	mb := 256
	dev := "/sys/bus/pci/devices/" + g.Slot
	if g.MemoryMB > 0 {
		used, _ := readInt(dev + "/mem_info_vram_used")
		mb = max((g.MemoryMB-int(used>>20))*9/10, 64)
		if g.Driver == "nouveau" { // it does not say how much is in use
			mb = max(g.MemoryMB*3/4, 32)
		}
		limit += time.Duration(g.MemoryMB/100) * time.Second
	}
	j.phase(0, "Starting the graphics chip", "روشن کردن تراشه گرافیک")
	messages, stopMessages := kernelMessages()
	defer stopMessages()
	tctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	c := exec.CommandContext(tctx, gpuTool, g.Node, fmt.Sprint(mb), j.Mode)
	c.Env = append(os.Environ(), "MESA_SHADER_CACHE_DISABLE=true")
	c.WaitDelay = 3 * time.Second
	c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	pipe, err := c.StdoutPipe()
	if err == nil {
		err = c.Start()
	}
	if err != nil {
		j.set(func() {
			j.Verdict.add("unknown", "The graphics test could not start: %v", "تست گرافیک شروع نشد: %v", err)
		})
		return
	}
	var s gpuStep
	idle, hottest := gpuTemp(g.Slot), 0.0
	seen, start := time.Time{}, time.Now()
	for in := bufio.NewScanner(pipe); in.Scan(); {
		if json.Unmarshal(in.Bytes(), &s) != nil {
			continue
		}
		if time.Since(seen) < 500*time.Millisecond && !s.Done {
			continue
		}
		seen = time.Now()
		hottest = max(hottest, gpuTemp(g.Slot))
		if p, ok := gpuPhases[s.Step]; ok {
			j.phase(s.Progress, p.En, p.Fa)
		}
		j.set(func() {
			j.Samples = append(j.Samples, Sample{T: time.Since(start).Seconds(), Temp: gpuTemp(g.Slot), MHz: round1(s.Rate)})
		})
	}
	c.Wait()
	if ctx.Err() != nil {
		return
	}
	hang := s.Reset || !s.Done || gpuHang.MatchString(messages())
	j.set(func() {
		j.Metrics["renderer"], j.Metrics["driver"] = s.Renderer, s.Version
		j.Metrics["pixels"], j.Metrics["wrong"], j.Metrics["memWrong"], j.Metrics["memoryMB"] = s.Pixels, s.Wrong, s.MemWrong, s.MemoryMB
		j.Metrics["idleTemp"], j.Metrics["maxTemp"], j.Metrics["tempLimit"] = idle, hottest, g.LimitC
		j.Metrics["rate"], j.Metrics["rateMax"] = round1(s.Rate), round1(s.RateMax)
		j.Metrics["old"], j.Metrics["slow"] = s.Old, g.Slow
		j.Verdict = judgeGPU(s, hang, hottest, g)
	})
}

// judgeGPU turns the counts into a result. A wrong pixel is a fault. A hang may
// be the driver's doing, so it asks for a second look. NVIDIA's free driver is
// written without much help from the maker, so there wrong pixels do too.
func judgeGPU(s gpuStep, hang bool, hottest float64, g *GPU) (v Verdict) {
	v = Verdict{Level: "unknown", Reasons: []Text{}}
	limit := g.LimitC
	switch {
	case (s.Wrong > 0 || s.MemWrong > 0) && g.Driver == "nouveau":
		v.add("watch", "Wrong pictures: %d, wrong memory blocks: %d. The card is probably faulty, but its free Linux driver can also be the cause. Test it under load in Windows before you replace it.", "تصویر اشتباه: %d، بلوک حافظه اشتباه: %d. احتمالاً کارت خراب است، ولی درایور آزاد لینوکس هم می‌تواند علتش باشد. قبل از تعویض، در ویندوز زیر فشار امتحانش کنید.", s.Wrong, s.MemWrong)
	case s.Wrong > 0 || s.MemWrong > 0:
		if s.Wrong > 0 {
			v.add("bad", "The graphics chip draws wrong pictures. It is faulty.", "تراشه گرافیک تصویر را اشتباه می‌کشد و خراب است.")
		}
		if s.MemWrong > 0 {
			v.add("bad", "Video memory gave back wrong data in %d blocks.", "حافظه گرافیک در %d بلوک داده اشتباه برگرداند.", s.MemWrong)
		}
	case s.Error != "":
		v.add("unknown", "The graphics test could not run here: %s.", "تست گرافیک اینجا اجرا نشد: %s.", s.Error)
	case s.Software:
		v.add("unknown", "The graphics driver did not take over, so the chip was not tested. Start the app without safe graphics.", "درایور گرافیک فعال نشد و تراشه تست نشد. برنامه را بدون حالت گرافیک امن بالا بیاورید.")
	case hang:
		v.add("watch", "The graphics chip stopped responding during the test. The card or its Linux driver is at fault; test it under load in Windows too.", "تراشه گرافیک وسط تست از کار افتاد. مشکل از کارت یا درایور لینوکس آن است؛ در ویندوز هم زیر فشار امتحانش کنید.")
	case s.Skewed:
		v.add("unknown", "This chip's Linux driver gives results that cannot be judged.", "نتیجه درایور لینوکس این تراشه قابل قضاوت نیست.")
	default:
		v.add("ok", "%d million pixels and %d MB of video memory were correct, cold and hot.", "%d میلیون پیکسل و %d مگابایت حافظه گرافیک، سرد و داغ، درست بود.", s.Pixels/1e6, s.MemoryMB)
	}
	if v.Level == "ok" && g.Slow {
		v.add("ok", "The free driver runs this card only at its low start-up speed, so full load and heat were not tested. Do that in Windows.", "درایور آزاد این کارت را فقط با سرعت پایین اولیه راه می‌اندازد، پس فشار کامل و دما تست نشد. آن را در ویندوز امتحان کنید.")
	}
	if limit > 0 && hottest >= float64(limit) {
		v.add("watch", "The graphics chip reached %.0f °C, its own limit of %d °C. Check its fan and thermal paste.", "دمای تراشه گرافیک به %.0f درجه رسید که حد مجاز خودش (%d درجه) است. فن و خمیر حرارتی را چک کنید.", hottest, limit)
	}
	return v
}

// kernelMessages collects what the kernel reports from now on.
func kernelMessages() (text func() string, stop func()) {
	f, err := os.OpenFile("/dev/kmsg", os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil || fixture != "" {
		return func() string { return "" }, func() {}
	}
	f.Seek(0, 2)
	return func() string {
		var all strings.Builder
		b := make([]byte, 8192)
		for range 5000 {
			f.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
			n, err := f.Read(b)
			if err != nil && !strings.Contains(err.Error(), "broken pipe") {
				break
			}
			all.Write(b[:n])
		}
		return all.String()
	}, func() { f.Close() }
}
