package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Limits are the processor's own working limits, read from the machine itself.
// A zero means that this machine does not report the value; it is then shown as
// "not reported" and never replaced by a typical one.
type Limits struct {
	TempC     float64 `json:"tempC"`     // where the processor starts to protect itself
	BaseMHz   int     `json:"baseMHz"`   // rated speed, averaged over all threads
	SustainW  float64 `json:"sustainW"`  // power it may use for as long as it likes
	BoostW    float64 `json:"boostW"`    // power it may use for a short time
	DesignW   float64 `json:"designW"`   // rated design power
	ShutdownC float64 `json:"shutdownC"` // where the machine's firmware turns it off
}

const rapl = "/sys/class/powercap/intel-rapl:0"

func readLimits(model string) Limits {
	var l Limits
	for _, h := range glob("/sys/class/hwmon/hwmon*") {
		if n := readStr(h + "/name"); n == "coretemp" || n == "k10temp" {
			// k10temp only offers this on the older AMD parts that report it.
			if v, ok := readInt(h + "/temp1_crit"); ok && v >= 60000 && v <= 125000 {
				l.TempC = float64(v) / 1000
			}
		}
	}
	l.BaseMHz = readBase(model)
	watt := func(f string) float64 {
		v, _ := readInt(rapl + "/" + f)
		if v <= 0 || v > 2e9 { // some firmware writes a huge number for "no limit"
			return 0
		}
		return round1(float64(v) / 1e6)
	}
	for i := range 2 {
		w := watt(fmt.Sprintf("constraint_%d_power_limit_uw", i))
		switch readStr(fmt.Sprintf("%s/constraint_%d_name", rapl, i)) {
		case "long_term":
			l.SustainW, l.DesignW = w, watt(fmt.Sprintf("constraint_%d_max_power_uw", i))
		case "short_term":
			l.BoostW = w
		}
	}
	// Many laptops set a second, lower limit here; the lower of the two holds.
	if v, _ := readInt("/sys/class/powercap/intel-rapl-mmio:0/constraint_0_power_limit_uw"); v > 0 && l.SustainW > 0 {
		l.SustainW = min(l.SustainW, round1(float64(v)/1e6))
	}
	for _, z := range glob("/sys/class/thermal/thermal_zone*") {
		if readStr(z+"/type") != "acpitz" {
			continue
		}
		for _, f := range glob(z + "/trip_point_*_type") {
			v, _ := readInt(strings.TrimSuffix(f, "_type") + "_temp")
			if c := float64(v) / 1000; readStr(f) == "critical" && c >= 60 && c <= 130 && (l.ShutdownC == 0 || c < l.ShutdownC) {
				l.ShutdownC = c
			}
		}
	}
	return l
}

// readBase returns the rated speed. Performance and efficiency cores differ, so
// the average is what the measured average speed can be compared with.
func readBase(model string) int {
	for _, src := range []struct {
		file string
		unit float64
	}{{"cpufreq/base_frequency", 1000}, {"acpi_cppc/nominal_freq", 1}} {
		sum, n := 0.0, 0.0
		for _, d := range glob("/sys/devices/system/cpu/cpu[0-9]*") {
			if v, ok := readInt(d + "/" + src.file); ok && v > 0 {
				sum += float64(v) / src.unit
				n++
			}
		}
		if n > 0 {
			return int(math.Round(sum / n))
		}
	}
	if _, s, ok := strings.Cut(model, "@ "); ok {
		g, _ := strconv.ParseFloat(strings.TrimSuffix(s, "GHz"), 64)
		return int(g * 1000)
	}
	return 0
}

