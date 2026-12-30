package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func TestEraseLocks(t *testing.T) {
	// The drives below are made up. The machine that runs the test may have a real, mounted nvme0n1.
	defer func(f string) { fixture = f }(fixture)
	fixture = t.TempDir()
	disk := Disk{Name: "nvme0n1", Kind: "nvme", Model: "M", Serial: "s4em-nx0r", Bytes: 512e9}
	other := Disk{Name: "sda", Kind: "hdd", Model: "H", Serial: "WD12345678", Bytes: 1e12}
	stick := Disk{Name: "sdb", Kind: "usb", Serial: "USB12345", Bytes: 32e9, Boot: true}
	disks, now := []Disk{disk, other, stick}, time.Now()
	e := &eraser{waiting: map[string]request{}}
	refused := func(why string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("allowed: %s", why)
		}
	}
	ask := func() string {
		t.Helper()
		k, err := e.ask("nvme0n1", true, disks, "sdb", now)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	const phrase = "ERASE NX0R"
	later := now.Add(10 * time.Second)
	_, err := e.ask("nvme0n1", false, disks, "sdb", now)
	refused("without the start menu entry", err)
	_, err = e.ask("sdb", true, disks, "sdb", now)
	refused("the app's own stick", err)
	_, err = e.ask("nvme0n1", true, disks, "", now)
	refused("own drive unknown", err)
	_, err = e.ask("nvme0n1", true, disks, "nvme0n1", now)
	refused("started from this drive", err)
	_, err = e.ask("sdz", true, disks, "sdb", now)
	refused("a drive that is not there", err)
	_, err = e.confirm("", phrase, true, true, disks, "sdb", later)
	refused("without a key", err)

	k := ask()
	_, err = e.confirm(k, phrase, true, false, disks, "sdb", later)
	refused("second step without the start menu entry", err)
	_, err = e.confirm(k, phrase, true, true, disks, "sdb", now.Add(time.Second))
	refused("too quickly", err)
	_, err = e.confirm(k, "ERASE 5678", true, true, disks, "sdb", later)
	refused("the phrase of another drive", err)
	_, err = e.confirm(k, "erase nx0r", true, true, disks, "sdb", later)
	refused("a sloppy phrase", err)
	_, err = e.confirm(k, phrase, false, true, disks, "sdb", later)
	refused("without the tick", err)
	if d, err := e.confirm(k, phrase, true, true, disks, "sdb", later); err != nil || d.Serial != disk.Serial {
		t.Errorf("the right steps were refused: %v", err)
	}
	_, err = e.confirm(k, phrase, true, true, disks, "sdb", later)
	refused("a key used twice", err)
	k = ask()
	_, err = e.confirm(k, phrase, true, true, disks, "sdb", now.Add(4*time.Minute))
	refused("a key that is too old", err)
	old := ask()
	ask()
	_, err = e.confirm(old, phrase, true, true, disks, "sdb", later)
	refused("the key of an earlier choice", err)
	k = ask()
	swapped := disk
	swapped.Serial = "OTHERNX0R"
	_, err = e.confirm(k, phrase, true, true, []Disk{swapped}, "sdb", later)
	refused("a drive swapped in between", err)
}

func TestEraseNeedsAnIdleMachine(t *testing.T) {
	r := &Runner{jobs: map[string]*Job{}, current: &Job{Kind: "ram"}}
	if r.erase(Disk{Name: "sda"}, "quick") {
		t.Error("erasing started during a test")
	}
}

func TestErasePhraseWithoutSerial(t *testing.T) {
	if p := erasePhrase(Disk{Bytes: 256e9}); p != "ERASE 256GB" {
		t.Error(p)
	}
}

type badDrive struct {
	*os.File
	from, to int64
	lies     bool // says that it wrote, but did not
}

func (b badDrive) WriteAt(p []byte, at int64) (int, error) {
	if at < b.to && at+int64(len(p)) > b.from {
		if b.lies {
			return len(p), nil
		}
		return 0, errors.New("I/O error")
	}
	return b.File.WriteAt(p, at)
}

func TestWiper(t *testing.T) {
	const size = 41<<20 + 512*3
	secret := bytes.Repeat([]byte("very secret data"), size/16+1)[:size]
	for _, c := range []struct {
		name        string
		flash, lies bool
		from, to    int64
		unwritten   int64
	}{{name: "hard drive"}, {name: "flash", flash: true}, {name: "bad place", from: 9 << 20, to: 9<<20 + 512, unwritten: 64 << 10}, {name: "drive that lies", flash: true, lies: true, from: 0, to: 20 << 20}} {
		f, _ := os.Create(t.TempDir() + "/d")
		f.Write(secret)
		old := fingerprints(context.Background(), f, size)
		if len(old) < 1000 || old.gone(f) {
			t.Fatal("old data not recognized")
		}
		w := wiper{f: badDrive{f, c.from, c.to, c.lies}, size: size, flash: c.flash, full: true, say: func(float64, Text, int) {}}
		w.run(context.Background())
		got, _ := os.ReadFile(f.Name())
		if len(got) != size {
			t.Errorf("%s: the size changed to %d", c.name, len(got))
		}
		if w.unwritten != c.unwritten || (w.wrong > 0) != c.lies {
			t.Errorf("%s: unwritten %d, wrong %d", c.name, w.unwritten, w.wrong)
		}
		if left := bytes.Count(got, []byte("very secret data")); c.to == 0 && (left > 0 || !old.gone(f)) {
			t.Errorf("%s: %d pieces of old data left", c.name, left)
		}
		if v := judgeErase(w.unwritten, w.wrong, w.checked, 0); (v.Level == "ok") != (c.to == 0) {
			t.Errorf("%s: judged %s", c.name, v.Level)
		}
	}
}

