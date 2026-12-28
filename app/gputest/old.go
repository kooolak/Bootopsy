package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unsafe"
)

// The test for chips from before about 2010, which only know OpenGL ES 2. They have
// no whole numbers, so the known answers are made of small ones that even their
// 24-bit fractions hold exactly.

const (
	oldSize  = 512
	oldSteps = 16 // times the picture is worked over
	oldBlock = 1024
	prime    = 61
)

const oldVertex = `attribute vec4 at; varying vec2 uv; void main(){ uv = at.xy * 0.5 + 0.5; gl_Position = at; }`

// Dividing is not exact, so half a step is added to land well inside the right number.
const oldWrap = `vec4 wrap(vec4 v){ return v - 61.0 * floor((v + 0.5) / 61.0); }
vec4 num(vec4 v){ return floor(v * 255.0 + 0.5); }
`
const oldCalc = oldWrap + `uniform sampler2D tex; varying vec2 uv;
void main(){ vec4 v = num(texture2D(tex, uv));
 v = wrap(v * 37.0 + v.yzwx + 11.0); v = wrap(v * 23.0 + v.wxyz + vec4(5.0, 17.0, 29.0, 43.0)); v = wrap(v * v.zwxy + v.yzwx + 1.0);
 gl_FragColor = v / 255.0; }`
const oldCompare = `uniform sampler2D tex, want; varying vec2 uv;
void main(){ gl_FragColor = min(abs(texture2D(tex, uv) - texture2D(want, uv)) * 255.0, 1.0); }`

// The same half step again, as p can be an exact multiple.
const oldFill = oldWrap + `uniform vec4 k; varying vec2 uv;
void main(){ vec2 p = floor(uv * 1024.0); vec4 a = wrap(vec4(p.x, p.y, floor((p.x + 0.5) / 61.0), floor((p.y + 0.5) / 61.0)));
 gl_FragColor = wrap(a * k.x + a.yzwx * k.y + a.zwxy + k.z) * k.w / 255.0; }`
const oldSceneVertex = `attribute vec4 at; attribute vec2 skin; varying vec2 uv; void main(){ uv = skin; gl_Position = at; }`
const oldScene = `uniform sampler2D tex; varying vec2 uv; void main(){ gl_FragColor = texture2D(tex, uv) * vec4(1.0, 0.9, 0.8, 0.7); }`

func oldAnswer(v [4]int) [4]int {
	for range oldSteps {
		a, add := v, [4]int{5, 17, 29, 43}
		for i := range v {
			v[i] = (a[i]*37 + a[(i+1)%4] + 11) % prime
		}
		a = v
		for i := range v {
			v[i] = (a[i]*23 + a[(i+3)%4] + add[i]) % prime
		}
		a = v
		for i := range v {
			v[i] = (a[i]*a[(i+2)%4] + a[(i+1)%4] + 1) % prime
		}
	}
	return v
}

func oldPattern(x, y int, k [4]float32) (v [4]byte) {
	a := [4]int{x % prime, y % prime, x / prime, y / prime}
	for i := range v {
		v[i] = byte((a[i]*int(k[0]) + a[(i+1)%4]*int(k[1]) + a[(i+2)%4] + int(k[2])) % prime * int(k[3]))
	}
	return
}

type oldTest struct {
	calc, compare, fill, scene uint32
	start, bad, want, mark     uint32
	turn                       [2]uint32
	picture, depth, skin       uint32
	full, quads                uint32
	kAt                        int32
	answer                     []byte
	first                      []byte
	buf                        []byte
}

func oldTexture(w, h int32, px []byte) uint32 {
	var t uint32
	glGenTextures(1, &t)
	glBindTexture(texture2D, t)
	var p unsafe.Pointer
	if px != nil {
		p = unsafe.Pointer(&px[0])
	}
	glTexImage2D(texture2D, 0, rgba, w, h, 0, rgba, unsignedByte, p)
	for _, n := range [][2]int32{{0x2800, 0x2600}, {0x2801, 0x2600}, {0x2802, 0x812F}, {0x2803, 0x812F}} { // nearest, no repeat
		glTexParameteri(texture2D, uint32(n[0]), n[1])
	}
	return t
}

func buffer(v []float32) uint32 {
	var b uint32
	glGenBuffers(1, &b)
	glBindBuffer(arrayBuffer, b)
	glBufferData(arrayBuffer, len(v)*4, unsafe.Pointer(&v[0]), 0x88E4)
	return b
}

