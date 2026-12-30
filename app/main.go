// Command bench is the hardware check app that runs on the bootable stick. It
// reads the machine's hardware, runs the tests and serves the interface to the
// full-screen browser on the same machine.
//
// Author: Kooolak
//
// The public name of the app is set in brand.env.
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed all:web
var web embed.FS

var version = "dev"

var invMu sync.Mutex // guards the two below, and is never held while hardware is read
var inventory *Inventory
var invAt time.Time   // when reading it began
var readMu sync.Mutex // one reader at a time

func lastInventory() (*Inventory, time.Time) {
	invMu.Lock()
	defer invMu.Unlock()
	return inventory, invAt
}

// getInventory reads the hardware again when asked to or after a minute. While a
// drive is being erased it may not answer, so then the last reading stands.
func getInventory(fresh bool) Inventory {
	asked := time.Now()
	last, at := lastInventory()
	if last != nil && (!fresh && asked.Sub(at) <= time.Minute || runner.erasing()) {
		return *last
	}
	if last == nil || fresh {
		readMu.Lock()
	} else if !readMu.TryLock() { // someone else is reading already; do not wait for them
		return *last
	}
	defer readMu.Unlock()
	if last, at = lastInventory(); last != nil && at.After(asked) { // read while this call waited
		return *last
	}
	began := time.Now()
	i := readInventory()
	invMu.Lock()
	inventory, invAt = &i, began
	invMu.Unlock()
	runner.keepOnly(i.Disks)
	return i
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func replyErr(w http.ResponseWriter, err error) {
	if err != nil {
		t, ok := err.(Text)
		if !ok {
			t = Text{err.Error(), err.Error()}
		}
		reply(w, map[string]Text{"error": t})
		return
	}
	reply(w, map[string]bool{"ok": true})
}

var errErasing = Text{"A drive is being erased. Stop it and wait until it has stopped.", "یک دیسک در حال پاک شدن است. متوقفش کنید و صبر کنید تا بایستد."}

func main() {
	addr := "127.0.0.1:8080"
	if a := os.Getenv("BENCH_ADDR"); a != "" {
		addr = a
	}
	go pollLive()
	if fixture == "" {
		go unmute()
	}
	mux := http.NewServeMux()
	sub, _ := fs.Sub(web, "web")
	mux.Handle("GET /", http.FileServerFS(sub))
	mux.HandleFunc("GET /api/inventory", func(w http.ResponseWriter, r *http.Request) {
		reply(w, getInventory(r.URL.Query().Has("fresh")))
	})
	mux.HandleFunc("GET /api/live", func(w http.ResponseWriter, r *http.Request) {
		l := getLive()
		l.MicLevel = micLevel()
		reply(w, map[string]any{"live": l, "jobs": runner.snapshot(), "version": version})
	})
	post := func(path string, h func(w http.ResponseWriter, dec *json.Decoder)) {
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) { h(w, json.NewDecoder(r.Body)) })
	}
	post("/api/start", func(w http.ResponseWriter, dec *json.Decoder) {
		var q []struct{ Kind, Target, Mode string }
		if err := dec.Decode(&q); err != nil {
			replyErr(w, err)
			return
		}
		known, serial := map[string]bool{}, map[string]string{}
		inv := getInventory(false)
		for _, d := range inv.Disks {
			known["disk:"+d.Name], known["smart:"+d.Name] = true, true
			serial["disk:"+d.Name], serial["smart:"+d.Name] = d.Serial, d.Serial
		}
		for _, b := range inv.Batteries {
			known["battery:"+b.Name] = true
		}
		for _, g := range inv.GPUs {
			known["gpu:"+g.Slot] = g.Testable
		}
		known["cpu:"], known["ram:"] = true, true // erasing is not a test and has its own door below
		for _, j := range q {
			if known[j.Kind+":"+j.Target] {
				runner.add(j.Kind, j.Target, j.Mode, serial[j.Kind+":"+j.Target])
			}
		}
		replyErr(w, nil)
	})
	post("/api/stop", func(w http.ResponseWriter, dec *json.Decoder) {
		var q struct{ Key string }
		dec.Decode(&q)
		runner.stop(q.Key)
		replyErr(w, nil)
	})
	mux.HandleFunc("GET /api/audio", func(w http.ResponseWriter, r *http.Request) {
		if fixture == "" {
			unmute()
		}
		reply(w, map[string]any{"out": pcms("aplay"), "in": pcms("arecord")})
	})
	post("/api/tone", func(w http.ResponseWriter, dec *json.Decoder) {
		var q struct{ Dev, Side string }
		dec.Decode(&q)
		replyErr(w, play(q.Dev, tone(q.Side)))
	})
	post("/api/mic", func(w http.ResponseWriter, dec *json.Decoder) {
		var q struct{ In, Out string }
		dec.Decode(&q)
		peak, err := recordAndPlay(q.In, q.Out, 4)
		if err != nil && peak == 0 {
			replyErr(w, err)
			return
		}
		reply(w, map[string]any{"peak": peak})
	})
	mux.HandleFunc("GET /api/erase", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{"allowed": eraseAllowed(), "drives": eraseTargets()})
	})
	post("/api/erase/ask", func(w http.ResponseWriter, dec *json.Decoder) {
		var q struct{ Target string }
		dec.Decode(&q)
		if runner.erasing() {
			replyErr(w, errErasing)
			return
		}
		key, err := eraseRequests.ask(q.Target, eraseAllowed(), readDisks(), bootDisk(), time.Now())
		if err != nil {
			replyErr(w, err)
			return
		}
		reply(w, map[string]string{"key": key})
	})
	post("/api/erase/confirm", func(w http.ResponseWriter, dec *json.Decoder) {
		var q struct {
			Key, Typed string
			Sure, Full bool
		}
		dec.Decode(&q)
		if fixture != "" {
			replyErr(w, errLocked)
			return
		}
		if runner.erasing() {
			replyErr(w, errErasing)
			return
		}
		d, err := eraseRequests.confirm(q.Key, q.Typed, q.Sure, eraseAllowed(), readDisks(), bootDisk(), time.Now())
		if err != nil {
			replyErr(w, err)
			return
		}
		if len(readBatteries()) > 0 && !acOnline() {
			replyErr(w, Text{"Connect the charger first.", "اول شارژر را وصل کنید."})
			return
		}
		if !runner.erase(d, map[bool]string{true: "full", false: "quick"}[q.Full]) {
			replyErr(w, Text{"A test is running. Wait for it to finish, or stop it.", "یک تست در حال اجراست. صبر کنید تمام شود یا متوقفش کنید."})
			return
		}
		replyErr(w, nil)
	})
	mux.HandleFunc("GET /api/wifi", func(w http.ResponseWriter, r *http.Request) { reply(w, scanWifi()) })
	mux.HandleFunc("GET /api/targets", func(w http.ResponseWriter, r *http.Request) { reply(w, saveTargets()) })
	post("/api/save", func(w http.ResponseWriter, dec *json.Decoder) {
		var q struct {
			Dev, HTML string
			Data      json.RawMessage
			Row       []string
		}
		if err := dec.Decode(&q); err != nil {
			replyErr(w, err)
			return
		}
		path, sum, err := saveReport(q.Dev, q.HTML, q.Data, q.Row)
		if err != nil {
			replyErr(w, err)
			return
		}
		reply(w, map[string]string{"path": path, "sum": sum})
	})
	post("/api/power", func(w http.ResponseWriter, dec *json.Decoder) {
		var q struct {
			Action string
			Force  bool // cut the power although an erase is stuck
		}
		dec.Decode(&q)
		arg := map[string]string{"off": "poweroff", "reboot": "reboot", "firmware": "reboot"}[q.Action]
		if on, stuck := runner.eraseState(); on {
			cmd, known := map[string]int{"off": syscall.LINUX_REBOOT_CMD_POWER_OFF, "reboot": syscall.LINUX_REBOOT_CMD_RESTART}[q.Action]
			if !q.Force || !stuck || !known {
				replyErr(w, errErasing)
				return
			}
			replyErr(w, nil)
			if fixture == "" {
				// An orderly shutdown would wait for the drive. Saved reports are already on the stick.
				go func() {
					time.Sleep(300 * time.Millisecond) // for the answer to go out
					log.Print("switching off during an erase: ", syscall.Reboot(cmd))
				}()
			}
			return
		}
		if arg == "" || fixture != "" {
			replyErr(w, nil)
			return
		}
		args := []string{arg}
		if q.Action == "firmware" {
			args = append(args, "--firmware-setup")
		}
		replyErr(w, exec.Command("systemctl", args...).Start())
	})
	log.Fatal(http.ListenAndServe(addr, guard(addr, http.MaxBytesHandler(mux, 16<<20))))
}

