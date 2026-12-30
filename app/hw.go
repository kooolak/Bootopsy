package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type System struct {
	Vendor     string `json:"vendor"`
	Product    string `json:"product"`
	Serial     string `json:"serial"`
	Board      string `json:"board"`
	BIOS       string `json:"bios"`
	BIOSDate   string `json:"biosDate"`
	Laptop     bool   `json:"laptop"`
	Form       string `json:"form"`       // laptop, allinone, mini, desktop
	Virtual    bool   `json:"virtual"`    // a virtual machine, whose hardware is made up
	ClockWrong bool   `json:"clockWrong"` // the date is impossible, often an empty clock battery
	UEFI       bool   `json:"uefi"`
	SecureBoot string `json:"secureBoot"` // on, off, unknown
	TPM        string `json:"tpm"`
	SKU        string `json:"sku"`
	WinKeyTail string `json:"winKeyTail"` // last 5 characters of the firmware licence key
}

type CPU struct {
	Model   string `json:"model"`
	Sockets int    `json:"sockets"`
	Cores   int    `json:"cores"`
	Threads int    `json:"threads"`
	MaxMHz  int    `json:"maxMHz"`
	CacheKB int    `json:"cacheKB"`
	Virt    bool   `json:"virt"`
	Guest   bool   `json:"-"` // runs under a hypervisor

	CodeName  string   `json:"codeName"`
	Signature string   `json:"signature"` // family, model and stepping
	Microcode string   `json:"microcode"`
	Features  []string `json:"features"`
	Limits    Limits   `json:"limits"`
}

type DIMM struct {
	Slot   string `json:"slot"`
	SizeMB int    `json:"sizeMB"`
	Type   string `json:"type"`
	Speed  string `json:"speed"`
	Rated  string `json:"rated"` // what the module can do; Speed is what it runs at
	Form   string `json:"form"`
	Maker  string `json:"maker"`
	Part   string `json:"part"`
	Serial string `json:"serial"`
}

type Memory struct {
	TotalMB int     `json:"totalMB"`
	Slots   []DIMM  `json:"slots"`
	MaxGB   int     `json:"maxGB"`
	Verdict Verdict `json:"verdict"`
}

type Battery struct {
	Name     string   `json:"name"`
	Maker    string   `json:"maker"`
	Model    string   `json:"model"`
	Serial   string   `json:"serial"`
	Tech     string   `json:"tech"`
	Cycles   *int64   `json:"cycles"`
	DesignWh float64  `json:"designWh"`
	FullWh   float64  `json:"fullWh"`
	NowWh    float64  `json:"nowWh"`
	Health   *float64 `json:"health"`
	Charge   float64  `json:"charge"`
	Status   string   `json:"status"`
	Volt     float64  `json:"volt"`
	PowerW   float64  `json:"powerW"`
	Verdict  Verdict  `json:"verdict"`
}

type GPU struct {
	Name     string `json:"name"`
	Driver   string `json:"driver"`
	Slot     string `json:"slot"`
	Node     string `json:"-"`        // the device file to draw with
	Testable bool   `json:"testable"` // the stick has a 3D driver for it
	MemoryMB int    `json:"memoryMB"` // its own memory, 0 if it shares the machine's
	LimitC   int    `json:"limitC"`
	Slow     bool   `json:"slow"` // its driver cannot raise the clock above the start-up speed
}

type Display struct {
	Connector string  `json:"connector"`
	Name      string  `json:"name"`
	Mode      string  `json:"mode"`
	Inches    float64 `json:"inches"`
	Internal  bool    `json:"internal"`
	Year      int     `json:"year"`
	Hz        int     `json:"hz"`
}

type NIC struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"` // wifi, ethernet
	Model string `json:"model"`
	MAC   string `json:"mac"`
	Link  bool   `json:"link"`
	Speed int64  `json:"speed"`
}

