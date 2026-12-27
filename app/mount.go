package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// mountedAt returns where a partition is already mounted, and whether read-only.
func mountedAt(dev string) (dir string, ro bool) {
	for _, l := range strings.Split(readStr("/proc/mounts"), "\n") {
		if f := strings.Fields(l); len(f) > 3 && f[0] == "/dev/"+dev {
			return f[1], strings.HasPrefix(f[3]+",", "ro,")
		}
	}
	return "", false
}

// openStick makes a partition of a USB stick writable and returns its folder.
// The stick may be the one the app runs from, prepared in one of three ways:
//   - written as an image: the report partition is free and mounts normally;
//   - files copied by Rufus: the partition is in use read-only, so it is
//     switched to writable for the moment of saving;
//   - started by Ventoy: a device-mapper volume holds the whole stick, so the
//     partition is reached through a second device-mapper volume.
func openStick(dev, fs string) (dir string, done func() error, err error) {
	const noSymlinks = 0x100 // MS_NOSYMFOLLOW: a link on the stick must not lead a write elsewhere
	const flags = syscall.MS_NOEXEC | syscall.MS_NODEV | syscall.MS_NOSUID | noSymlinks
	if at, ro := mountedAt(dev); at != "" {
		if !ro {
			return at, func() error { syscall.Sync(); return nil }, nil
		}
		if err := syscall.Mount("", at, "", syscall.MS_REMOUNT, ""); err != nil {
			return "", nil, err
		}
		return at, func() error {
			syscall.Sync()
			return syscall.Mount("", at, "", syscall.MS_REMOUNT|syscall.MS_RDONLY, "")
		}, nil
	}
	dir = "/run/bench-usb"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, err
	}
	if fs == "ntfs" {
		fs = "ntfs3"
	}
	err = syscall.Mount("/dev/"+dev, dir, fs, flags, "")
	if err == nil {
		return dir, func() error { return syscall.Unmount(dir, 0) }, nil
	}
	if !errors.Is(err, syscall.EBUSY) {
		return "", nil, err
	}

	// Device mapper may share a disk with itself, but only at the level
	// (whole disk or partition) that the existing volume uses.
	size, _ := readInt("/sys/class/block/" + dev + "/size")
	base, offset := dev, int64(0)
	if parent := parentDisk(dev); parent != dev && len(glob("/sys/class/block/"+parent+"/holders/*")) > 0 {
		base = parent
		offset, _ = readInt("/sys/class/block/" + dev + "/start")
	}
	const name = "bench-reports"
	run(10*time.Second, "dmsetup", "remove", name) // left over from a failed save
	run(10*time.Second, "dmsetup", "create", name, "--table", fmt.Sprintf("0 %d linear /dev/%s %d", size, base, offset))
	remove := func() { run(10*time.Second, "dmsetup", "remove", "--retry", name) }
	if e := syscall.Mount("/dev/mapper/"+name, dir, fs, flags, ""); e != nil {
		remove()
		return "", nil, err
	}
	return dir, func() error {
		err := syscall.Unmount(dir, 0)
		remove()
		return err
	}, nil
}

// diskUnder names the disk that holds a mounted folder. It asks the folder for
// its device number, because Ventoy's volume has no name under /dev.
func diskUnder(dir string) string {
	var st syscall.Stat_t
	if syscall.Stat(dir, &st) != nil {
		return ""
	}
	major, minor := st.Dev>>8&0xfff, st.Dev&0xff|st.Dev>>12&0xfff00
	name := filepath.Base(realPath(fmt.Sprintf("/sys/dev/block/%d:%d", major, minor)))
	for strings.HasPrefix(name, "dm-") {
		s := glob("/sys/block/" + name + "/slaves/*")
		if len(s) == 0 {
			break
		}
		name = filepath.Base(s[0])
	}
	return parentDisk(name)
}
