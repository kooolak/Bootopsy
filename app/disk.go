package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Attr struct {
	Name  Text   `json:"name"`
	Value string `json:"value"`
	Bad   bool   `json:"bad"`
}

type Disk struct {
	Name     string   `json:"name"`
	Model    string   `json:"model"`
	Serial   string   `json:"serial"`
	Firmware string   `json:"firmware"`
	Bytes    int64    `json:"bytes"`
	Kind     string   `json:"kind"` // nvme, ssd, hdd, emmc, usb
	Boot     bool     `json:"boot"` // the stick this app started from
	Smart    bool     `json:"smart"`
	Passed   *bool    `json:"passed"`
	Life     *float64 `json:"life"` // remaining endurance %, SSD only
	Hours    *int64   `json:"hours"`
	Cycles   *int64   `json:"cycles"`
	TempC    *int64   `json:"tempC"`
	WrittenT float64  `json:"writtenTB"`
	Attrs    []Attr   `json:"attrs"`
	Verdict  Verdict  `json:"verdict"`
}

type smartJSON struct {
	ModelName string `json:"model_name"`
	Serial    string `json:"serial_number"`
	Firmware  string `json:"firmware_version"`
	Status    *struct {
		Passed bool `json:"passed"`
	} `json:"smart_status"`
	Temperature *struct {
		Current int64 `json:"current"`
	} `json:"temperature"`
	PowerOn *struct {
		Hours int64 `json:"hours"`
	} `json:"power_on_time"`
	PowerCycles *int64 `json:"power_cycle_count"`
	Endurance   *struct {
		Current float64 `json:"current_percent"`
	} `json:"endurance_used"`
	ATA struct {
		Table []struct {
			ID     int    `json:"id"`
			Name   string `json:"name"`
			Value  int64  `json:"value"`
			Failed string `json:"when_failed"`
			Raw    struct {
				Value  int64  `json:"value"`
				String string `json:"string"`
			} `json:"raw"`
		} `json:"table"`
	} `json:"ata_smart_attributes"`
	NVMe *struct {
		Critical  int64   `json:"critical_warning"`
		Spare     int64   `json:"available_spare"`
		SpareMin  int64   `json:"available_spare_threshold"`
		Used      float64 `json:"percentage_used"`
		Written   int64   `json:"data_units_written"`
		Unsafe    int64   `json:"unsafe_shutdowns"`
		MediaErrs int64   `json:"media_errors"`
	} `json:"nvme_smart_health_information_log"`
}

var partSuffix = regexp.MustCompile(`^(nvme\d+n\d+|mmcblk\d+)p\d+$|^(sd[a-z]+)\d+$`)

func parentDisk(dev string) string {
	dev = filepath.Base(dev)
	if m := partSuffix.FindStringSubmatch(dev); m != nil {
		return m[1] + m[2]
	}
	return dev
}

func bootDisk() string {
	for _, l := range strings.Split(readStr("/proc/mounts"), "\n") {
		f := strings.Fields(l)
		if len(f) > 1 && (f[1] == "/cdrom" || f[1] == "/run/live/medium") && strings.HasPrefix(f[0], "/dev/") {
			return physicalDisk(f[0])
		}
	}
	return ""
}

