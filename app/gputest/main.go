// Command gputest checks one graphics chip. It draws pictures whose every pixel is
// known in advance, cold and hot, and fills the video memory with patterns and
// reads them back. It runs as its own process, so a crashing graphics driver
// cannot take the app down.
//
// Usage: gputest NODE MEMORY-MB quick|full. It prints one line of JSON per step.
//
// Author: Kooolak
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// Line is one step of the test, as printed.
type Line struct {
	Step     string  `json:"step,omitempty"` // calc, memory, heat, again
	Progress float64 `json:"progress"`
	Done     bool    `json:"done,omitempty"`
	Renderer string  `json:"renderer,omitempty"`
	Version  string  `json:"version,omitempty"`
	Pixels   int64   `json:"pixels"`   // checked against a known answer
	Wrong    int64   `json:"wrong"`    // places where a check found a wrong value
	MemoryMB int     `json:"memoryMB"` // video memory filled and read back
	MemWrong int64   `json:"memWrong"`
	Rate     float64 `json:"rate"`               // pictures a second at the end of the heat
	RateMax  float64 `json:"rateMax"`            // and at its fastest
	Error    string  `json:"error,omitempty"`    // the test could not run
	Reset    bool    `json:"reset,omitempty"`    // the chip hung and was reset
	Skewed   bool    `json:"skewed,omitempty"`   // always the same unexpected answer: the driver, not the chip
	Old      bool    `json:"old,omitempty"`      // an old chip, tested with simpler drawing
	Software bool    `json:"software,omitempty"` // drawn by the processor, so nothing was tested
}

var out Line

// fault makes the software renderer give wrong answers, to prove that they are caught.
var fault bool

// rough makes it divide the way many old chips do: times a rounded 1/61.
var rough bool

func say(step string, progress float64) {
	out.Step, out.Progress = step, progress
	json.NewEncoder(os.Stdout).Encode(out)
}

const size = 1024
const rounds = 64

// The same calculation as calcShader, done by the processor.
func mix(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ x>>16
}

func answer(x, y, seed uint32) [4]uint32 {
	a, b, c, d := x+seed, y^seed, x*31+y, seed
	for i := uint32(0); i < rounds; i++ {
		a = mix(a + d + i)
		b = mix(b ^ a)
		c = mix(c + b)
		d = mix(d ^ c)
	}
	return [4]uint32{a, b, c, d}
}

func answers(seed uint32) []uint32 {
	v := make([]uint32, size*size*4)
	var wg sync.WaitGroup
	n := runtime.NumCPU()
	for w := 0; w < n; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := w; y < size; y += n {
				for x := 0; x < size; x++ {
					p := answer(uint32(x), uint32(y), seed)
					copy(v[(y*size+x)*4:], p[:])
				}
			}
		}()
	}
	wg.Wait()
	return v
}

const fullScreen = `void main(){ gl_Position = vec4(vec2(gl_VertexID & 1, gl_VertexID >> 1) * 4.0 - 1.0, 0.0, 1.0); }`

const mixer = `uint mixr(uint x){ x ^= x >> 16; x *= 0x7feb352du; x ^= x >> 15; x *= 0x846ca68bu; return x ^ (x >> 16); }
`

const calcShader = mixer + `uniform uint seed; uniform int rounds; out uvec4 o;
void main(){ uint x = uint(gl_FragCoord.x), y = uint(gl_FragCoord.y);
 uint a = x + seed, b = y ^ seed, c = x * 31u + y, d = seed;
 for (int i = 0; i < rounds; i++) { a = mixr(a + d + uint(i)); b = mixr(b ^ a); c = mixr(c + b); d = mixr(d ^ c); }
 o = uvec4(a, b, c, d); }`

// Leaves a mark only where two pictures differ; a query then tells if any did.
const compareShader = `uniform usampler2D got, want; out uvec4 o;
void main(){ ivec2 p = ivec2(gl_FragCoord.xy); if (texelFetch(got, p, 0) == texelFetch(want, p, 0)) discard; o = uvec4(1u); }`

const pattern = `uint value(uint kind, uint block){ uvec2 p = uvec2(gl_FragCoord.xy); uint n = p.y * 2048u + p.x + (block << 22);
 return kind == 0u ? n : kind == 1u ? ~n : kind == 2u ? mixr(n) : kind == 3u ? ((p.x ^ p.y) & 1u) * 0xffffffffu : 0xaaaaaaaau ^ (((p.x ^ p.y) & 1u) * 0xffffffffu); }
`
const fillShader = mixer + pattern + `uniform uint kind, block; out uvec4 o; void main(){ o = uvec4(value(kind, block)); }`
const readShader = mixer + pattern + `uniform uint kind, block; uniform usampler2D got; out uvec4 o;
void main(){ if (texelFetch(got, ivec2(gl_FragCoord.xy), 0).r == value(kind, block)) discard; o = uvec4(1u); }`

