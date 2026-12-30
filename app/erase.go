package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	mrand "math/rand"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Erasing a drive is the only thing in this app that destroys data. Every rule
// below is checked here and not in the interface, so a slip or a fault in the
// interface cannot erase anything:
//
//   - the stick must have been started from its own entry in the start menu;
//   - only one internal drive at a time, never a USB drive, never the drive the
//     app runs from, never one that is in use, and never while a test runs;
//   - the person first asks for one drive and then types a phrase that contains
//     the end of that drive's serial number;
//   - the drive must still be the same one, by serial number and size, right
//     before the first write;
//   - a countdown runs before anything is written.

const eraseFlag = "bench.erase=1"
const eraseCountdown = 15 // seconds

func eraseAllowed() bool {
	return slices.Contains(strings.Fields(readStr("/proc/cmdline")), eraseFlag)
}

type Volume struct {
	Name  string `json:"name"`
	FS    string `json:"fs"`
	Label string `json:"label"`
	Bytes int64  `json:"bytes"`
}

type EraseTarget struct {
	Disk    Disk     `json:"disk"`
	Volumes []Volume `json:"volumes"`
	Phrase  string   `json:"phrase"`
	Blocked *Text    `json:"blocked"` // why it cannot be erased
}

var notCode = regexp.MustCompile(`[^A-Z0-9]`)

// erasePhrase is what the person has to type for this drive and no other.
func erasePhrase(d Disk) string {
	s := notCode.ReplaceAllString(strings.ToUpper(d.Serial), "")
	if len(s) < 4 {
		return fmt.Sprintf("ERASE %dGB", int64(math.Round(float64(d.Bytes)/1e9)))
	}
	return "ERASE " + s[len(s)-4:]
}

// eraseBlocked says why a drive must not be erased, or nil.
func eraseBlocked(d Disk, boot string) *Text {
	switch {
	case boot == "":
		return &Text{"The app cannot tell which drive it runs from, so it erases none.", "برنامه نمی‌داند از کدام دیسک اجرا شده، پس هیچ دیسکی را پاک نمی‌کند."}
	case d.Boot || d.Name == boot:
		return &Text{"The app runs from this drive.", "برنامه از همین دیسک اجرا شده است."}
	case d.Kind == "usb":
		return &Text{"USB drives are never erased here.", "دیسک‌های USB اینجا پاک نمی‌شوند."}
	case readStr("/sys/block/"+d.Name+"/ro") == "1":
		return &Text{"This drive is read-only.", "این دیسک فقط خواندنی است."}
	case len(glob("/sys/block/"+d.Name+"/holders/*"))+len(glob("/sys/block/"+d.Name+"/"+d.Name+"*/holders/*")) > 0:
		return &Text{"This drive is in use.", "این دیسک در حال استفاده است."}
	}
	for _, l := range strings.Split(readStr("/proc/mounts"), "\n") {
		if f := strings.Fields(l); len(f) > 1 && strings.HasPrefix(f[0], "/dev/") && parentDisk(f[0]) == d.Name {
			return &Text{"This drive is in use.", "این دیسک در حال استفاده است."}
		}
	}
	return nil
}

func volumes(disk string) []Volume {
	type node struct {
		Name, FSType, Label, PartLabel string
		Size                           int64
		Children                       []node
	}
	var tree struct{ BlockDevices []node }
	json.Unmarshal([]byte(run(8*time.Second, "lsblk", "-J", "-b", "-o", "NAME,FSTYPE,LABEL,PARTLABEL,SIZE", "/dev/"+disk)), &tree)
	out := []Volume{}
	for _, d := range tree.BlockDevices {
		list := d.Children
		if len(list) == 0 && d.FSType != "" {
			list = []node{d}
		}
		for _, c := range list {
			v := Volume{Name: c.Name, FS: c.FSType, Label: c.Label, Bytes: c.Size}
			if v.Label == "" {
				v.Label = c.PartLabel
			}
			out = append(out, v)
		}
	}
	return out
}

func eraseTargets() []EraseTarget {
	out, boot := []EraseTarget{}, bootDisk()
	for _, d := range getInventory(false).Disks {
		if d.Kind == "usb" || d.Boot {
			continue
		}
		out = append(out, EraseTarget{Disk: d, Volumes: volumes(d.Name), Phrase: erasePhrase(d), Blocked: eraseBlocked(d, boot)})
	}
	return out
}

