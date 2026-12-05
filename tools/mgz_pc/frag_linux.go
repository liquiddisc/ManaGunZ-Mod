//go:build linux

package main

import (
	"os"
	"syscall"
	"unsafe"
)

// a file's pieces on the drive : FIEMAP (ext4, NTFS (ntfs3), FAT32 ...) ; an error when the file system can't tell
func filePieces(p string) (int, error) {
	f, err := os.Open(p)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	var fm struct {
		start, length                  uint64
		flags, mapped, count, reserved uint32
	}
	fm.length = ^uint64(0)
	fm.flags = 1 // FIEMAP_FLAG_SYNC
	const FS_IOC_FIEMAP = 0xC020660B
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), FS_IOC_FIEMAP, uintptr(unsafe.Pointer(&fm))); e != 0 {
		return 0, e
	}
	return int(fm.mapped), nil
}

// the copy's whole size reserved first (else just written : the drive picks the runs as it goes)
func preallocate(f *os.File, size int64) {
	if syscall.Fallocate(int(f.Fd()), 0, 0, size) != nil {
		f.Truncate(size)
	}
}

func diskFree(dir string) (uint64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(dir, &s); err != nil {
		return 0, err
	}
	return s.Bavail * uint64(s.Bsize), nil
}