type USBDev struct {
	Port string `json:"port"`
	Name string `json:"name"`
	Mbps string `json:"mbps"`
}

type Inventory struct {
	System    System    `json:"system"`
	CPU       CPU       `json:"cpu"`
	Memory    Memory    `json:"memory"`
	Disks     []Disk    `json:"disks"`
	Batteries []Battery `json:"batteries"`
	GPUs      []GPU     `json:"gpus"`
	Displays  []Display `json:"displays"`
	NICs      []NIC     `json:"nics"`
	Bluetooth bool      `json:"bluetooth"`
	Cameras   []string  `json:"cameras"`
	Audio     []string  `json:"audio"`
	Codecs    []string  `json:"codecs"`
	Touch     bool      `json:"touch"`
	Touchpad  bool      `json:"touchpad"`
}

// Verdict is the health judgement for one part. Level: ok, watch, bad, unknown.
type Verdict struct {
	Level   string `json:"level"`
	Reasons []Text `json:"reasons"`
}

var levelRank = map[string]int{"unknown": 0, "ok": 1, "watch": 2, "bad": 3}

func (v *Verdict) add(level, en, fa string, a ...any) {
	v.merge(Verdict{level, []Text{textf(en, fa, a...)}})
}

func (v *Verdict) merge(o Verdict) {
	if levelRank[o.Level] > levelRank[v.Level] {
		v.Level = o.Level
	}
	v.Reasons = append(v.Reasons, o.Reasons...)
}

func dmi(f string) string {
	s := readStr("/sys/class/dmi/id/" + f)
	switch strings.ToLower(s) {
	case "to be filled by o.e.m.", "default string", "system serial number", "system product name", "system manufacturer", "none", "not specified", "o.e.m.", "0",
		"to be filled by o.e.m", "not applicable", "n/a", "invalid", "unknown", "123456789", "0123456789", "system sku", "sku":
		return ""
	}
	return s
}

// oldestDate is 1 December 2026: this version did not exist before it.
const oldestDate = 1796083200

// machineForm tells a laptop from the rest. Firmware often gives a wrong or
// empty chassis type, so a battery, or a built-in screen with a lid, counts too.
// An all-in-one has a built-in screen as well, but no lid.
func machineForm(chassis string, battery, screen, lid bool) string {
	switch chassis {
	case "8", "9", "10", "11", "14", "30", "31", "32":
		return "laptop"
	}
	if battery || screen && lid {
		return "laptop"
	}
	switch chassis {
	case "13":
		return "allinone"
	case "35", "36":
		return "mini"
	case "", "1", "2":
		if screen {
			return "laptop"
		}
	}
	return "desktop"
}

func readSystem() System {
	s := System{Vendor: dmi("sys_vendor"), Product: dmi("product_name"), Serial: dmi("product_serial"),
		Board: strings.TrimSpace(dmi("board_vendor") + " " + dmi("board_name")), BIOS: dmi("bios_version"), BIOSDate: dmi("bios_date")}
	s.SKU = dmi("product_sku")
	// Lenovo keeps the marketing name in product_version ("ThinkPad T14 Gen 2").
	if v := dmi("product_version"); strings.EqualFold(s.Vendor, "lenovo") && v != "" {
		if s.SKU == "" || strings.Contains(s.SKU, "_MT_") {
			s.SKU = s.Product // the machine type, such as 82H8
		}
		s.Product = v
	}
	// Desktops often leave the system maker and model empty ("To be filled by
	// O.E.M."); their real identity is the motherboard, so show that instead.
	if s.Product == "" {
		s.Product = dmi("board_name")
	}
	if s.Vendor == "" {
		s.Vendor = dmi("board_vendor")
	}
	if s.Serial == "" {
		s.Serial = dmi("board_serial")
	}
	if v, ok := readInt("/sys/class/rtc/rtc0/since_epoch"); ok {
		s.ClockWrong = v < oldestDate || v > oldestDate+15*365*86400
	}
	s.UEFI = exists("/sys/firmware/efi")
	s.SecureBoot = "unknown"
	for _, f := range glob("/sys/firmware/efi/efivars/SecureBoot-*") {
		if b, err := os.ReadFile(p(f)); err == nil && len(b) >= 5 {
			s.SecureBoot = "off"
			if b[4] == 1 {
				s.SecureBoot = "on"
			}
		}
	}
	if v := readStr("/sys/class/tpm/tpm0/tpm_version_major"); v == "2" {
		s.TPM = "2.0"
	} else if v == "1" {
		s.TPM = "1.2"
	}
	if b, err := os.ReadFile(p("/sys/firmware/acpi/tables/MSDM")); err == nil {
		if m := regexp.MustCompile(`([A-Z0-9]{5}-){4}([A-Z0-9]{5})`).FindSubmatch(b); m != nil {
			s.WinKeyTail = string(m[2])
		}
	}
	return s
}