func readDisks() []Disk {
	boot := bootDisk()
	var out []Disk
	for _, d := range glob("/sys/block/*") {
		n := filepath.Base(d)
		size, _ := readInt(d + "/size")
		if size == 0 || !(strings.HasPrefix(n, "sd") || strings.HasPrefix(n, "nvme") || strings.HasPrefix(n, "mmcblk") || strings.HasPrefix(n, "vd")) || strings.Contains(n, "boot") || strings.Contains(n, "rpmb") {
			continue
		}
		x := Disk{Name: n, Bytes: size * 512, Boot: n == boot, Attrs: []Attr{}, Model: readStr(d + "/device/model"), Serial: readStr(d + "/device/serial")}
		switch {
		case strings.Contains(realPath(d), "/usb"):
			x.Kind = "usb"
		case strings.HasPrefix(n, "nvme"):
			x.Kind = "nvme"
		case strings.HasPrefix(n, "mmcblk"):
			x.Kind, x.Model = "emmc", readStr(d+"/device/name")
			if readStr(d+"/device/type") == "SD" {
				x.Kind = "usb"
			}
		case readStr(d+"/queue/rotational") == "1":
			x.Kind = "hdd"
		default:
			x.Kind = "ssd"
		}
		out = append(out, x)
	}
	var wg sync.WaitGroup
	for i := range out {
		wg.Add(1)
		go func() { defer wg.Done(); out[i].readSmart() }()
	}
	wg.Wait()
	if out == nil {
		out = []Disk{}
	}
	return out
}

func (d *Disk) readSmart() {
	d.Verdict = Verdict{Level: "unknown", Reasons: []Text{}}
	var s smartJSON
	if json.Unmarshal([]byte(run(20*time.Second, "smartctl", "-j", "-a", "/dev/"+d.Name)), &s) == nil {
		if s.ModelName != "" {
			d.Model = s.ModelName
		}
		if s.Serial != "" {
			d.Serial = s.Serial
		}
		d.Firmware = s.Firmware
		d.apply(s)
	}
	if !d.Smart {
		d.Verdict.add("unknown", "This drive gives no health data (SMART). Run the read test.", "این دیسک اطلاعات سلامت (SMART) نمی‌دهد. تست خواندن را اجرا کنید.")
	} else if d.Verdict.Level == "unknown" || d.Verdict.Level == "ok" {
		d.Verdict.Level = "ok"
		if d.Life != nil {
			d.Verdict.add("ok", "The drive is healthy, with %.0f%% of its rated life left.", "دیسک سالم است و %.0f%% عمر مفید آن باقی مانده.", *d.Life)
		} else {
			d.Verdict.add("ok", "The drive is healthy and reports no bad sectors.", "دیسک سالم است و سکتور خرابی گزارش نشده.")
		}
	}
}