// Code names of Intel family 6 models, from the Linux kernel's intel-family.h.
var intelNames = map[int]string{
	0x2A: "Sandy Bridge", 0x2D: "Sandy Bridge", 0x3A: "Ivy Bridge", 0x3E: "Ivy Bridge",
	0x3C: "Haswell", 0x3F: "Haswell", 0x45: "Haswell", 0x46: "Haswell",
	0x3D: "Broadwell", 0x47: "Broadwell", 0x4F: "Broadwell", 0x56: "Broadwell",
	0x4E: "Skylake", 0x5E: "Skylake", 0x55: "Skylake", 0xA5: "Comet Lake", 0xA6: "Comet Lake",
	0x66: "Cannon Lake", 0x6A: "Ice Lake", 0x7D: "Ice Lake", 0x7E: "Ice Lake", 0xA7: "Rocket Lake",
	0x8C: "Tiger Lake", 0x8D: "Tiger Lake", 0x8A: "Lakefield", 0x97: "Alder Lake", 0x9A: "Alder Lake", 0xBE: "Alder Lake-N",
	0xB7: "Raptor Lake", 0xBA: "Raptor Lake", 0xBF: "Raptor Lake", 0xAA: "Meteor Lake", 0xAC: "Meteor Lake",
	0xC5: "Arrow Lake", 0xC6: "Arrow Lake", 0xB5: "Arrow Lake", 0xBD: "Lunar Lake", 0xCC: "Panther Lake", 0xE5: "Panther Lake",
	0x37: "Bay Trail", 0x4C: "Cherry Trail", 0x5C: "Apollo Lake", 0x7A: "Gemini Lake", 0x96: "Elkhart Lake", 0x9C: "Jasper Lake",
}

// Load is what the stress test measured.
type Load struct {
	MaxTemp float64 // highest temperature, 0 without a sensor
	MHz     float64 // settled average speed
	Watt    float64 // settled power, 0 when not reported
	Battery bool    // ran without the charger
}