func readCPU() CPU {
	var c CPU
	cores, socks := map[string]bool{}, map[string]bool{}
	phys, vendor, sig := "0", "", map[string]int{}
	for _, line := range strings.Split(readStr("/proc/cpuinfo"), "\n") {
		k, v, _ := strings.Cut(line, ":")
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "processor":
			c.Threads++
		case "model name":
			c.Model = strings.Join(strings.Fields(strings.NewReplacer("(R)", "", "(TM)", "", " CPU", "").Replace(v)), " ")
		case "vendor_id":
			vendor = v
		case "cpu family", "model", "stepping":
			sig[strings.TrimSpace(k)], _ = strconv.Atoi(v)
		case "microcode":
			c.Microcode = v
		case "physical id":
			phys = v
			socks[v] = true
		case "core id":
			cores[phys+"/"+v] = true
		case "flags":
			f := " " + v + " "
			c.Guest = strings.Contains(f, " hypervisor ")
			c.Virt = strings.Contains(f, " vmx ") || strings.Contains(f, " svm ")
			if c.Features == nil {
				c.Features = readFlags(v)
			}
		}
	}
	c.Cores, c.Sockets = max(len(cores), 1), max(len(socks), 1)
	for _, f := range glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq/cpuinfo_max_freq") {
		if v, ok := readInt(f); ok {
			c.MaxMHz = max(c.MaxMHz, int(v/1000))
		}
	}
	if vendor != "" {
		c.Signature = fmt.Sprintf("family %d, model %d, stepping %d", sig["cpu family"], sig["model"], sig["stepping"])
	}
	if vendor == "GenuineIntel" && sig["cpu family"] == 6 {
		c.CodeName = intelNames[sig["model"]]
	}
	c.Limits = readLimits(c.Model)
	for _, d := range glob("/sys/devices/system/cpu/cpu0/cache/index*") {
		if readStr(d+"/level") == "3" {
			c.CacheKB, _ = strconv.Atoi(strings.TrimSuffix(readStr(d+"/size"), "K"))
		}
	}
	return c
}

func meminfo(key string) int64 { // kB
	for _, l := range strings.Split(readStr("/proc/meminfo"), "\n") {
		if strings.HasPrefix(l, key+":") {
			f := strings.Fields(l)
			v, _ := strconv.ParseInt(f[1], 10, 64)
			return v
		}
	}
	return 0
}