// A field of lit, textured, see-through rings: triangles, depth, filtering and blending.
const ringVertex = `uniform float turn; out vec3 n; out vec2 uv; flat out float k;
void main(){ int i = gl_VertexID, q = i / 6, c = i - q * 6; ivec2 g = ivec2(q % 96, (q / 96) % 32) + ivec2(c == 1 || c == 2 || c == 4, c == 2 || c == 4 || c == 5);
 k = float(gl_InstanceIDX); float u = float(g.x) / 96.0 * 6.2831853, v = float(g.y) / 32.0 * 6.2831853;
 vec3 r = vec3(cos(u), sin(u), 0.0); n = r * cos(v) + vec3(0, 0, sin(v)); vec3 p = r * 0.55 + n * 0.22;
 float a = turn + k * 0.7, s = sin(a), t = cos(a); mat3 m = mat3(t, 0, -s, 0, 1, 0, s, 0, t) * mat3(1, 0, 0, 0, t, s, 0, -s, t);
 n = m * n; p = m * p * 0.6 + vec3(mod(k, 3.0) - 1.0, floor(k / 3.0) - 1.0, 0.0) * 0.6; uv = vec2(u, v) * 2.0; gl_Position = vec4(p.xy, p.z * 0.5, 1.0); }`
const ringFragment = `uniform sampler2D tex; in vec3 n; in vec2 uv; flat in float k; out vec4 o;
void main(){ float l = 0.25 + 0.75 * max(dot(normalize(n), normalize(vec3(0.4, 0.6, -0.7))), 0.0); o = vec4(texture(tex, uv).rgb * l, 0.6 + 0.04 * k); }`

type test struct {
	calc, compare, fill, read, rings uint32
	seedAt, turnAt                   int32
	work, want, mark, small          uint32
	picture, depth, skin             uint32
	fbo                              uint32
	queries                          [128]uint32
	first                            []uint32 // the first drawing of the rings
	buf                              []uint32
}

func prepare() (*test, error) {
	t := &test{buf: make([]uint32, size*size*4)}
	var err error
	for _, p := range []struct {
		to   *uint32
		v, f string
	}{{&t.calc, fullScreen, calcShader}, {&t.compare, fullScreen, compareShader}, {&t.fill, fullScreen, fillShader}, {&t.read, fullScreen, readShader},
		{&t.rings, strings.Replace(ringVertex, "gl_InstanceIDX", "i / 18432", 1), ringFragment}} {
		if *p.to, err = program(p.v, p.f); err != nil {
			return nil, err
		}
	}
	t.seedAt, t.turnAt = glGetUniformLoc(t.calc, "seed"), glGetUniformLoc(t.rings, "turn")
	glUseProgram(t.calc)
	glUniform1i(glGetUniformLoc(t.calc, "rounds"), rounds)
	glUseProgram(t.compare)
	glUniform1i(glGetUniformLoc(t.compare, "want"), 1)
	t.work, t.want = texture(rgba32ui, size, size, 1), texture(rgba32ui, size, size, 1)
	t.mark, t.small = texture(rgba32ui, size, size, 1), texture(r32ui, 2048, 2048, 1)
	t.picture, t.depth = texture(rgba8, size, size, 1), texture(depth24, size, size, 1)
	t.skin = texture(rgba8, 256, 256, 9)
	px := make([]byte, 256*256*4)
	for i := range px {
		px[i] = byte(mix(uint32(i/4)*3+uint32(i%4)) & 127)
		if x, y := i/4%256, i/1024; (x/32+y/32)%2 == 0 {
			px[i] += 128
		}
	}
	glTexSubImage2D(texture2D, 0, 0, 0, 256, 256, rgba, unsignedByte, unsafe.Pointer(&px[0]))
	glGenerateMipmap(texture2D)
	glTexParameteri(texture2D, 0x2800, 0x2601) // linear, with all sizes
	glTexParameteri(texture2D, 0x2801, 0x2703)
	glGenFramebuffers(1, &t.fbo)
	glBindFramebuffer(framebuffer, t.fbo)
	target(t.work)
	if glCheckFramebuffer(framebuffer) != 0x8CD5 {
		return nil, fmt.Errorf("the driver cannot draw whole numbers")
	}
	glGenQueries(int32(len(t.queries)), &t.queries[0])
	glViewport(0, 0, size, size)
	if e := glGetError(); e != 0 {
		return nil, fmt.Errorf("driver error 0x%x", e)
	}
	return t, nil
}

