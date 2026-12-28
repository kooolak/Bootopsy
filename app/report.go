package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Target struct {
	Dev   string  `json:"dev"`
	Label string  `json:"label"`
	GB    float64 `json:"gb"`
	Own   bool    `json:"own"` // on the stick the app started from
}

const csvHead = "\uFEFFDate,Asset tag,Technician,Maker,Model,Serial number,Processor,Memory (GB),Storage,Battery health (%),Battery cycles,Result,Notes,Report SHA-256\r\n"

const reportLabel = "HWREPORTS"

// saveTargets lists writable partitions on USB sticks only. Internal disks are
// never offered, so the machine under test stays untouched.
func saveTargets() []Target {
	var tree struct {
		Devs []struct {
			Name     string `json:"name"`
			Children []struct {
				Name  string `json:"name"`
				FS    string `json:"fstype"`
				Label string `json:"label"`
				Size  int64  `json:"size"`
			} `json:"children"`
			FS    string `json:"fstype"`
			Label string `json:"label"`
			Size  int64  `json:"size"`
		} `json:"blockdevices"`
	}
	json.Unmarshal([]byte(run(8*time.Second, "lsblk", "-J", "-b", "-o", "NAME,FSTYPE,LABEL,SIZE")), &tree)
	out, boot := []Target{}, bootDisk()
	add := func(name, fs, label string, size int64) {
		if fs != "vfat" && fs != "exfat" && fs != "ntfs" {
			return
		}
		if label == "BENCH_EFI" || label == "VTOYEFI" {
			return
		}
		t := Target{Dev: name, Label: label, GB: round1(float64(size) / 1e9), Own: label == reportLabel || parentDisk(name) == boot}
		if label == reportLabel || t.Own && (len(out) == 0 || out[0].Label != reportLabel) {
			out = append([]Target{t}, out...)
		} else {
			out = append(out, t)
		}
	}
	for _, d := range tree.Devs {
		if !strings.Contains(realPath("/sys/block/"+d.Name), "/usb") && os.Getenv("BENCH_ANY_TARGET") == "" {
			continue
		}
		add(d.Name, d.FS, d.Label, d.Size)
		for _, c := range d.Children {
			add(c.Name, c.FS, c.Label, c.Size)
		}
	}
	return out
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func saveReport(dev, html string, data json.RawMessage, row []string) (path, sum string, err error) {
	ok := false
	var fs string
	for _, t := range saveTargets() {
		ok = ok || t.Dev == dev
	}
	if !ok {
		return "", "", Text{"That stick is no longer connected", "این فلش دیگر وصل نیست"}
	}
	fs = strings.TrimSpace(run(5*time.Second, "lsblk", "-n", "-d", "-o", "FSTYPE", "/dev/"+dev))
	dir, done, err := openStick(dev, fs)
	if err != nil {
		return "", "", textf("Could not open the stick: %v", "فلش باز نشد: %v", err)
	}
	path, sum, err = writeReport(dir, html, data, row)
	if e := done(); err == nil && e != nil {
		err = textf("Could not finish writing to the stick: %v", "نوشتن روی فلش کامل نشد: %v", e)
	}
	return path, sum, err
}

func writeReport(dir, html string, data json.RawMessage, row []string) (path, sum string, err error) {
	base := filepath.Join(dir, "HardwareReports")
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", "", textf("Could not write to the stick: %v", "روی فلش نوشته نشد: %v", err)
	}
	id := strings.Trim(unsafeName.ReplaceAllString(dmi("product_name")+"_"+readSystem().Serial, "-"), "-_")
	name := id + "_" + time.Now().Format("20060102-150405")
	for n := 2; ; n++ { // never replaces a report, also when the clock is wrong
		if _, err := os.Lstat(filepath.Join(base, name+".html")); err != nil {
			break
		}
		name = strings.TrimSuffix(name, "-"+strconv.Itoa(n-1)) + "-" + strconv.Itoa(n)
	}
	sum = fmt.Sprintf("%x", sha256.Sum256([]byte(html)))
	if err := writeSync(filepath.Join(base, name+".html"), []byte(html)); err != nil {
		return "", "", textf("Could not write to the stick: %v", "روی فلش نوشته نشد: %v", err)
	}
	if err := writeSync(filepath.Join(base, name+".json"), data); err != nil {
		return "", "", textf("Could not write to the stick: %v", "روی فلش نوشته نشد: %v", err)
	}
	// One line per machine, so a batch opens as a single table in Excel.
	list := filepath.Join(base, "devices.csv")
	for n := 2; !sameColumns(list); n++ { // a list from an older version keeps its own columns
		list = filepath.Join(base, "devices-"+strconv.Itoa(n)+".csv")
	}
	_, statErr := os.Stat(list)
	f, err := os.OpenFile(list, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return "", "", textf("Could not write to the stick: %v", "روی فلش نوشته نشد: %v", err)
	}
	defer f.Close()
	if statErr != nil {
		f.WriteString(csvHead)
	}
	for i, c := range row { // keep Excel from running text as a formula
		if c != "" && strings.ContainsRune("=+-@\t\r", rune(c[0])) {
			row[i] = "'" + c
		}
	}
	w := csv.NewWriter(f)
	w.UseCRLF = true
	w.Write(append([]string{time.Now().Format("2006-01-02 15:04")}, append(row, sum)...))
	w.Flush()
	if err := w.Error(); err != nil {
		return "", "", err
	}
	if err := f.Sync(); err != nil {
		return "", "", err
	}
	return "HardwareReports/" + name + ".html", sum, nil
}

func sameColumns(list string) bool {
	b, err := os.ReadFile(list)
	return err != nil || len(b) == 0 || strings.HasPrefix(string(b), csvHead)
}

func writeSync(path string, b []byte) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err = f.Write(b); err != nil {
		return err
	}
	return f.Sync()
}
