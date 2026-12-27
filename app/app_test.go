package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRAMCheckFindsEveryFlippedBit(t *testing.T) {
	w := make([]uint64, 4096)
	for kind := 0; kind < 8; kind++ {
		fill(w, kind, 1<<33)
		if at := check(w, kind, 1<<33, 0); at != -1 {
			t.Fatalf("pattern %d: false error at %d", kind, at)
		}
		w[100] ^= 1 << 7
		w[4095] ^= 1 << 63
		if at := check(w, kind, 1<<33, 0); at != 100 {
			t.Fatalf("pattern %d: first error at %d", kind, at)
		}
		if at := check(w, kind, 1<<33, 101); at != 4095 {
			t.Fatalf("pattern %d: second error at %d", kind, at)
		}
	}
}

func TestSmartVerdicts(t *testing.T) {
	for _, c := range []struct{ kind, json, want string }{
		{"nvme", `{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"available_spare":100,"available_spare_threshold":10,"percentage_used":3}}`, "ok"},
		{"nvme", `{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"available_spare":100,"available_spare_threshold":10,"percentage_used":85}}`, "watch"},
		{"nvme", `{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"available_spare":100,"available_spare_threshold":10,"percentage_used":130}}`, "bad"},
		{"nvme", `{"smart_status":{"passed":false},"nvme_smart_health_information_log":{"critical_warning":4}}`, "bad"},
		{"nvme", `{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"available_spare":3,"available_spare_threshold":10}}`, "bad"},
		{"hdd", `{"smart_status":{"passed":true},"ata_smart_attributes":{"table":[{"name":"Reallocated_Sector_Ct","raw":{"value":4}}]}}`, "watch"},
		{"hdd", `{"smart_status":{"passed":true},"ata_smart_attributes":{"table":[{"name":"Current_Pending_Sector","raw":{"value":1}}]}}`, "bad"},
		{"hdd", `{"smart_status":{"passed":true},"ata_smart_attributes":{"table":[{"name":"Reallocated_Sector_Ct","raw":{"value":0}}]}}`, "unknown"}, // readSmart turns "nothing wrong" into ok
	} {
		var s smartJSON
		if err := json.Unmarshal([]byte(c.json), &s); err != nil {
			t.Fatal(err)
		}
		d := Disk{Kind: c.kind, Verdict: Verdict{Level: "unknown"}}
		d.apply(s)
		got := d.Verdict.Level
		if c.want == "ok" && got == "unknown" {
			got = "ok"
		}
		if got != c.want || !d.Smart {
			t.Errorf("%s: got %s, want %s", c.json, got, c.want)
		}
	}
}

func TestWorkUnitGivesKnownAnswer(t *testing.T) {
	if got := workUnit(); got != workAnswer {
		t.Fatalf("got %#x", got)
	}
}

