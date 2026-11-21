//go:build windows

package main

import "path/filepath"

// the drive a folder is on : its root ("E:\")
func mountRoot(dir string) string {
	dir, _ = filepath.Abs(dir)
	v := filepath.VolumeName(dir)
	if v == "" {
		return dir
	}
	return v + `\`
}