func (t *test) drawCalc(seed uint32) {
	target(t.work)
	glUseProgram(t.calc)
	glUniform1ui(t.seedAt, seed)
	glDrawArrays(triangles, 0, 3)
}

func bind(unit, tex uint32) {
	glActiveTexture(0x84C0 + unit)
	glBindTexture(texture2D, tex)
}

// drawCompare compares the drawing with the known picture on the chip itself.
func (t *test) drawCompare() {
	target(t.mark)
	bind(0, t.work)
	bind(1, t.want)
	glUseProgram(t.compare)
	glDrawArrays(triangles, 0, 3)
	glActiveTexture(0x84C0)
}

func (t *test) setAnswers(v []uint32) {
	bind(0, t.want)
	glTexSubImage2D(texture2D, 0, 0, 0, size, size, rgbaInteger, unsignedInt, unsafe.Pointer(&v[0]))
}

func (t *test) wrong(want []uint32) (n int64) {
	target(t.work)
	glReadPixels(0, 0, size, size, rgbaInteger, unsignedInt, unsafe.Pointer(&t.buf[0]))
	return differences(t.buf, want)
}

func differences(got, want []uint32) (n int64) {
	for i := 0; i+4 <= len(want); i += 4 {
		if [4]uint32(got[i:i+4]) != [4]uint32(want[i:i+4]) {
			n++
		}
	}
	return
}

// drawRings draws the scene and compares it with the first time it was drawn.
func (t *test) drawRings() (n int64) {
	target(t.picture)
	glFramebufferTex(framebuffer, depthAttachment, texture2D, t.depth, 0)
	glEnable(0x0B71)
	glEnable(0x0BE2)
	glBlendFunc(0x0302, 0x0303)
	glClearColor(0.05, 0.1, 0.2, 1)
	glClear(0x4100)
	glUseProgram(t.rings)
	bind(0, t.skin)
	glUniform1f(t.turnAt, 0.8)
	glDrawArrays(triangles, 0, 9*18432)
	glDisable(0x0B71)
	glDisable(0x0BE2)
	got := t.buf[:size*size]
	glReadPixels(0, 0, size, size, rgba, unsignedByte, unsafe.Pointer(&got[0]))
	glFramebufferTex(framebuffer, depthAttachment, texture2D, 0, 0)
	if t.first == nil {
		t.first = append(t.first, got...)
		return 0
	}
	for i, v := range got {
		if v != t.first[i] {
			n++
		}
	}
	return
}

// check draws the known pictures for a while and compares them on the processor.
func (t *test) check(step string, from, to float64, d time.Duration) {
	want := [][]uint32{answers(1), answers(0xC0FFEE)}
	for i, t0 := 0, time.Now(); time.Since(t0) < d || i < 4; i++ {
		t.drawCalc([]uint32{1, 0xC0FFEE}[i%2])
		n := t.wrong(want[i%2])
		if n > 0 && step == "calc" && i == 0 && t.alwaysSame() {
			out.Skewed = true
			return
		}
		out.Wrong += n + t.drawRings()
		out.Pixels += 2 * size * size
		if lost() {
			return
		}
		say(step, from+(to-from)*min(time.Since(t0).Seconds()/d.Seconds(), 1))
	}
	t.setAnswers(want[1])
}

// alwaysSame tells a driver that gets the calculation wrong from a chip that
// makes mistakes: a mistake is not repeated pixel by pixel.
func (t *test) alwaysSame() bool {
	first := append([]uint32{}, t.buf...)
	for range 8 {
		t.drawCalc(1)
		if t.wrong(first) > 0 {
			return false
		}
	}
	return true
}

func lost() bool {
	if glResetStatus() != 0 {
		out.Reset = true
	}
	return out.Reset
}

// heat keeps the chip fully busy. Every picture is compared.
func (t *test) heat(from, to float64, d time.Duration) {
	batch, t0 := 1, time.Now()
	for time.Since(t0) < d {
		s := time.Now()
		for i := range batch {
			seed := uint32(0xC0FFEE)
			if fault && out.Wrong == 0 {
				seed++
			}
			t.drawCalc(seed)
			glBeginQuery(anySamples, t.queries[i])
			t.drawCompare()
			glEndQuery(anySamples)
		}
		glFlush()
		for i := range batch {
			if t.found(i) {
				out.Wrong++
			}
		}
		if lost() {
			return
		}
		el := time.Since(s).Seconds()
		out.Pixels += int64(batch) * size * size
		out.Rate = float64(batch) / el
		out.RateMax = max(out.RateMax, out.Rate)
		// Short batches keep the screen responsive and never look like a hang.
		if el < 0.08 && batch < len(t.queries) {
			batch *= 2
		} else if el > 0.3 && batch > 1 {
			batch /= 2
		}
		say("heat", from+(to-from)*min(time.Since(t0).Seconds()/d.Seconds(), 1))
	}
}