// request is a person's wish to erase one drive, before they confirmed it.
type request struct {
	disk Disk
	at   time.Time
}

type eraser struct {
	mu      sync.Mutex
	waiting map[string]request
}

var eraseRequests = &eraser{waiting: map[string]request{}}

var errLocked = Text{"Erasing is locked. Restart, and choose the entry for erasing drives in the start menu.", "پاک‌سازی قفل است. دستگاه را ری‌استارت کنید و در منوی شروع، گزینه پاک‌سازی دیسک را انتخاب کنید."}

// ask takes the first step: it names one drive and hands out a key for it.
func (e *eraser) ask(name string, allowed bool, disks []Disk, boot string, now time.Time) (string, error) {
	if !allowed {
		return "", errLocked
	}
	for _, d := range disks {
		if d.Name != name {
			continue
		}
		if why := eraseBlocked(d, boot); why != nil {
			return "", *why
		}
		b := make([]byte, 16)
		rand.Read(b)
		key := hex.EncodeToString(b)
		e.mu.Lock()
		defer e.mu.Unlock()
		e.waiting = map[string]request{key: {d, now}} // one drive at a time
		return key, nil
	}
	return "", Text{"That drive is no longer here", "این دیسک دیگر وصل نیست"}
}

// confirm takes the second step. The key works once.
func (e *eraser) confirm(key, typed string, sure, allowed bool, disks []Disk, boot string, now time.Time) (Disk, error) {
	if !allowed {
		return Disk{}, errLocked
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	r, ok := e.waiting[key]
	switch age := now.Sub(r.at); {
	case !ok || age > 3*time.Minute || age < 0:
		delete(e.waiting, key)
		return Disk{}, Text{"This request has expired. Choose the drive again.", "مهلت این درخواست تمام شد. دیسک را دوباره انتخاب کنید."}
	case age < 5*time.Second:
		return Disk{}, Text{"Read the warning first.", "اول هشدار را بخوانید."}
	case !sure || typed != erasePhrase(r.disk):
		return Disk{}, Text{"The typed text does not match this drive.", "متنی که نوشتید با این دیسک یکی نیست."}
	}
	delete(e.waiting, key)
	for _, d := range disks {
		if d.Name == r.disk.Name {
			if why := eraseBlocked(d, boot); why != nil {
				return Disk{}, *why
			}
			if sameDisk(d, r.disk) {
				return d, nil
			}
		}
	}
	return Disk{}, errChanged
}

var errChanged = Text{"The drive changed after you chose it. Nothing was erased.", "دیسک بعد از انتخاب شما عوض شده است. چیزی پاک نشد."}

func sameDisk(a, b Disk) bool {
	return a.Name == b.Name && a.Serial == b.Serial && a.Model == b.Model && a.Bytes == b.Bytes && a.Kind == b.Kind
}

// openForErase opens a drive for writing, for this app alone: the kernel refuses
// if anything on the drive is mounted. It then makes sure that what was opened
// is the drive that the person chose.
func openForErase(want Disk) (*os.File, error) {
	f, err := os.OpenFile("/dev/"+want.Name, os.O_RDWR|syscall.O_EXCL|syscall.O_DIRECT|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		f.Close()
		return nil, err
	}
	number := fmt.Sprintf("%d:%d", st.Rdev>>8&0xfff, st.Rdev&0xff|st.Rdev>>12&0xfff00)
	size, _ := f.Seek(0, io.SeekEnd)
	now, boot := Disk{}, bootDisk()
	for _, d := range readDisks() {
		if d.Name == want.Name {
			now = d
		}
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFBLK || number != readStr("/sys/block/"+want.Name+"/dev") || size != want.Bytes || !sameDisk(now, want) || eraseBlocked(now, boot) != nil {
		f.Close()
		return nil, errChanged
	}
	return f, nil
}

func eraseDisk(ctx context.Context, j *Job) {
	d := j.disk
	fail := func(err error) {
		t, ok := err.(Text)
		if !ok {
			t = textf("Nothing was erased. The drive could not be opened: %v", "چیزی پاک نشد. دیسک باز نشد: %v", err)
		}
		j.set(func() { j.Verdict = Verdict{"unknown", []Text{t}}; j.Failed = true })
	}
	j.set(func() {
		j.Metrics["model"], j.Metrics["serial"], j.Metrics["bytes"], j.Metrics["began"] = d.Model, d.Serial, d.Bytes, ""
		j.Verdict = Verdict{"unknown", []Text{{"Cancelled in time. Nothing was erased.", "به‌موقع لغو شد. چیزی پاک نشد."}}}
	})
	for s := eraseCountdown; s > 0; s-- {
		j.set(func() {
			j.Metrics["countdown"] = s
			j.Phase = textf("Nothing is erased yet. Erasing starts in %d seconds", "هنوز چیزی پاک نشده. شروع پاک‌سازی تا %d ثانیه دیگر", s)
		})
		if !sleep(ctx, time.Second) {
			return
		}
	}
	j.set(func() {
		delete(j.Metrics, "countdown")
		j.Phase = Text{"Nothing is erased yet. Looking at the drive", "هنوز چیزی پاک نشده. در حال بررسی دیسک"}
	})
	if len(readBatteries()) > 0 && !acOnline() {
		fail(Text{"Nothing was erased. Connect the charger first, so that the machine cannot turn off part way.", "چیزی پاک نشد. اول شارژر را وصل کنید تا دستگاه وسط کار خاموش نشود."})
		return
	}
	f, err := openForErase(d)
	if err != nil {
		fail(err)
		return
	}
	defer func() { f.Close() }()
	if ctx.Err() != nil {
		return
	}
	old := fingerprints(ctx, f, d.Bytes)
	if ctx.Err() != nil {
		return
	}

	// From here on data is lost.
	begin := time.Now()
	j.set(func() {
		j.Metrics["began"] = begin.Format("2006-01-02 15:04")
		j.Verdict = Verdict{"watch", []Text{{"Erasing was stopped part way. The drive cannot be used as it is, but old data can still be on it. Erase it again.", "پاک‌سازی نیمه‌کاره متوقف شد. دیسک در این حالت قابل استفاده نیست، ولی هنوز ممکن است داده قدیمی روی آن باشد. دوباره پاکش کنید."}}}
	})
	flash := d.Kind != "hdd"
	say := func(p float64, t Text, eta int) {
		j.set(func() { j.Progress, j.Phase, j.Metrics["etaSec"] = p, t, eta })
	}
	if d.Kind == "nvme" && canFormat(d.Name) {
		j.set(func() {
			j.Progress, j.Phase = 0.05, Text{"The drive is erasing itself. This cannot be stopped", "دیسک در حال پاک کردن خودش است و نمی‌شود متوقفش کرد"}
		})
		j.hold(true)
		f.Close()
		fctx, cancel := context.WithTimeout(context.Background(), 4*time.Hour)
		c := exec.CommandContext(fctx, "nvme", "format", "/dev/"+d.Name, "--ses=1", "--force", "--timeout=14000000")
		ferr := c.Run()
		cancel()
		settle()
		f, err = openForErase(d)
		j.hold(false)
		if err != nil {
			j.set(func() {
				j.Verdict = Verdict{"bad", []Text{{"The drive did not come back after erasing itself. Restart the machine and erase it again.", "دیسک بعد از پاک کردن خودش برنگشت. دستگاه را ری‌استارت کنید و دوباره پاکش کنید."}}}
			})
			return
		}
		if ferr == nil && old.gone(f) {
			b := wiper{f: f, size: d.Bytes, full: j.Mode == "full", say: say}
			b.verify(ctx, 0.2) // it must be empty now; anything else is overwritten
			if ctx.Err() == nil && b.wrong == 0 {
				j.set(func() { j.Metrics["method"] = "format"; delete(j.Metrics, "etaSec") })
				finishErase(j, f, d, begin, 0, b.checked, 0)
				return
			}
			if ctx.Err() != nil {
				j.set(func() {
					delete(j.Metrics, "etaSec")
					j.Verdict = Verdict{"watch", []Text{{"The drive erased itself, but you stopped before the result was checked. Erase it again to be sure.", "دیسک خودش را پاک کرد، ولی پیش از بررسی نتیجه متوقفش کردید. برای اطمینان دوباره پاکش کنید."}}}
				})
				return
			}
		}
	}
	w := wiper{f: f, size: d.Bytes, flash: flash, full: j.Mode == "full", say: say}
	w.run(ctx)
	j.set(func() { delete(j.Metrics, "etaSec") })
	if ctx.Err() != nil {
		return
	}
	j.set(func() { j.Metrics["method"] = map[bool]string{true: "random", false: "zeros"}[flash] })
	if flash { // tells the drive that every block is free, so it clears them in its own time
		f.Sync()
		var span = [2]uint64{0, uint64(d.Bytes)}
		_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), 0x1277, uintptr(unsafe.Pointer(&span[0]))) // BLKDISCARD
		j.set(func() { j.Metrics["trimmed"] = e == 0 })
		// Without that, random data stays at the start, where a partition table is expected.
		zero := aligned(4 << 20)
		f.WriteAt(zero, 0)
		f.WriteAt(zero, d.Bytes-4<<20)
	}
	finishErase(j, f, d, begin, w.unwritten, w.checked, w.wrong)
}

