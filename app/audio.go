package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

const rate = 48000

type PCM struct {
	Dev  string `json:"dev"`
	Name string `json:"name"`
}

var pcmRe = regexp.MustCompile(`card (\d+): \S+ \[([^\]]*)\], device (\d+): ([^\[]*)\[`)

// pcms lists sound devices, analog outputs before HDMI ones.
func pcms(tool string) []PCM {
	var first, rest []PCM
	for _, m := range pcmRe.FindAllStringSubmatch(run(5*time.Second, tool, "-l"), -1) {
		d := PCM{"plughw:" + m[1] + "," + m[3], m[2] + " " + strings.TrimSpace(m[4])}
		if l := strings.ToLower(d.Name); strings.Contains(l, "hdmi") || strings.Contains(l, "displayport") {
			rest = append(rest, d)
		} else {
			first = append(first, d)
		}
	}
	return append(append([]PCM{}, first...), rest...)
}

var unmuted = map[string]bool{}
var unmuteMu sync.Mutex

// unmute raises playback and capture controls once per sound card; many drivers
// start muted. Newer laptops load their sound driver seconds after the app
// starts, so this also runs whenever a sound page opens.
func unmute() {
	unmuteMu.Lock()
	defer unmuteMu.Unlock()
	for _, d := range pcms("aplay") {
		card := strings.TrimPrefix(strings.Split(d.Dev, ",")[0], "plughw:")
		if unmuted[card] {
			continue
		}
		unmuted[card] = true
		run(5*time.Second, "alsaucm", "-c", "hw:"+card, "set", "_verb", "HiFi", "set", "_enadev", "Speaker", "set", "_enadev", "Mic")
		for _, c := range []string{"Master", "Speaker", "Headphone", "PCM", "Bass Speaker"} {
			run(3*time.Second, "amixer", "-c", card, "-q", "sset", c, "85%", "unmute")
		}
		for _, c := range []string{"Capture", "Dmic0", "Mic Boost", "Internal Mic Boost"} {
			v := "80%"
			if strings.Contains(c, "Boost") {
				v = "33%"
			}
			run(3*time.Second, "amixer", "-c", card, "-q", "sset", c, v, "cap")
		}
	}
}

func wav(samples []int16) []byte {
	var b bytes.Buffer
	n := uint32(len(samples) * 2)
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, n+36)
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, struct {
		Size       uint32
		Fmt, Ch    uint16
		Rate, Bps  uint32
		Align, Bit uint16
	}{16, 1, 2, rate, rate * 4, 4, 16})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, n)
	binary.Write(&b, binary.LittleEndian, samples)
	return b.Bytes()
}

// tone builds a rising two-note chime on one side; "sweep" covers the whole
// range on both sides so that rattling speakers are heard.
func tone(side string) []int16 {
	dur := 1.4
	if side == "sweep" {
		dur = 5
	}
	n := int(dur * rate)
	out := make([]int16, n*2)
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / rate
		f := 523.25
		if t > dur/2 {
			f = 783.99
		}
		if side == "sweep" {
			f = 120 * math.Pow(100, t/dur)
		}
		phase += 2 * math.Pi * f / rate
		env := math.Min(1, math.Min(t/0.02, (dur-t)/0.15))
		v := int16(math.Sin(phase) * env * 14000)
		if side != "right" {
			out[i*2] = v
		}
		if side != "left" {
			out[i*2+1] = v
		}
	}
	return out
}

var playMu sync.Mutex

// devRe is the only form of device name accepted: ALSA would take others as
// instructions, such as writing to a file.
var devRe = regexp.MustCompile(`^plughw:\d+,\d+$`)

func play(dev string, samples []int16) error {
	if !devRe.MatchString(dev) {
		return Text{"Unknown sound device", "دستگاه صوتی ناشناخته"}
	}
	playMu.Lock()
	defer playMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "aplay", "-q", "-D", dev, "-")
	c.Stdin = bytes.NewReader(wav(samples))
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}

var mic struct {
	sync.Mutex
	level float64
	busy  bool
}

func micLevel() float64 { mic.Lock(); defer mic.Unlock(); return mic.level }

// recordAndPlay captures a few seconds, reporting the level as it goes, then
// plays the recording back.
func recordAndPlay(in, out string, seconds int) (peak float64, err error) {
	if !devRe.MatchString(in) {
		return 0, Text{"Unknown sound device", "دستگاه صوتی ناشناخته"}
	}
	mic.Lock()
	if mic.busy {
		mic.Unlock()
		return 0, Text{"A recording is already running", "ضبط در حال انجام است"}
	}
	mic.busy = true
	mic.Unlock()
	defer func() { mic.Lock(); mic.busy, mic.level = false, 0; mic.Unlock() }()
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(seconds+4)*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "arecord", "-q", "-D", in, "-t", "raw", "-f", "S16_LE", "-c", "2", "-r", fmt.Sprint(rate), "-d", fmt.Sprint(seconds))
	var stderr bytes.Buffer
	c.Stderr = &stderr
	pipe, err := c.StdoutPipe()
	if err != nil {
		return 0, err
	}
	if err = c.Start(); err != nil {
		return 0, err
	}
	var rec []int16
	buf := make([]int16, rate/5) // 100 ms, stereo
	for binary.Read(pipe, binary.LittleEndian, buf) == nil {
		rec = append(rec, buf...)
		mean := 0.0
		for _, v := range buf {
			mean += float64(v) / float64(len(buf))
		}
		sum := 0.0
		for _, v := range buf {
			sum += (float64(v) - mean) * (float64(v) - mean)
		}
		rms := math.Sqrt(sum/float64(len(buf))) / 32768
		lv := max(0, min(1, 1+20*math.Log10(rms+1e-6)/60)) // -60 dB to 0 dB
		if len(rec) > rate/2 {                             // skip the switch-on click
			peak = max(peak, lv)
		}
		mic.Lock()
		mic.level = lv
		mic.Unlock()
	}
	c.Wait()
	if len(rec) == 0 {
		return 0, fmt.Errorf("%s", strings.TrimSpace(stderr.String()))
	}
	mic.Lock()
	mic.level = 0
	mic.Unlock()
	if out != "" {
		err = play(out, rec)
	}
	return peak, err
}
