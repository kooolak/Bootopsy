package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The few EGL and OpenGL ES 3.0 calls the test needs, loaded at run time.
var (
	gbmCreateDevice    func(fd int32) uintptr
	eglGetPlatform     func(platform uint32, native uintptr, attrs *int) uintptr
	eglInitialize      func(dpy uintptr, major, minor *int32) uint32
	eglBindAPI         func(api uint32) uint32
	eglChooseConfig    func(dpy uintptr, attrs *int32, configs *uintptr, size int32, n *int32) uint32
	eglCreateContext   func(dpy, config, share uintptr, attrs *int32) uintptr
	eglMakeCurrent     func(dpy, draw, read, ctx uintptr) uint32
	eglQueryString     func(dpy uintptr, name int32) string
	eglGetProcAddress  func(name string) uintptr
	glGetString        func(name uint32) string
	glGetError         func() uint32
	glCreateShader     func(kind uint32) uint32
	glShaderSource     func(s uint32, n int32, src **byte, lens *int32)
	glCompileShader    func(s uint32)
	glGetShaderiv      func(s, name uint32, v *int32)
	glGetShaderInfoLog func(s uint32, size int32, n *int32, b *byte)
	glCreateProgram    func() uint32
	glAttachShader     func(p, s uint32)
	glLinkProgram      func(p uint32)
	glGetProgramiv     func(p, name uint32, v *int32)
	glUseProgram       func(p uint32)
	glGetUniformLoc    func(p uint32, name string) int32
	glUniform1ui       func(l int32, v uint32)
	glUniform1i        func(l int32, v int32)
	glUniform1f        func(l int32, v float32)
	glGenTextures      func(n int32, t *uint32)
	glDeleteTextures   func(n int32, t *uint32)
	glBindTexture      func(target, t uint32)
	glActiveTexture    func(unit uint32)
	glTexStorage2D     func(target uint32, levels int32, format uint32, w, h int32)
	glTexSubImage2D    func(target uint32, level, x, y, w, h int32, format, kind uint32, data unsafe.Pointer)
	glTexParameteri    func(target, name uint32, v int32)
	glGenerateMipmap   func(target uint32)
	glGenFramebuffers  func(n int32, f *uint32)
	glBindFramebuffer  func(target, f uint32)
	glFramebufferTex   func(target, attachment, textarget, tex uint32, level int32)
	glCheckFramebuffer func(target uint32) uint32
	glViewport         func(x, y, w, h int32)
	glEnable           func(c uint32)
	glDisable          func(c uint32)
	glBlendFunc        func(s, d uint32)
	glClear            func(mask uint32)
	glClearColor       func(r, g, b, a float32)
	glDrawArrays       func(mode uint32, first, n int32)
	glReadPixels       func(x, y, w, h int32, format, kind uint32, data unsafe.Pointer)
	glFinish           func()
	glFlush            func()
	glGenQueries       func(n int32, q *uint32)
	glBeginQuery       func(target, q uint32)
	glEndQuery         func(target uint32)
	glGetQueryuiv      func(q, name uint32, v *uint32)
	glResetStatus      func() uint32

	// Only for old chips.
	glUniform4f               func(l int32, x, y, z, w float32)
	glTexImage2D              func(target uint32, level int32, internal uint32, w, h, border int32, format, kind uint32, data unsafe.Pointer)
	glGenBuffers              func(n int32, b *uint32)
	glBindBuffer              func(target, b uint32)
	glBufferData              func(target uint32, size int, data unsafe.Pointer, use uint32)
	glEnableVertexAttrib      func(i uint32)
	glVertexAttribPointer     func(i uint32, size int32, kind, normal uint32, stride int32, offset uintptr)
	glBindAttribLocation      func(p, i uint32, name string)
	glGenRenderbuffers        func(n int32, r *uint32)
	glBindRenderbuffer        func(target, r uint32)
	glRenderbufferStorage     func(target, format uint32, w, h int32)
	glFramebufferRenderbuffer func(target, attachment, kind, r uint32)
)

// old is set when the chip only knows OpenGL ES 2.
var old bool