func finishErase(j *Job, f *os.File, d Disk, begin time.Time, unwritten, checked, wrong int64) {
	f.Sync()
	syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), 0x125F, 0) // BLKRRPART: forget the old partitions
	hidden := hiddenArea(d)
	j.set(func() {
		j.Metrics["unwrittenMB"], j.Metrics["checkedMB"] = round1(float64(unwritten)/1e6), round1(float64(checked)/1e6)
		j.Metrics["wrongMB"], j.Metrics["ended"], j.Metrics["hiddenGB"] = round1(float64(wrong)/1e6), time.Now().Format("2006-01-02 15:04"), hidden
		j.Metrics["minutes"] = round1(time.Since(begin).Minutes())
		j.Verdict = judgeErase(unwritten, wrong, checked, hidden)
	})
}

func judgeErase(unwritten, wrong, checked int64, hiddenGB float64) (v Verdict) {
	v = Verdict{Level: "unknown", Reasons: []Text{}}
	if unwritten > 0 || wrong > 0 {
		v.add("bad", "Parts of the drive could not be erased (%.1f MB). If its data was sensitive, destroy the drive.", "بخش‌هایی از دیسک پاک نشد (%.1f مگابایت). اگر داده‌اش حساس بوده، خود دیسک را نابود کنید.", math.Max(float64(unwritten+wrong)/1e6, 0.1))
	} else {
		v.add("ok", "The whole drive was erased. %.0f MB of it was read back and held no old data.", "کل دیسک پاک شد. %.0f مگابایت از آن دوباره خوانده شد و داده قدیمی نداشت.", math.Max(float64(checked)/1e6, 1))
	}
	if hiddenGB > 0 {
		v.add("watch", "The drive has a hidden area of %.1f GB that was not erased.", "دیسک %.1f گیگابایت ناحیه پنهان دارد که پاک نشد.", hiddenGB)
	}
	return v
}