func (d *Disk) apply(s smartJSON) {
	if s.Status != nil {
		d.Smart, d.Passed = true, &s.Status.Passed
		if !s.Status.Passed {
			d.Verdict.add("bad", "The drive itself predicts failure (SMART). Back up the data and replace it.", "خود دیسک هشدار خرابی (SMART) می‌دهد. از اطلاعات بکاپ بگیرید و دیسک را عوض کنید.")
		}
	}
	if s.Temperature != nil && s.Temperature.Current > 0 {
		d.TempC = &s.Temperature.Current
		if limit := map[string]int64{"hdd": 55}[d.Kind]; s.Temperature.Current > max(limit, 0) && (limit > 0 || s.Temperature.Current > 70) {
			d.Verdict.add("watch", "The drive is at %d °C, hotter than usual.", "دمای دیسک %d درجه و بالاتر از حد معمول است.", s.Temperature.Current)
		}
	}
	if s.PowerOn != nil {
		d.Hours = &s.PowerOn.Hours
		if d.Kind == "hdd" && *d.Hours > 40000 {
			d.Verdict.add("watch", "The hard drive has run for %d hours (over 4.5 years).", "هارد %d ساعت کار کرده است (بیش از 4.5 سال روشن بودن).", *d.Hours)
		}
	}
	d.Cycles = s.PowerCycles
	add := func(name Text, v string, bad bool) { d.Attrs = append(d.Attrs, Attr{name, v, bad}) }
	life := func(remaining float64) {
		remaining = max(remaining, 0)
		d.Life = &remaining
	}
	if s.Endurance != nil {
		life(100 - s.Endurance.Current)
	}
	if n := s.NVMe; n != nil {
		d.Smart = true
		life(100 - n.Used)
		d.WrittenT = round1(float64(n.Written) * 512000 / 1e12)
		if n.Critical != 0 {
			d.Verdict.add("bad", "The SSD controller reports a critical warning (code %d).", "کنترلر SSD هشدار بحرانی ثبت کرده است (کد %d).", n.Critical)
		}
		if n.SpareMin > 0 && n.Spare < n.SpareMin {
			d.Verdict.add("bad", "The SSD has run out of spare blocks (%d%%).", "بلوک‌های یدکی SSD تمام شده‌اند (%d%%).", n.Spare)
		}
		if n.MediaErrs > 0 {
			d.Verdict.add("watch", "Media errors logged by the SSD: %d.", "%d خطای خواندن در حافظه SSD ثبت شده است.", n.MediaErrs)
		}
		add(Text{"Spare blocks left", "بلوک یدکی باقی‌مانده"}, i2s(n.Spare)+"%", n.SpareMin > 0 && n.Spare < n.SpareMin)
		add(Text{"Media errors", "خطای حافظه"}, i2s(n.MediaErrs), n.MediaErrs > 0)
		add(Text{"Unsafe shutdowns", "خاموشی ناگهانی"}, i2s(n.Unsafe), false)
	}
	for _, a := range s.ATA.Table {
		raw := a.Raw.Value
		switch a.Name {
		case "Reallocated_Sector_Ct":
			add(Text{"Reallocated sectors", "سکتور جایگزین‌شده"}, i2s(raw), raw > 0)
			if raw >= 50 {
				d.Verdict.add("bad", "Bad sectors replaced: %d. Replace the drive.", "%d سکتور خراب جایگزین شده است. دیسک را عوض کنید.", raw)
			} else if raw > 0 {
				d.Verdict.add("watch", "Bad sectors replaced: %d.", "%d سکتور خراب جایگزین شده است.", raw)
			}
		case "Current_Pending_Sector":
			add(Text{"Pending sectors", "سکتور ناپایدار"}, i2s(raw), raw > 0)
			if raw > 0 {
				d.Verdict.add("bad", "Unreadable sectors: %d. Back up the data and replace the drive.", "%d سکتور قابل خواندن نیست. از اطلاعات بکاپ بگیرید و دیسک را عوض کنید.", raw)
			}
		case "Offline_Uncorrectable":
			add(Text{"Uncorrectable errors", "خطای اصلاح‌نشدنی"}, i2s(raw), raw > 0)
			if raw > 0 {
				d.Verdict.add("bad", "Uncorrectable errors logged: %d.", "%d خطای اصلاح‌نشدنی ثبت شده است.", raw)
			}
		case "UDMA_CRC_Error_Count":
			add(Text{"Cable errors (CRC)", "خطای کابل (CRC)"}, i2s(raw), raw > 100)
			if raw > 100 {
				d.Verdict.add("watch", "Link errors logged: %d. Check the drive's cable or connector.", "%d خطای ارتباط ثبت شده است؛ کابل یا کانکتور دیسک را چک کنید.", raw)
			}
		case "Media_Wearout_Indicator", "SSD_Life_Left", "Percent_Lifetime_Remain", "Remaining_Lifetime_Perc", "Wear_Leveling_Count":
			if d.Kind != "hdd" && d.Life == nil && a.Value > 0 && a.Value <= 100 {
				life(float64(a.Value))
			}
		case "Total_LBAs_Written":
			d.WrittenT = round1(float64(raw) * 512 / 1e12)
		}
	}
	if d.Life != nil && d.Verdict.Level != "bad" {
		if *d.Life <= 5 {
			d.Verdict.add("bad", "The SSD's write life is almost used up (%.0f%% left).", "عمر نوشتن SSD تقریباً تمام شده است (%.0f%% باقی مانده).", *d.Life)
		} else if *d.Life <= 20 {
			d.Verdict.add("watch", "Only %.0f%% of the SSD's write life is left.", "فقط %.0f%% از عمر نوشتن SSD باقی مانده است.", *d.Life)
		}
	}
}