const (
	texture2D       = 0x0DE1
	framebuffer     = 0x8D40
	colorAttachment = 0x8CE0
	depthAttachment = 0x8D00
	rgba32ui        = 0x8D70
	r32ui           = 0x8236
	rgba8           = 0x8058
	depth24         = 0x81A6
	rgbaInteger     = 0x8D99
	redInteger      = 0x8D94
	rgba            = 0x1908
	unsignedInt     = 0x1405
	unsignedByte    = 0x1401
	triangles       = 4
	anySamples      = 0x8C2F
	queryResult     = 0x8866
	outOfMemory     = 0x0505
	arrayBuffer     = 0x8892
	renderbuffer    = 0x8D41
)

func load() error {
	open := func(name string) (uintptr, error) { return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL) }
	egl, err := open("libEGL.so.1")
	if err != nil {
		return err
	}
	gl, err := open("libGLESv2.so.2")
	if err != nil {
		return err
	}
	gbm, err := open("libgbm.so.1")
	if err != nil {
		return err
	}
	purego.RegisterLibFunc(&gbmCreateDevice, gbm, "gbm_create_device")
	for name, f := range map[string]any{
		"eglGetPlatformDisplay": &eglGetPlatform, "eglInitialize": &eglInitialize, "eglBindAPI": &eglBindAPI, "eglChooseConfig": &eglChooseConfig,
		"eglCreateContext": &eglCreateContext, "eglMakeCurrent": &eglMakeCurrent, "eglQueryString": &eglQueryString, "eglGetProcAddress": &eglGetProcAddress,
	} {
		purego.RegisterLibFunc(f, egl, name)
	}
	for name, f := range map[string]any{
		"glGetString": &glGetString, "glGetError": &glGetError, "glCreateShader": &glCreateShader, "glShaderSource": &glShaderSource,
		"glCompileShader": &glCompileShader, "glGetShaderiv": &glGetShaderiv, "glGetShaderInfoLog": &glGetShaderInfoLog, "glCreateProgram": &glCreateProgram,
		"glAttachShader": &glAttachShader, "glLinkProgram": &glLinkProgram, "glGetProgramiv": &glGetProgramiv, "glUseProgram": &glUseProgram,
		"glGetUniformLocation": &glGetUniformLoc, "glUniform1ui": &glUniform1ui, "glUniform1i": &glUniform1i, "glUniform1f": &glUniform1f,
		"glGenTextures": &glGenTextures, "glDeleteTextures": &glDeleteTextures, "glBindTexture": &glBindTexture, "glActiveTexture": &glActiveTexture,
		"glTexStorage2D": &glTexStorage2D, "glTexSubImage2D": &glTexSubImage2D, "glTexParameteri": &glTexParameteri, "glGenerateMipmap": &glGenerateMipmap,
		"glGenFramebuffers": &glGenFramebuffers, "glBindFramebuffer": &glBindFramebuffer, "glFramebufferTexture2D": &glFramebufferTex,
		"glCheckFramebufferStatus": &glCheckFramebuffer, "glViewport": &glViewport, "glEnable": &glEnable, "glDisable": &glDisable, "glBlendFunc": &glBlendFunc,
		"glClear": &glClear, "glClearColor": &glClearColor, "glDrawArrays": &glDrawArrays, "glReadPixels": &glReadPixels, "glFinish": &glFinish, "glFlush": &glFlush,
		"glGenQueries": &glGenQueries, "glBeginQuery": &glBeginQuery, "glEndQuery": &glEndQuery, "glGetQueryObjectuiv": &glGetQueryuiv,
		"glUniform4f": &glUniform4f, "glTexImage2D": &glTexImage2D, "glGenBuffers": &glGenBuffers, "glBindBuffer": &glBindBuffer, "glBufferData": &glBufferData,
		"glEnableVertexAttribArray": &glEnableVertexAttrib, "glVertexAttribPointer": &glVertexAttribPointer, "glBindAttribLocation": &glBindAttribLocation,
		"glGenRenderbuffers": &glGenRenderbuffers, "glBindRenderbuffer": &glBindRenderbuffer, "glRenderbufferStorage": &glRenderbufferStorage,
		"glFramebufferRenderbuffer": &glFramebufferRenderbuffer,
	} {
		purego.RegisterLibFunc(f, gl, name)
	}
	return nil
}