func settle() {
	run(30*time.Second, "udevadm", "settle", "--timeout=25")
	time.Sleep(time.Second)
}

// canFormat asks an NVMe drive whether it can erase itself. A drive split into
// several parts is overwritten instead, because it might erase the others too.
func canFormat(name string) bool {
	ctrl, _, _ := strings.Cut(strings.TrimPrefix(name, "nvme"), "n")
	if len(glob("/sys/block/nvme"+ctrl+"n*")) != 1 {
		return false
	}
	var id struct{ OACS int }
	return json.Unmarshal([]byte(run(10*time.Second, "nvme", "id-ctrl", "-o", "json", "/dev/nvme"+ctrl)), &id) == nil && id.OACS&2 != 0
}

var maxSectors = regexp.MustCompile(`max sectors\s*=\s*(\d+)/(\d+)`)

// hiddenArea finds space that an old hard drive keeps out of sight (HPA), in GB.
func hiddenArea(d Disk) float64 {
	if d.Kind != "hdd" && d.Kind != "ssd" {
		return 0
	}
	m := maxSectors.FindStringSubmatch(run(10*time.Second, "hdparm", "-N", "/dev/"+d.Name))
	if m == nil {
		return 0
	}
	var seen, all int64
	fmt.Sscan(m[1], &seen)
	fmt.Sscan(m[2], &all)
	return round1(float64(max(all-seen, 0)) * 512 / 1e9)
}

// marks remembers pieces of the old data, to prove that they are gone.
type marks map[int64][]byte

const piece = 4096

func fingerprints(ctx context.Context, f io.ReaderAt, size int64) marks {
	m := marks{}
	b := aligned(piece)
	at := []int64{0, piece, size/piece*piece - piece}
	for range 2000 {
		at = append(at, mrand.Int63n(size/piece)*piece)
	}
	for _, o := range at {
		if ctx.Err() != nil {
			break
		}
		if _, err := f.ReadAt(b, o); err == nil && len(bytes.TrimLeft(b, string(b[:1]))) > 0 { // empty pieces prove nothing
			m[o] = append([]byte{}, b...)
		}
	}
	return m
}