func readMemory() Memory {
	m := Memory{TotalMB: int(meminfo("MemTotal") / 1024), Slots: []DIMM{}}
	clean := func(s string) string {
		switch strings.ToLower(s) {
		case "unknown", "not specified", "none", "no dimm", "[empty]", "undefined":
			return ""
		}
		return s
	}
	installed := 0
	for _, blk := range strings.Split(run(5*time.Second, "dmidecode", "-t", "16,17"), "\n\n") {
		kv := map[string]string{}
		for _, l := range strings.Split(blk, "\n") {
			if k, v, ok := strings.Cut(strings.TrimSpace(l), ": "); ok {
				kv[k] = strings.TrimSpace(v)
			}
		}
		if strings.Contains(blk, "Physical Memory Array\n") {
			if f := strings.Fields(kv["Maximum Capacity"]); len(f) == 2 {
				n, _ := strconv.Atoi(f[0])
				if f[1] == "TB" {
					n *= 1024
				}
				m.MaxGB = max(m.MaxGB, n)
			}
		}
		if !strings.Contains(blk, "Memory Device\n") {
			continue
		}
		d := DIMM{Slot: kv["Locator"], Type: clean(kv["Type"]), Speed: clean(kv["Configured Memory Speed"]), Rated: clean(kv["Speed"]), Form: clean(kv["Form Factor"]), Maker: clean(kv["Manufacturer"]), Part: clean(kv["Part Number"]), Serial: clean(kv["Serial Number"])}
		if d.Speed == "" {
			d.Speed = clean(kv["Speed"])
		}
		if f := strings.Fields(kv["Size"]); len(f) == 2 {
			d.SizeMB, _ = strconv.Atoi(f[0])
			if f[1] == "GB" {
				d.SizeMB *= 1024
			}
		}
		installed += d.SizeMB
		m.Slots = append(m.Slots, d)
	}
	m.Verdict = Verdict{Level: "unknown", Reasons: []Text{}}
	if usable := m.TotalMB; installed > 0 {
		m.TotalMB = installed
		if usable < installed*6/10 {
			m.Verdict.add("watch", "Only %.1f of the %.1f GB installed can be used. Reseat the modules, and check how much the BIOS gives to graphics.", "فقط %.1f گیگابایت از %.1f گیگابایت رم نصب‌شده قابل استفاده است. ماژول‌ها را دوباره جا بزنید و مقدار رم گرافیک را در BIOS چک کنید.", float64(usable)/1024, float64(installed)/1024)
		}
	}
	return m
}

func psInt(dir, f string) float64 { v, _ := readInt(dir + "/" + f); return float64(v) }

func readBatteries() []Battery {
	out := []Battery{}
	for _, d := range glob("/sys/class/power_supply/*") {
		// scope=Device marks batteries of mice, pens and headsets.
		if readStr(d+"/type") != "Battery" || readStr(d+"/scope") == "Device" || readStr(d+"/present") == "0" {
			continue
		}
		b := Battery{Name: filepath.Base(d), Maker: readStr(d + "/manufacturer"), Model: readStr(d + "/model_name"),
			Serial: readStr(d + "/serial_number"), Tech: readStr(d + "/technology"), Status: readStr(d + "/status"),
			Charge: psInt(d, "capacity"), Volt: round1(psInt(d, "voltage_now") / 1e6)}
		if exists(d + "/energy_full") {
			b.DesignWh, b.FullWh, b.NowWh = psInt(d, "energy_full_design")/1e6, psInt(d, "energy_full")/1e6, psInt(d, "energy_now")/1e6
			b.PowerW = math.Abs(psInt(d, "power_now")) / 1e6
		} else {
			// Firmware that reports charge (Ah): convert at the design voltage.
			v := psInt(d, "voltage_min_design") / 1e6
			if v == 0 {
				v = psInt(d, "voltage_now") / 1e6
			}
			b.DesignWh, b.FullWh, b.NowWh = psInt(d, "charge_full_design")/1e6*v, psInt(d, "charge_full")/1e6*v, psInt(d, "charge_now")/1e6*v
			b.PowerW = math.Abs(psInt(d, "current_now")) / 1e6 * psInt(d, "voltage_now") / 1e6
		}
		// A cycle count of 0 means "not reported" on most laptops.
		if c, ok := readInt(d + "/cycle_count"); ok && c > 0 {
			b.Cycles = &c
		}
		b.Verdict = Verdict{Level: "unknown", Reasons: []Text{}}
		if b.DesignWh > 0 && b.FullWh > 0 {
			h := round1(min(b.FullWh/b.DesignWh*100, 100))
			b.Health = &h
			switch {
			case b.FullWh > b.DesignWh*1.15:
				b.Verdict.add("watch", "The battery claims %.0f%% of its original capacity, which is not possible. Its own data cannot be trusted; use the run on battery.", "باتری ظرفیتش را %.0f%% روز اول اعلام می‌کند که ممکن نیست. به اطلاعات خودش نمی‌شود اعتماد کرد؛ تست دوام را ملاک بگیرید.", b.FullWh/b.DesignWh*100)
			case h < 60:
				b.Verdict.add("bad", "The battery holds %.0f%% of its original capacity and should be replaced.", "ظرفیت باتری به %.0f%% روز اول رسیده و وقت تعویض است.", h)
			case h < 80:
				b.Verdict.add("watch", "The battery holds %.0f%% of its original capacity.", "ظرفیت باتری به %.0f%% روز اول رسیده است.", h)
			default:
				b.Verdict.add("ok", "The battery holds %.0f%% of its original capacity.", "ظرفیت باتری %.0f%% روز اول است.", h)
			}
		} else {
			b.Verdict.add("unknown", "This machine does not report the battery's original capacity.", "این دستگاه ظرفیت اولیه باتری را گزارش نمی‌کند.")
		}
		b.DesignWh, b.FullWh, b.NowWh, b.PowerW = round1(b.DesignWh), round1(b.FullWh), round1(b.NowWh), round1(b.PowerW)
		out = append(out, b)
	}
	return out
}