// found waits for a comparison and says whether it met a difference.
func (t *test) found(i int) bool {
	var differs uint32
	glGetQueryuiv(t.queries[i], queryResult, &differs)
	return differs != 0
}

// count adds up the wrong blocks of one pass. When every block is wrong although all
// pictures so far, which lie in the same memory, were right, the driver gets the
// pattern wrong and says nothing about the memory.
func count(wrong, blocks int) {
	if wrong > 1 && wrong == blocks && out.Wrong == 0 {
		out.Skewed = true
		return
	}
	out.MemWrong += int64(wrong)
}

// memory fills video memory with patterns and reads all of it back.
func (t *test) memory(from, to float64, wantMB int, full bool) {
	const each = 16 // MB per block of 2048 x 2048 numbers
	var blocks []uint32
	defer func() {
		for i := range blocks {
			glDeleteTextures(1, &blocks[i])
		}
		glGetError()
	}()
	glViewport(0, 0, 2048, 2048)
	defer glViewport(0, 0, size, size)
	for glGetError() != 0 {
	}
	for len(blocks)*each+each <= wantMB {
		b := texture(r32ui, 2048, 2048, 1)
		blocks = append(blocks, b)
		if glGetError() != 0 {
			break
		}
	}
	passes, kinds := 1, uint32(3)
	if full {
		passes, kinds = 3, 5
	}
	total, done := float64(passes*int(kinds)*2*len(blocks)), 0.0
	for pass := 0; pass < passes; pass++ {
		for k := uint32(0); k < kinds; k++ {
			step := func(i int) {
				if done++; i%16 == 15 {
					glFinish()
					say("memory", from+(to-from)*done/total)
				}
			}
			run := func(p uint32, i int, onto uint32) {
				target(onto)
				glUseProgram(p)
				glUniform1ui(glGetUniformLoc(p, "kind"), k)
				glUniform1ui(glGetUniformLoc(p, "block"), uint32(i+pass*7))
				glDrawArrays(triangles, 0, 3)
				step(i)
			}
			for i, b := range blocks {
				if fault && i == 1 {
					run(t.fill, i+1, b)
				} else {
					run(t.fill, i, b)
				}
			}
			if glGetError() == outOfMemory || lost() {
				return
			}
			wrong := 0
			for i, b := range blocks {
				bind(0, b)
				glBeginQuery(anySamples, t.queries[0])
				run(t.read, i, t.small)
				glEndQuery(anySamples)
				if t.found(0) {
					wrong++
				}
			}
			if count(wrong, len(blocks)); lost() || out.Skewed {
				return
			}
			out.MemoryMB = len(blocks) * each
		}
	}
}

func main() {
	runtime.LockOSThread()
	node, mb, full := os.Args[1], 0, os.Args[3] == "full"
	mb, _ = strconv.Atoi(os.Args[2])
	if node == "software" {
		node, fault = "", slices.Contains(os.Args, "fault")
		old, rough = slices.Contains(os.Args, "old"), slices.Contains(os.Args, "rough")
	}
	fail := func(err error) {
		out.Error, out.Done = err.Error(), true
		say("", 1)
		os.Exit(0)
	}
	if err := open(node); err != nil {
		fail(err)
	}
	out.Renderer, out.Version = glGetString(0x1F01), glGetString(0x1F02)
	if r := strings.ToLower(out.Renderer); strings.Contains(r, "llvmpipe") || strings.Contains(r, "softpipe") || strings.Contains(r, "swrast") {
		out.Software = true
		if node != "" {
			out.Done = true
			say("", 1)
			return
		}
	}
	var t interface {
		check(step string, from, to float64, d time.Duration)
		memory(from, to float64, wantMB int, full bool)
		heat(from, to float64, d time.Duration)
	}
	var err error
	if out.Old = old; old {
		t, err = prepareOld()
	} else {
		t, err = prepare()
	}
	if err != nil {
		fail(err)
	}
	cold, heat, hot := 5*time.Second, 30*time.Second, 4*time.Second
	if full {
		cold, heat, hot = 15*time.Second, 5*time.Minute, 15*time.Second
	}
	say("calc", 0)
	steps := []func(){
		func() { t.check("calc", 0, 0.1, cold) },
		func() { t.memory(0.1, 0.3, mb, full) },
		func() { t.heat(0.3, 0.9, heat) },
		func() { t.check("again", 0.9, 1, hot) },
	}
	for _, f := range steps {
		if f(); out.Reset || out.Skewed {
			break
		}
	}
	out.Done = true
	say("", 1)
}
