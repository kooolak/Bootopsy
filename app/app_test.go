package main

import (
	"encoding/json"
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

func TestWorkUnitIsDeterministic(t *testing.T) {
	if workUnit() != workUnit() {
		t.Fatal("results differ")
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
	for _, c := range []struct {
		temp, limit, mhz, base float64
		want                   string
	}{
		{80, 100, 3000, 2400, ""},
		{96, 100, 2700, 2400, "ok"}, // a thin laptop working as designed
		{99, 100, 1400, 2400, "watch"},
		{70, 100, 1400, 2400, ""}, // held back by its power limit, not by heat
		{95, 95, 4000, 0, "watch"},
	} {
		if v := heatVerdict(c.temp, c.limit, c.mhz, c.base); v.Level != c.want {
			t.Errorf("%+v: got %q", c, v.Level)
		}
	}
}