func TestParentDisk(t *testing.T) {
	for in, want := range map[string]string{"/dev/sda1": "sda", "/dev/nvme0n1p3": "nvme0n1", "/dev/nvme0n1": "nvme0n1", "/dev/sdb": "sdb", "/dev/mmcblk0p1": "mmcblk0"} {
		if got := parentDisk(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}

func TestHeatVerdict(t *testing.T) {
	intel := Limits{TempC: 100, BaseMHz: 2400, SustainW: 15}
	for _, c := range []struct {
		m    Load
		l    Limits
		want string
	}{
		{Load{MaxTemp: 80, MHz: 3000}, intel, "ok"},
		{Load{MaxTemp: 96, MHz: 2700}, intel, "ok"}, // a thin laptop working as designed
		{Load{MaxTemp: 99, MHz: 1400, Watt: 9}, intel, "watch"},
		{Load{MaxTemp: 70, MHz: 1900, Watt: 14.8}, intel, "ok"},   // held back by its power limit, not by heat
		{Load{MaxTemp: 45, MHz: 800, Watt: 4}, intel, "watch"},    // cool and slow: charger or firmware
		{Load{MaxTemp: 45, MHz: 800, Battery: true}, intel, "ok"}, // cannot be judged on battery
		{Load{MaxTemp: 88, MHz: 3600}, Limits{BaseMHz: 2900}, "ok"},
		{Load{MaxTemp: 88, MHz: 1600}, Limits{BaseMHz: 2900}, "watch"},
		{Load{MHz: 3000}, Limits{}, "ok"},
	} {
		v := heatVerdict(c.m, c.l)
		if v.Level != c.want || len(v.Reasons) != 1 {
			t.Errorf("%+v %+v: got %+v", c.m, c.l, v)
		}
		for _, r := range v.Reasons {
			if strings.Contains(r.En+r.Fa, "%!") {
				t.Errorf("bad message: %+v", r)
			}
		}
	}
}

func TestSampleNeverRepeats(t *testing.T) {
	for _, slots := range []int64{1, 2, 3, 7, 12, 320, 625} {
		seen := map[int64]bool{}
		for round := range slots {
			at := sampleSlot(round, 5%slots, slots)
			if at < 0 || at >= slots || seen[at] {
				t.Fatalf("slots %d: round %d gave %d", slots, round, at)
			}
			seen[at] = true
		}
	}
}

func TestHotSSDIsNotCalledFaulty(t *testing.T) {
	for critical, want := range map[string]string{"2": "watch", "3": "bad", "8": "bad"} {
		var s smartJSON
		if err := json.Unmarshal([]byte(`{"smart_status":{"passed":false},"nvme_smart_health_information_log":{"critical_warning":`+critical+`,"available_spare":100,"available_spare_threshold":10}}`), &s); err != nil {
			t.Fatal(err)
		}
		d := Disk{Kind: "nvme", Verdict: Verdict{Level: "unknown"}}
		if d.apply(s); d.Verdict.Level != want {
			t.Errorf("critical warning %s: got %s, want %s", critical, d.Verdict.Level, want)
		}
	}
}

func TestCountHardwareErrors(t *testing.T) {
	const h = "[   12.3] mce: [Hardware Error]: "
	for log, want := range map[string]int{
		"": 0,
		h + "CPU 0: Machine Check: 0 Bank 5: be00\n" + h + "TSC 0\n": 1,
		h + "Machine check events logged\n":                          1,
		h + "Machine check events logged\n" + h + "CPU 1: Machine Check: 0 Bank 2: 9c00\n" + h + "CPU 2: Machine Check: 0 Bank 2: 9c00\n": 2,
	} {
		if got := countHardwareErrors(log); got != want {
			t.Errorf("%q: got %d, want %d", log, got, want)
		}
	}
}

func TestReadPointers(t *testing.T) {
	dev := func(name, prop, abs string) string {
		return "I: Bus=0018\nN: Name=\"" + name + "\"\nB: PROP=" + prop + "\nB: EV=1b\nB: ABS=" + abs + "\n\n"
	}
	for _, c := range []struct {
		list        string
		screen, pad bool
	}{
		{dev("ELAN2514:00 04F3:2AF8", "2", "260800000000003"), true, false},
		{dev("ELAN2514:00 04F3:2AF8 Stylus", "2", "d000003"), false, false},
		{dev("SYNA2B52:00 06CB:CEEC", "5", "2e0800000000003"), false, true},
		{dev("AlpsPS/2 ALPS GlidePoint", "1", "1000003"), false, true},
		{"I: Bus=0011\nN: Name=\"TPPS/2 Elan TrackPoint\"\nB: PROP=21\nB: EV=7\nB: REL=3\n\n", false, false},
		{dev("QEMU USB Tablet", "0", "3"), false, false},
	} {
		if screen, pad := readPointers(c.list); screen != c.screen || pad != c.pad {
			t.Errorf("%q: got screen %v, pad %v", c.list, screen, pad)
		}
	}
}