func acOnline() bool {
	for _, d := range glob("/sys/class/power_supply/*") {
		if t := readStr(d + "/type"); (t == "Mains" || t == "USB") && readStr(d+"/online") == "1" {
			return true
		}
	}
	return false
}

func readGPUs() []GPU {
	out := []GPU{}
	re := regexp.MustCompile(`"([^"]*)"`)
	for _, l := range strings.Split(run(5*time.Second, "lspci", "-mm"), "\n") {
		m := re.FindAllStringSubmatch(l, -1)
		if len(m) < 3 || !(strings.Contains(m[0][1], "VGA") || strings.Contains(m[0][1], "3D") || strings.Contains(m[0][1], "Display")) {
			continue
		}
		slot := strings.Fields(l)[0]
		vendor := strings.TrimSuffix(strings.TrimSuffix(m[1][1], " Corporation"), ", Inc.")
		if i := strings.LastIndex(vendor, "["); i >= 0 {
			vendor = strings.Trim(vendor[i:], "[]")
		}
		name := m[2][1]
		if i := strings.Index(name, "["); i >= 0 && strings.HasSuffix(name, "]") {
			name = strings.Trim(name[i:], "[]")
		}
		if strings.Count(slot, ":") == 1 {
			slot = "0000:" + slot // lspci leaves out the usual domain
		}
		g := GPU{Name: vendor + " " + name, Driver: linkBase("/sys/bus/pci/devices/" + slot + "/driver")}
		g.details(slot)
		out = append(out, g)
	}
	return out
}