func prepareOld() (*oldTest, error) {
	t := &oldTest{buf: make([]byte, oldBlock*oldBlock*4)}
	var err error
	for _, p := range []struct {
		to   *uint32
		v, f string
	}{{&t.calc, oldVertex, oldCalc}, {&t.compare, oldVertex, oldCompare}, {&t.fill, oldVertex, oldFill}, {&t.scene, oldSceneVertex, oldScene}} {
		if *p.to, err = program(p.v, p.f); err != nil {
			return nil, err
		}
	}
	glUseProgram(t.compare)
	glUniform1i(glGetUniformLoc(t.compare, "want"), 1)
	t.kAt = glGetUniformLoc(t.fill, "k")
	seed, wrong := make([]byte, oldSize*oldSize*4), make([]byte, oldSize*oldSize*4)
	t.answer = make([]byte, len(seed))
	for i := 0; i < len(seed); i += 4 {
		var v [4]int
		for c := range v {
			v[c] = int(mix(uint32(i+c)) % prime)
			seed[i+c] = byte(v[c])
		}
		v = oldAnswer(v)
		for c := range v {
			t.answer[i+c] = byte(v[c])
		}
	}
	copy(wrong, seed)
	wrong[4000] = (wrong[4000] + 1) % prime
	t.start, t.bad, t.want = oldTexture(oldSize, oldSize, seed), oldTexture(oldSize, oldSize, wrong), oldTexture(oldSize, oldSize, t.answer)
	t.mark, t.picture = oldTexture(oldSize, oldSize, nil), oldTexture(oldSize, oldSize, nil)
	t.turn = [2]uint32{oldTexture(oldSize, oldSize, nil), oldTexture(oldSize, oldSize, nil)}
	px := make([]byte, 128*128*4)
	for i := range px {
		px[i] = byte(mix(uint32(i))&127) + byte((i/4%128/16+i/512/16)%2*128)
	}
	t.skin = oldTexture(128, 128, px)
	glGenerateMipmap(texture2D)
	for _, n := range [][2]int32{{0x2800, 0x2601}, {0x2801, 0x2703}, {0x2802, 0x2901}, {0x2803, 0x2901}} { // linear, all sizes, repeat
		glTexParameteri(texture2D, uint32(n[0]), n[1])
	}
	t.full = buffer([]float32{-1, -1, 0, 1, 0, 0, 3, -1, 0, 1, 0, 0, -1, 3, 0, 1, 0, 0})
	var q []float32
	for n := range 200 {
		a, r := float64(n)*0.7, 0.15+float64(n%7)*0.06
		cx, cy := math.Cos(float64(n)*2.4)*0.7, math.Sin(float64(n)*1.7)*0.7
		for _, c := range []int{0, 1, 2, 2, 1, 3} {
			u, v := float64(c&1), float64(c>>1)
			x, y := (u*2-1)*r, (v*2-1)*r
			q = append(q, float32(cx+x*math.Cos(a)-y*math.Sin(a)), float32(cy+x*math.Sin(a)+y*math.Cos(a)), float32(math.Sin(float64(n))*0.8+x*0.3), 1, float32(u*3), float32(v*3))
		}
	}
	t.quads = buffer(q)
	glGenRenderbuffers(1, &t.depth)
	glBindRenderbuffer(renderbuffer, t.depth)
	glRenderbufferStorage(renderbuffer, 0x81A5, oldSize, oldSize)
	var fbo uint32
	glGenFramebuffers(1, &fbo)
	glBindFramebuffer(framebuffer, fbo)
	target(t.mark)
	if glCheckFramebuffer(framebuffer) != 0x8CD5 {
		return nil, errors.New("the driver cannot draw into memory")
	}
	glDisable(0x0BD0) // no dithering
	if e := glGetError(); e != 0 {
		return nil, fmt.Errorf("driver error 0x%x", e)
	}
	return t, nil
}

func shape(b uint32, n int32) {
	glBindBuffer(arrayBuffer, b)
	glEnableVertexAttrib(0)
	glEnableVertexAttrib(1)
	glVertexAttribPointer(0, 4, 0x1406, 0, 24, 0)
	glVertexAttribPointer(1, 2, 0x1406, 0, 24, 16)
	glDrawArrays(triangles, 0, n)
}

// work draws the calculation; the result is in turn[1].
func (t *oldTest) work(from uint32) {
	glViewport(0, 0, oldSize, oldSize)
	glUseProgram(t.calc)
	for i := range oldSteps {
		bind(0, from)
		target(t.turn[i%2])
		shape(t.full, 3)
		from = t.turn[i%2]
	}
}

func readBytes(b []byte, w int32) []byte {
	glReadPixels(0, 0, w, w, rgba, unsignedByte, unsafe.Pointer(&b[0]))
	return b[:w*w*4]
}

func byteDifferences(got, want []byte) (n int64) {
	for i := 0; i+4 <= len(want); i += 4 {
		if [4]byte(got[i:i+4]) != [4]byte(want[i:i+4]) {
			n++
		}
	}
	return
}

func (t *oldTest) drawScene() int64 {
	target(t.picture)
	glFramebufferRenderbuffer(framebuffer, depthAttachment, renderbuffer, t.depth)
	glEnable(0x0B71)
	glEnable(0x0BE2)
	glBlendFunc(0x0302, 0x0303)
	glClearColor(0.05, 0.1, 0.2, 1)
	glClear(0x4100)
	glUseProgram(t.scene)
	bind(0, t.skin)
	shape(t.quads, 1200)
	glDisable(0x0B71)
	glDisable(0x0BE2)
	got := readBytes(t.buf, oldSize)
	glFramebufferRenderbuffer(framebuffer, depthAttachment, renderbuffer, 0)
	if t.first == nil {
		t.first = append(t.first, got...)
		return 0
	}
	return byteDifferences(got, t.first)
}