func (m marks) gone(f io.ReaderAt) bool {
	b := aligned(piece)
	for o, was := range m {
		if _, err := f.ReadAt(b, o); err != nil || bytes.Equal(b, was) {
			return false
		}
	}
	return true
}

type wiper struct {
	f interface {
		io.ReaderAt
		io.WriterAt
		Sync() error
	}
	size        int64
	flash, full bool
	say         func(progress float64, t Text, eta int)

	base                      []byte
	unwritten, checked, wrong int64
	bad                       map[int64]bool // chunks with unwritten places
}

const chunk = 4 << 20

// content is what belongs at one place: zeros on a hard drive, and data that
// cannot be compressed or merged on flash.
func (w *wiper) content(b []byte, at int64) {
	if !w.flash {
		return
	}
	copy(b, w.base)
	for i := 0; i+8 <= len(b); i += 512 {
		binary.LittleEndian.PutUint64(b[i:], binary.LittleEndian.Uint64(w.base[i:])^uint64(at+int64(i)))
	}
}

func (w *wiper) run(ctx context.Context) {
	w.base, w.bad = make([]byte, chunk), map[int64]bool{}
	rand.Read(w.base)
	b := aligned(chunk)
	share := 0.97
	if w.full {
		share = 0.5
	}
	t0 := time.Now()
	for at := int64(0); at < w.size && ctx.Err() == nil; at += chunk {
		part := b[:min(chunk, w.size-at)]
		w.content(part, at)
		if _, err := w.f.WriteAt(part, at); err != nil {
			w.bad[at] = true
			w.small(ctx, part, at)
			if w.unwritten > 1<<30 || errors.Is(err, syscall.ENODEV) || errors.Is(err, syscall.ENXIO) {
				w.unwritten += w.size - at - int64(len(part)) // hopeless: the rest counts as not erased
				return
			}
		}
		if at/chunk%16 == 0 {
			p := float64(at) / float64(w.size)
			eta := 0
			if el := time.Since(t0).Seconds(); el > 5 && p > 0 {
				eta = int(el/p*(1-p)) + int(el/p*(1/share-1))
			}
			w.say(p*share, Text{"Overwriting the whole drive", "بازنویسی کل دیسک"}, eta)
		}
	}
	if ctx.Err() != nil {
		return
	}
	if w.f.Sync() != nil {
		w.unwritten = max(w.unwritten, 512)
	}
	w.verify(ctx, share)
}

// small retries a failed piece in small steps, to erase all that can be. Each
// step can take a failing drive minutes, so a stop is obeyed in between.
func (w *wiper) small(ctx context.Context, part []byte, at int64) {
	const step = 64 << 10
	for o := 0; o < len(part) && ctx.Err() == nil; o += step {
		s := part[o:min(o+step, len(part))]
		if _, err := w.f.WriteAt(s, at+int64(o)); err != nil {
			w.unwritten += int64(len(s))
		}
	}
}

func (w *wiper) verify(ctx context.Context, from float64) {
	b, want := aligned(chunk), make([]byte, chunk)
	look := func(at int64, n int) {
		w.content(want, at/chunk*chunk)
		in := at % chunk
		if _, err := w.f.ReadAt(b[:n], at); err != nil || !bytes.Equal(b[:n], want[in:in+int64(n)]) {
			w.wrong += int64(n)
		}
		w.checked += int64(n)
	}
	t0, text := time.Now(), Text{"Reading back to check", "خواندن دوباره برای اطمینان"}
	if !w.full {
		const n = 3000
		for i := int64(0); i < n && ctx.Err() == nil; i++ { // one random place in each of 3000 regions
			region := max(w.size/n/piece*piece, piece)
			if at := i*region + mrand.Int63n(region/piece)*piece; at+piece <= w.size && !w.bad[at/chunk*chunk] {
				look(at, piece)
			}
			if i%50 == 0 {
				w.say(from+(1-from)*float64(i)/n, text, 0)
			}
		}
		return
	}
	for at := int64(0); at < w.size && ctx.Err() == nil; at += chunk {
		if !w.bad[at] {
			look(at, int(min(chunk, w.size-at)))
		}
		if at/chunk%16 == 0 {
			p, eta := float64(at)/float64(w.size), 0
			if p > 0 {
				eta = int(time.Since(t0).Seconds() / p * (1 - p))
			}
			w.say(from+(1-from)*p, text, eta)
		}
	}
}
