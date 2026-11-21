//go:build !windows

package main

import (
	"os"
	"path/filepath"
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

var _ = os.Getenv