// heatVerdict judges cooling against the processor's own limits. Modern
// processors are built to run close to their limit at full load, so a high
// temperature alone is not a fault. It is one when the processor also cannot
// hold its rated speed. Where the machine reports no limit, that is said.
func heatVerdict(m Load, l Limits) Verdict {
	var v Verdict
	base := float64(l.BaseMHz)
	near := l.TempC > 0 && m.MaxTemp >= l.TempC-5
	slow := base > 0 && m.MHz > 0 && m.MHz < base*0.9
	atPower := l.SustainW > 0 && m.Watt >= l.SustainW*0.85
	switch {
	case m.MaxTemp == 0:
		v.add("ok", "This machine reports no processor temperature, so cooling was not judged.",
			"این دستگاه دمای پردازنده را گزارش نمی‌کند، پس خنک‌کننده قضاوت نشد.")
	case near && slow:
		v.add("watch", "Reached %.0f °C, at its own limit of %.0f °C, and slowed to %.1f GHz, below its rated %.1f GHz. Check the fan and thermal paste.",
			"دما به %.0f درجه رسید که مرز حد مجاز خود پردازنده (%.0f) است و سرعت تا %.1f گیگاهرتز افت کرد، کمتر از سرعت پایه %.1f گیگاهرتز. فن و خمیر حرارتی را چک کنید.", m.MaxTemp, l.TempC, m.MHz/1000, base/1000)
	case near && base > 0:
		v.add("ok", "Peaked at %.0f °C (its own limit is %.0f °C) and still held its rated speed.",
			"دما به %.0f درجه رسید (حد مجاز خود پردازنده %.0f است) و سرعت پایه حفظ شد.", m.MaxTemp, l.TempC)
	case near:
		v.add("ok", "Peaked at %.0f °C, close to its own limit of %.0f °C. It does not report its rated speed, so slowing down could not be judged.",
			"دما به %.0f درجه رسید که نزدیک حد مجاز خود پردازنده (%.0f) است. سرعت پایه گزارش نمی‌شود، پس افت سرعت قضاوت نشد.", m.MaxTemp, l.TempC)
	case slow && atPower:
		v.add("ok", "Peaked at %.0f °C. Its speed was held by the maker's %.0f W power limit, not by heat.",
			"دما تا %.0f درجه رفت. سرعت را محدودیت توان %.0f واتی سازنده نگه داشت، نه گرما.", m.MaxTemp, l.SustainW)
	case slow && l.TempC == 0:
		v.add("watch", "Slowed to %.1f GHz, below its rated %.1f GHz, at %.0f °C. It does not report its temperature limit, so heat is a possible cause, not a proven one.",
			"سرعت تا %.1f گیگاهرتز افت کرد، کمتر از سرعت پایه %.1f گیگاهرتز، در دمای %.0f درجه. حد دما گزارش نمی‌شود، پس گرما علت احتمالی است، نه قطعی.", m.MHz/1000, base/1000, m.MaxTemp)
	case slow && m.Battery:
		v.add("ok", "Ran at %.1f GHz, below its rated %.1f GHz, but on battery power. Repeat with the charger connected to judge speed.",
			"سرعت %.1f گیگاهرتز بود، کمتر از سرعت پایه %.1f گیگاهرتز، ولی دستگاه روی باتری بود. برای قضاوت درباره سرعت، با شارژر تکرار کنید.", m.MHz/1000, base/1000)
	case slow:
		v.add("watch", "Ran at only %.1f GHz, below its rated %.1f GHz, although it stayed cool at %.0f °C. Check the charger and the power settings in the BIOS.",
			"فقط با سرعت %.1f گیگاهرتز کار کرد، کمتر از سرعت پایه %.1f گیگاهرتز، در حالی که دما فقط %.0f درجه بود. شارژر و تنظیمات توان در BIOS را چک کنید.", m.MHz/1000, base/1000, m.MaxTemp)
	case l.TempC == 0:
		v.add("ok", "Peaked at %.0f °C. This processor does not report its limit, so the temperature is given without a judgement.",
			"دما تا %.0f درجه رفت. این پردازنده حد مجازش را گزارش نمی‌کند، پس دما بدون قضاوت ثبت شد.", m.MaxTemp)
	default:
		v.add("ok", "Peaked at %.0f °C, %.0f degrees below its own limit.", "دما تا %.0f درجه رفت، %.0f درجه پایین‌تر از حد مجاز خود پردازنده.", m.MaxTemp, l.TempC-m.MaxTemp)
	}
	return v
}

// hardwareErrors counts the faults that the processor itself has logged since
// the start, including ones it corrected so that no test result went wrong.
func hardwareErrors() int {
	return countHardwareErrors(run(5*time.Second, "dmesg"))
}

func countHardwareErrors(log string) int {
	full, short := 0, 0 // a corrected error may leave only the short line
	for _, l := range strings.Split(log, "\n") {
		if !strings.Contains(l, "mce: [Hardware Error]") {
			continue
		}
		if strings.Contains(l, "Machine Check") {
			full++
		} else if strings.Contains(l, "Machine check events logged") {
			short++
		}
	}
	return max(full, short)
}

func readFlags(flags string) []string {
	out := []string{}
	f := " " + flags + " "
	for _, x := range [][2]string{{"sse4_2", "SSE4.2"}, {"aes", "AES"}, {"avx", "AVX"}, {"avx2", "AVX2"}, {"avx512f", "AVX-512"}, {"amx_tile", "AMX"}, {"sha_ni", "SHA"}} {
		if strings.Contains(f, " "+x[0]+" ") {
			out = append(out, x[1])
		}
	}
	return out
}

// readCodecs names the sound chips, such as "Realtek ALC257".
func readCodecs() []string {
	seen := map[string]bool{}
	for _, f := range glob("/proc/asound/card*/codec#*") {
		if s, ok := strings.CutPrefix(strings.SplitN(readStr(f), "\n", 2)[0], "Codec: "); ok {
			seen[s] = true
		}
	}
	out := []string{}
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