func readDisplays() []Display {
	out := []Display{}
	for _, d := range glob("/sys/class/drm/card*-*") {
		if readStr(d+"/status") != "connected" {
			continue
		}
		_, conn, _ := strings.Cut(filepath.Base(d), "-")
		x := Display{Connector: conn, Internal: strings.HasPrefix(conn, "eDP") || strings.HasPrefix(conn, "LVDS") || strings.HasPrefix(conn, "DSI")}
		x.Mode, _, _ = strings.Cut(readStr(d+"/modes"), "\n")
		if e, err := os.ReadFile(p(d + "/edid")); err == nil && len(e) >= 128 {
			id := int(e[8])<<8 | int(e[9])
			x.Name = string([]byte{byte(id>>10&31) + 64, byte(id>>5&31) + 64, byte(id&31) + 64})
			for o := 54; o <= 108; o += 18 {
				if e[o] == 0 && e[o+1] == 0 && (e[o+3] == 0xfc || e[o+3] == 0xfe) {
					if s := strings.TrimSpace(strings.SplitN(string(e[o+5:o+18]), "\n", 2)[0]); s != "" && isPrint(s) {
						x.Name = x.Name + " " + s
						if e[o+3] == 0xfc {
							break
						}
					}
				}
			}
			x.Inches = round1(math.Hypot(float64(e[21]), float64(e[22])) / 2.54)
			// The first timing block is the panel's native mode.
			if clk := int(e[54]) | int(e[55])<<8; clk > 0 {
				ht := int(e[56]) + int(e[58]>>4)<<8 + int(e[57]) + int(e[58]&15)<<8
				vt := int(e[59]) + int(e[61]>>4)<<8 + int(e[60]) + int(e[61]&15)<<8
				if ht*vt > 0 {
					x.Hz = int(math.Round(float64(clk) * 10000 / float64(ht*vt)))
				}
			}
			if e[17] > 0 {
				x.Year = 1990 + int(e[17])
			}
		}
		out = append(out, x)
	}
	return out
}

func isPrint(s string) bool {
	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}

var pciNames = map[string]string{}
var pciMu sync.Mutex

func pciName(dev string) string { // dev: 0000:00:14.3
	pciMu.Lock()
	defer pciMu.Unlock()
	if n, ok := pciNames[dev]; ok {
		return n
	}
	m := regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(run(5*time.Second, "lspci", "-mm", "-s", dev), -1)
	n := ""
	if len(m) >= 3 {
		n = strings.TrimSuffix(strings.Split(m[1][1], ",")[0], " Corporation") + " " + m[2][1]
	}
	pciNames[dev] = n
	return n
}

func readNICs() []NIC {
	out := []NIC{}
	for _, d := range glob("/sys/class/net/*") {
		if !exists(d + "/device") {
			continue
		}
		n := NIC{Name: filepath.Base(d), Kind: "ethernet", MAC: readStr(d + "/address"), Link: readStr(d+"/carrier") == "1"}
		if exists(d+"/wireless") || exists(d+"/phy80211") {
			n.Kind = "wifi"
		}
		if n.Link && n.Kind == "ethernet" {
			n.Speed, _ = readInt(d + "/speed")
		}
		n.Model = pciName(linkBase(d + "/device"))
		if n.Model == "" {
			n.Model = linkBase(d + "/device/driver")
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind > out[j].Kind })
	return out
}

func readUSB() []USBDev {
	out := []USBDev{}
	for _, d := range glob("/sys/bus/usb/devices/*") {
		b := filepath.Base(d)
		if strings.HasPrefix(b, "usb") || strings.Contains(b, ":") {
			continue
		}
		n := strings.TrimSpace(readStr(d+"/manufacturer") + " " + readStr(d+"/product"))
		if n == "" {
			n = readStr(d+"/idVendor") + ":" + readStr(d+"/idProduct")
		}
		out = append(out, USBDev{Port: b, Name: n, Mbps: readStr(d + "/speed")})
	}
	return out
}