// open starts a context on one graphics chip, without a window. An empty node
// uses Mesa's software renderer, which exists only for developing this test.
func open(node string) error {
	if err := load(); err != nil {
		return err
	}
	const surfaceless, gbm = 0x31DD, 0x31D7
	var dpy uintptr
	if node == "" {
		dpy = eglGetPlatform(surfaceless, 0, nil)
	} else {
		f, err := os.OpenFile(node, os.O_RDWR, 0)
		if err != nil {
			return err
		}
		keepOpen = f
		dev := gbmCreateDevice(int32(f.Fd()))
		if dev == 0 {
			return errors.New("the graphics driver did not start")
		}
		dpy = eglGetPlatform(gbm, dev, nil)
	}
	var major, minor, n int32
	if dpy == 0 || eglInitialize(dpy, &major, &minor) == 0 {
		return errors.New("the graphics driver did not start")
	}
	ext := eglQueryString(dpy, 0x3055)
	eglBindAPI(0x30A0) // OpenGL ES
	var config uintptr
	var ctx uintptr
	version := int32(3)
	if old {
		version = 2
	}
	create := func(extra ...int32) uintptr {
		a := append([]int32{0x3098, version}, append(extra, 0x3038)...)
		return eglCreateContext(dpy, config, 0, &a[0])
	}
again:
	kind := int32(0x40) // OpenGL ES 3
	if version == 2 {
		kind = 4
	}
	attrs := []int32{0x3040, kind, 0x3033, 0, 0x3038} // no surface needed
	eglChooseConfig(dpy, &attrs[0], &config, 1, &n)
	if strings.Contains(ext, "EGL_EXT_create_context_robustness") {
		if ctx = create(0x30BF, 1, 0x3138, 0x31BF); ctx != 0 { // tells us when the chip had to be reset
			if a := eglGetProcAddress("glGetGraphicsResetStatusEXT"); a != 0 {
				purego.RegisterFunc(&glResetStatus, a)
			}
		}
	}
	if ctx == 0 {
		ctx = create()
	}
	if ctx == 0 && version == 3 {
		version, old = 2, true
		goto again
	}
	if ctx == 0 || eglMakeCurrent(dpy, 0, 0, ctx) == 0 {
		return errors.New("this graphics chip is too old, or its driver has no 3D")
	}
	if glResetStatus == nil {
		glResetStatus = func() uint32 { return 0 }
	}
	return nil
}

var keepOpen *os.File

func program(vertex, fragment string) (uint32, error) {
	p := glCreateProgram()
	for kind, src := range map[uint32]string{0x8B31: vertex, 0x8B30: fragment} {
		s := glCreateShader(kind)
		b := []byte("#version 300 es\nprecision highp float; precision highp int; precision highp usampler2D; precision highp sampler2D;\n" + src)
		if old {
			b = []byte(oldShader(src))
		}
		n, ptr := int32(len(b)), &b[0]
		glShaderSource(s, 1, &ptr, &n)
		glCompileShader(s)
		var ok int32
		if glGetShaderiv(s, 0x8B81, &ok); ok == 0 {
			msg := make([]byte, 1024)
			glGetShaderInfoLog(s, 1024, &n, &msg[0])
			return 0, fmt.Errorf("shader: %s", msg[:max(n, 0)])
		}
		glAttachShader(p, s)
	}
	if old {
		glBindAttribLocation(p, 0, "at")
		glBindAttribLocation(p, 1, "skin")
	}
	glLinkProgram(p)
	var ok int32
	if glGetProgramiv(p, 0x8B82, &ok); ok == 0 {
		return 0, errors.New("the shader did not link")
	}
	return p, nil
}

func texture(format uint32, w, h, levels int32) uint32 {
	var t uint32
	glGenTextures(1, &t)
	glBindTexture(texture2D, t)
	glTexStorage2D(texture2D, levels, format, w, h)
	glTexParameteri(texture2D, 0x2800, 0x2600) // nearest
	glTexParameteri(texture2D, 0x2801, 0x2600)
	return t
}

func target(color uint32) {
	glFramebufferTex(framebuffer, colorAttachment, texture2D, color, 0)
}