func TestStartedEraseThatStopsIsNotClean(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f, _ := os.Create(t.TempDir() + "/d")
	f.Truncate(8 << 20)
	w := wiper{f: f, size: 8 << 20, say: func(float64, Text, int) {}}
	if w.run(ctx); w.checked != 0 {
		t.Error("went on after the stop")
	}
}

// failingDrive counts the writes it refuses, and stops the erase at the first one.
type failingDrive struct {
	*os.File
	writes int
	stop   func()
}

func (d *failingDrive) WriteAt([]byte, int64) (int, error) {
	d.writes++
	d.stop()
	return 0, errors.New("I/O error")
}

func TestStopEndsTheRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f, err := os.Create(t.TempDir() + "/d")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := &failingDrive{File: f, stop: cancel}
	w := wiper{f: d, size: 8 << 20, say: func(float64, Text, int) {}}
	if w.run(ctx); d.writes != 1 || w.checked != 0 {
		t.Errorf("after the stop: %d writes, %d bytes checked", d.writes, w.checked)
	}
}

func TestStopIsKeptAndPowerComesBack(t *testing.T) {
	cancelled := false
	j := &Job{Kind: "erase", Target: "nvme0n1", State: "running", cancel: func() { cancelled = true }}
	r := &Runner{jobs: map[string]*Job{}, current: j}
	r.jobs[j.key()] = j
	state := func(why string, on, stuck bool) {
		t.Helper()
		if a, b := r.eraseState(); a != on || b != stuck || j.snapshot().Stuck != stuck {
			t.Errorf("%s: erasing %v, stuck %v", why, a, b)
		}
	}
	state("running", true, false)
	j.hold(true)
	r.stop("erase:nvme0n1")
	if !cancelled || !j.snapshot().Stopping {
		t.Error("a stop was lost while the drive erased itself")
	}
	j.stopAt = time.Now().Add(-stopPatience)
	state("the drive erases itself", true, false)
	j.heldAt = time.Now().Add(-holdPatience)
	state("the drive erases itself for too long", true, true)
	j.hold(false)
	state("a stop that takes too long", true, true)
	j.State = "stopped"
	state("stopped", false, false)
}

func TestJudgeGPU(t *testing.T) {
	for _, c := range []struct {
		s    gpuStep
		hang bool
		temp float64
		want string
	}{
		{gpuStep{Pixels: 5e8, MemoryMB: 256}, false, 70, "ok"},
		{gpuStep{Pixels: 5e8, MemoryMB: 256}, false, 100, "watch"},
		{gpuStep{Wrong: 1}, false, 70, "bad"},
		{gpuStep{MemWrong: 1}, true, 70, "bad"},
		{gpuStep{}, true, 70, "watch"},
		{gpuStep{Error: "x"}, true, 70, "unknown"},
		{gpuStep{Software: true}, false, 0, "unknown"},
		{gpuStep{Skewed: true}, false, 0, "unknown"},
	} {
		if v := judgeGPU(c.s, c.hang, c.temp, &GPU{LimitC: 100}); v.Level != c.want {
			t.Errorf("%+v: got %s", c, v.Level)
		}
	}
}

func TestJudgeNvidia(t *testing.T) {
	g := &GPU{Driver: "nouveau", Slow: true}
	if v := judgeGPU(gpuStep{Done: true, Pixels: 1e9}, false, 0, g); v.Level != "ok" || len(v.Reasons) != 2 {
		t.Errorf("a card at start-up speed must say so: %+v", v)
	}
	if v := judgeGPU(gpuStep{Done: true, Wrong: 1}, false, 0, g); v.Level != "watch" {
		t.Errorf("wrong pictures from the free driver are no proof: %+v", v)
	}
	for _, m := range []string{
		"6,1,2,-;nouveau 0000:01:00.0: gsp: rc engn:00000001 chid:24 type:13 scope:1 part:233",
		"3,1,2,-;nouveau 0000:01:00.0: fifo: fault 00 [VIRT_READ] at 0000000000000000",
		"xe 0000:03:00.0: [drm] GT0: Timedout job: seqno=1",
	} {
		if !gpuHang.MatchString(m) {
			t.Errorf("missed: %s", m)
		}
	}
	if gpuHang.MatchString("nouveau 0000:01:00.0: DRM: VRAM: 6144 MiB") {
		t.Error("start messages are no hang")
	}
}

func TestOwnPower(t *testing.T) {
	log := "<6>[ 5.1] nouveau 0000:01:00.0: NVIDIA TU117 (167000a1)\n<6>[ 5.3] nouveau 0000:01:00.0: gsp: RM version: 570.144\n"
	if !ownPower(log, "0000:01:00.0") || ownPower(log, "0000:02:00.0") || ownPower("", "0000:01:00.0") {
		t.Error("only the card whose firmware started runs at full speed")
	}
}
