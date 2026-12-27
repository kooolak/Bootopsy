package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// fixture, when set, replaces /sys, /proc and external commands with recorded
// files so the app can be developed on a machine without the real hardware.
var fixture = os.Getenv("BENCH_FIXTURE")

func p(path string) string {
	if fixture != "" {
		return filepath.Join(fixture, path)
	}
	return path
}

func readStr(path string) string {
	b, err := os.ReadFile(p(path))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.Trim(string(b), "\x00"))
}

func readInt(path string) (int64, bool) {
	v, err := strconv.ParseInt(readStr(path), 10, 64)
	return v, err == nil
}

func glob(pattern string) []string {
	m, _ := filepath.Glob(p(pattern))
	if fixture != "" {
		for i := range m {
			m[i] = strings.TrimPrefix(m[i], filepath.Clean(fixture))
		}
	}
	return m
}

func exists(path string) bool { _, err := os.Stat(p(path)); return err == nil }

func linkBase(path string) string {
	t, err := os.Readlink(p(path))
	if err != nil {
		return ""
	}
	return filepath.Base(t)
}

func realPath(path string) string {
	t, err := filepath.EvalSymlinks(p(path))
	if err != nil {
		return ""
	}
	return t
}

// run executes a command and returns stdout even on a non-zero exit status:
// smartctl, for one, uses the status as a bit field.
func run(timeout time.Duration, name string, args ...string) string {
	if fixture != "" {
		key := strings.NewReplacer("/", "_", " ", "_").Replace(name + " " + strings.Join(args, " "))
		b, _ := os.ReadFile(filepath.Join(fixture, "cmd", key))
		return string(b)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(os.Environ(), "LC_ALL=C")
	c.WaitDelay = time.Second
	out, _ := c.Output()
	return string(out)
}

func round1(f float64) float64 { return float64(int64(f*10+0.5)) / 10 }

func i2s(v int64) string { return strconv.FormatInt(v, 10) }