// guard answers only the app's own page. A name that another page or program
// points at this machine is refused, and the page can load nothing from outside.
func guard(addr string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); r.Host != addr || o != "" && o != "http://"+addr {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self' data:; img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}

type Wifi struct {
	Count int     `json:"count"`
	Best  float64 `json:"best"` // dBm
	Error Text    `json:"error"`
	Has5G bool    `json:"has5g"`
}

// scanWifi proves that the radio and its antenna work without joining a network.
func scanWifi() Wifi {
	r := Wifi{Best: -100}
	run(3*time.Second, "rfkill", "unblock", "wifi")
	for _, n := range readNICs() {
		if n.Kind != "wifi" {
			continue
		}
		run(3*time.Second, "ip", "link", "set", n.Name, "up")
		out := run(15*time.Second, "iw", "dev", n.Name, "scan")
		if !strings.Contains(out, "BSS ") { // a card that was only just switched on may still be busy
			time.Sleep(2 * time.Second)
			out = run(15*time.Second, "iw", "dev", n.Name, "scan")
		}
		for _, l := range strings.Split(out, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "BSS ") {
				r.Count++
			}
			var v float64
			if strings.HasPrefix(l, "signal:") {
				json.Unmarshal([]byte(strings.Fields(l)[1]), &v)
				r.Best = max(r.Best, v)
			}
			if strings.HasPrefix(l, "freq: 5") || strings.HasPrefix(l, "freq: 6") {
				r.Has5G = true
			}
		}
	}
	if r.Count == 0 {
		r.Error = Text{"No networks were found. Check the Wi-Fi switch and the card's antenna.", "هیچ شبکه‌ای پیدا نشد. کلید یا دکمه وای‌فای دستگاه و آنتن کارت را چک کنید."}
	}
	return r
}