func readCameras() []string {
	seen, out := map[string]bool{}, []string{}
	for _, d := range glob("/sys/class/video4linux/*") {
		n, _, _ := strings.Cut(readStr(d+"/name"), ":")
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func readAudio() []string {
	out := []string{}
	re := regexp.MustCompile(`\]: \S+ - (.+)`)
	for _, l := range strings.Split(readStr("/proc/asound/cards"), "\n") {
		if m := re.FindStringSubmatch(l); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

// readPointers finds touchscreens and touchpads by what the kernel says they can
// do, because many are named only by a code such as "ELAN2514:00 04F3:2AF8".
func readPointers(list string) (screen, pad bool) {
	low := strings.ToLower(list)
	screen = strings.Contains(low, "touchscreen") || strings.Contains(low, "touch screen")
	pad = strings.Contains(low, "touchpad") || strings.Contains(low, "trackpad")
	for _, dev := range strings.Split(list, "\n\n") {
		bits := map[string]uint64{}
		for _, l := range strings.Split(dev, "\n") {
			if k, v, ok := strings.Cut(strings.TrimPrefix(l, "B: "), "="); ok && strings.HasPrefix(l, "B: ") {
				if f := strings.Fields(v); len(f) > 0 { // the last word holds the lowest 64 bits
					bits[k], _ = strconv.ParseUint(f[len(f)-1], 16, 64)
				}
			}
		}
		const pointer, direct, absX, multiX = 1 << 0, 1 << 1, 1 << 0, 1 << 53
		screen = screen || bits["PROP"]&direct != 0 && bits["ABS"]&multiX != 0
		pad = pad || bits["PROP"]&pointer != 0 && bits["ABS"]&absX != 0
	}
	return
}

func readInventory() Inventory {
	in := readStr("/proc/bus/input/devices")
	touch, pad := readPointers(in)
	inv := Inventory{System: readSystem(), CPU: readCPU(), Memory: readMemory(), Disks: readDisks(), Batteries: readBatteries(),
		GPUs: readGPUs(), Displays: readDisplays(), NICs: readNICs(), Cameras: readCameras(), Audio: readAudio(), Codecs: readCodecs(),
		Bluetooth: len(glob("/sys/class/bluetooth/hci*")) > 0,
		Touch:     touch, Touchpad: pad}
	screen := false
	for _, d := range inv.Displays {
		screen = screen || d.Internal
	}
	s := &inv.System
	s.Form = machineForm(readStr("/sys/class/dmi/id/chassis_type"), len(inv.Batteries) > 0, screen, strings.Contains(in, `Name="Lid Switch"`))
	s.Laptop, s.Virtual = s.Form == "laptop", inv.CPU.Guest
	return inv
}

// Live values, polled about once a second.
type Live struct {
	CPUTemp   float64   `json:"cpuTemp"`
	CPUUtil   float64   `json:"cpuUtil"`
	CPUMHz    float64   `json:"cpuMHz"`
	CPUWatt   float64   `json:"cpuWatt"`
	MemUsedMB int64     `json:"memUsedMB"`
	MemMB     int64     `json:"memMB"`
	Fans      []int64   `json:"fans"`
	Temps     []Temp    `json:"temps"`
	AC        bool      `json:"ac"`
	Batteries []Battery `json:"batteries"`
	NICs      []NIC     `json:"nics"`
	USB       []USBDev  `json:"usb"`
	MicLevel  float64   `json:"micLevel"`
	Throttle  int64     `json:"throttle"`
	Clock     string    `json:"clock"`
}

type Temp struct {
	Name string  `json:"name"`
	C    float64 `json:"c"`
}

var liveMu sync.Mutex
var live Live

func getLive() Live { liveMu.Lock(); defer liveMu.Unlock(); return live }

func cpuTimes() (idle, total float64) {
	f := strings.Fields(strings.SplitN(readStr("/proc/stat"), "\n", 2)[0])
	for i, s := range f {
		if i == 0 || i > 8 {
			continue
		}
		v, _ := strconv.ParseFloat(s, 64)
		total += v
		if i == 4 || i == 5 {
			idle += v
		}
	}
	return
}

func readTemps() (cpu float64, all []Temp, fans []int64) {
	all, fans = []Temp{}, []int64{}
	erasing := runner.erasing()
	for _, h := range glob("/sys/class/hwmon/hwmon*") {
		name := readStr(h + "/name")
		if erasing && (name == "nvme" || name == "drivetemp") {
			continue // the drive itself is asked, and may not answer until it is done
		}
		for _, f := range glob(h + "/temp*_input") {
			v, ok := readInt(f)
			c := float64(v) / 1000
			if !ok || c <= 0 || c > 130 {
				continue
			}
			label := readStr(strings.TrimSuffix(f, "_input") + "_label")
			isCPU := name == "coretemp" || name == "k10temp" || name == "zenpower"
			if isCPU {
				cpu = max(cpu, c)
			}
			if strings.HasPrefix(label, "Core ") || (isCPU && strings.HasPrefix(label, "Tccd")) {
				continue
			}
			all = append(all, Temp{strings.TrimSpace(name + " " + label), c})
		}
		for _, f := range glob(h + "/fan*_input") {
			if v, ok := readInt(f); ok {
				fans = append(fans, v)
			}
		}
	}
	if cpu == 0 {
		for _, z := range glob("/sys/class/thermal/thermal_zone*") {
			v, _ := readInt(z + "/temp")
			t := readStr(z + "/type")
			if v > 0 && v < 130000 && (t == "x86_pkg_temp" || t == "acpitz") {
				cpu = max(cpu, float64(v)/1000)
			}
		}
	}
	return
}

func readThrottle() (n int64) {
	for _, f := range glob("/sys/devices/system/cpu/cpu*/thermal_throttle/package_throttle_count") {
		v, _ := readInt(f)
		n = max(n, v)
	}
	return
}

func readMHz() float64 {
	sum, n := 0.0, 0.0
	for _, f := range glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq") {
		if v, ok := readInt(f); ok {
			sum += float64(v) / 1000
			n++
		}
	}
	if n == 0 {
		for _, l := range strings.Split(readStr("/proc/cpuinfo"), "\n") {
			if strings.HasPrefix(l, "cpu MHz") {
				_, s, _ := strings.Cut(l, ":")
				v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
				sum += v
				n++
			}
		}
	}
	if n == 0 {
		return 0
	}
	return math.Round(sum / n)
}

// raisePorts switches the wired ports on, because a port that is off reports no
// cable. It gets no address and sends nothing of its own.
func raisePorts(nics []NIC, raised map[string]bool) {
	for _, n := range nics {
		if n.Kind == "ethernet" && !raised[n.MAC+n.Name] {
			raised[n.MAC+n.Name] = true
			run(3*time.Second, "ip", "link", "set", n.Name, "up")
		}
	}
}

func pollLive() {
	raised := map[string]bool{}
	idle0, tot0 := cpuTimes()
	e0, haveE := readInt(rapl + "/energy_uj")
	t0 := time.Now()
	for tick := 0; ; tick++ {
		time.Sleep(time.Second)
		var l Live
		idle, tot := cpuTimes()
		if tot > tot0 {
			l.CPUUtil = math.Round((1 - (idle-idle0)/(tot-tot0)) * 100)
		}
		idle0, tot0 = idle, tot
		if haveE {
			e, _ := readInt(rapl + "/energy_uj")
			now := time.Now()
			if e >= e0 { // the counter wraps
				l.CPUWatt = round1(float64(e-e0) / 1e6 / now.Sub(t0).Seconds())
			}
			e0, t0 = e, now
		}
		l.CPUTemp, l.Temps, l.Fans = readTemps()
		l.CPUMHz, l.Throttle = readMHz(), readThrottle()
		l.MemMB = meminfo("MemTotal") / 1024
		l.MemUsedMB = l.MemMB - meminfo("MemAvailable")/1024
		l.AC, l.Batteries, l.NICs, l.USB = acOnline(), readBatteries(), readNICs(), readUSB()
		raisePorts(l.NICs, raised)
		l.MicLevel = micLevel()
		l.Clock = time.Now().Format("2006-01-02T15:04:05")
		liveMu.Lock()
		live = l
		liveMu.Unlock()
	}
}