func (t *oldTest) check(step string, from, to float64, d time.Duration) {
	for i, t0 := 0, time.Now(); time.Since(t0) < d || i < 4; i++ {
		t.work(t.start)
		got := readBytes(t.buf, oldSize)
		n := byteDifferences(got, t.answer)
		if n > 0 && step == "calc" && i == 0 {
			first, same := append([]byte{}, got...), true
			for range 8 {
				t.work(t.start)
				same = same && byteDifferences(readBytes(t.buf, oldSize), first) == 0
			}
			if same {
				out.Skewed = true
				return
			}
		}
		out.Wrong += n + t.drawScene()
		out.Pixels += 2 * oldSize * oldSize
		if lost() {
			return
		}
		say(step, from+(to-from)*min(time.Since(t0).Seconds()/d.Seconds(), 1))
	}
}

// heat keeps the chip busy. Every difference of a batch adds up in one picture.
func (t *oldTest) heat(from, to float64, d time.Duration) {
	batch, t0, none := 1, time.Now(), make([]byte, oldSize*oldSize*4)
	for time.Since(t0) < d {
		s := time.Now()
		target(t.mark)
		glClearColor(0, 0, 0, 0)
		glClear(0x4000)
		for i := range batch {
			if fault && i == 0 && out.Wrong == 0 {
				t.work(t.bad)
			} else {
				t.work(t.start)
			}
			bind(1, t.want)
			bind(0, t.turn[1])
			target(t.mark)
			glEnable(0x0BE2)
			glBlendFunc(1, 1)
			glUseProgram(t.compare)
			shape(t.full, 3)
			glDisable(0x0BE2)
		}
		if byteDifferences(readBytes(t.buf, oldSize), none) > 0 {
			out.Wrong++
		}
		if lost() {
			return
		}
		el := time.Since(s).Seconds()
		out.Pixels += int64(batch) * oldSize * oldSize
		out.Rate = float64(batch) / el
		out.RateMax = max(out.RateMax, out.Rate)
		if el < 0.08 && batch < 64 {
			batch *= 2
		} else if el > 0.3 && batch > 1 {
			batch /= 2
		}
		say("heat", from+(to-from)*min(time.Since(t0).Seconds()/d.Seconds(), 1))
	}
}

func (t *oldTest) memory(from, to float64, wantMB int, full bool) {
	const each = oldBlock * oldBlock * 4 >> 20
	var blocks []uint32
	defer func() {
		for i := range blocks {
			glDeleteTextures(1, &blocks[i])
		}
		glGetError()
	}()
	for glGetError() != 0 {
	}
	for len(blocks)*each+each <= wantMB {
		b := oldTexture(oldBlock, oldBlock, nil)
		if glGetError() != 0 {
			glDeleteTextures(1, &b)
			break
		}
		blocks = append(blocks, b)
	}
	passes := 2
	if full {
		passes = 6
	}
	total, done := float64(passes*2*len(blocks)), 0.0
	key := func(pass, i int) [4]float32 {
		return [4]float32{float32(3 + (i+pass)%50), float32(7 + (i/50+pass*3)%40), float32(i % prime), float32(1 + pass%2*3)}
	}
	step := func(i int) {
		if done++; i%16 == 15 {
			say("memory", from+(to-from)*done/total)
		}
	}
	for pass := range passes {
		glViewport(0, 0, oldBlock, oldBlock)
		glUseProgram(t.fill)
		for i, b := range blocks {
			k := key(pass, i)
			if fault && i == 1 {
				k[2]++
			}
			target(b)
			glUniform4f(t.kAt, k[0], k[1], k[2], k[3])
			shape(t.full, 3)
			step(i)
		}
		glFinish()
		if glGetError() != 0 || lost() {
			return
		}
		wrong := 0
		for i, b := range blocks {
			target(b)
			got, k, bad := readBytes(t.buf, oldBlock), key(pass, i), false
			for y := range oldBlock {
				for x := range oldBlock {
					bad = bad || [4]byte(got[(y*oldBlock+x)*4:][:4]) != oldPattern(x, y, k)
				}
			}
			if bad {
				wrong++
			}
			step(i)
		}
		if count(wrong, len(blocks)); lost() || out.Skewed {
			return
		}
		out.MemoryMB = len(blocks) * each
	}
}

// oldShader turns off what only newer chips know.
func oldShader(src string) string {
	src = strings.Join([]string{"#version 100", "#ifdef GL_FRAGMENT_PRECISION_HIGH", "precision highp float;", "#else", "precision mediump float;", "#endif", ""}, "\n") + src
	if rough {
		src = strings.ReplaceAll(src, "/ 61.0", "* 0.01639344")
	}
	return src
}
