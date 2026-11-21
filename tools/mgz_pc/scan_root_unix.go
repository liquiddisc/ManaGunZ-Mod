//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// the mount point a folder is on : up while the device stays the same
func mountRoot(dir string) string {
	dir, _ = filepath.Abs(dir)
	var st syscall.Stat_t
	if syscall.Stat(dir, &st) != nil {
		return dir
	}
	dev := st.Dev
	for {
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		var ps syscall.Stat_t
		if syscall.Stat(parent, &ps) != nil || ps.Dev != dev {
			return dir
		}
		dir = parent
	}
}

// the drive's label (/dev/disk/by-label) and total size
// the drive's file system ("FAT32", "NTFS", "exFAT" ...)
func driveFS(root string) string {
	b, err := os.ReadFile("/proc/self/mounts")
	if err != nil {
		return ""
	}
	t := ""
	for _, l := range strings.Split(string(b), "\n") {
		p := strings.Fields(l)
		if len(p) >= 3 && unescapeMount(p[1]) == root {
			t = p[2]
		}
	}
	switch t {
	case "vfat", "msdos", "fat":
		return "FAT32"
	case "exfat":
		return "exFAT"
	case "ntfs", "ntfs3", "fuseblk":
		return "NTFS"
	}
	return t
}

func driveInfo(root string) (string, int64) {
	var size int64
	var fs syscall.Statfs_t
	if syscall.Statfs(root, &fs) == nil {
		size = int64(fs.Blocks) * int64(fs.Bsize)
	}
	dev := ""
	if b, err := os.ReadFile("/proc/self/mounts"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			p := strings.Fields(l)
			if len(p) >= 2 && unescapeMount(p[1]) == root {
				dev = p[0]
			}
		}
	}
	label := ""
	if dev != "" {
		real, _ := filepath.EvalSymlinks(dev)
		ents, _ := os.ReadDir("/dev/disk/by-label")
		for _, e := range ents {
			t, err := filepath.EvalSymlinks(filepath.Join("/dev/disk/by-label", e.Name()))
			if err == nil && t == real {
				label = unescapeMount(e.Name())
			}
		}
	}
	if label == "" {
		label = filepath.Base(root)
	}
	return label, size
}

// "\040" -> " " (mounts / by-label names)
func unescapeMount(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if s[i+1] == 'x' {
				if v, err := strconv.ParseUint(s[i+2:i+4], 16, 8); err == nil {
					b.WriteByte(byte(v))
					i += 3
					continue
				}
			} else if v, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
