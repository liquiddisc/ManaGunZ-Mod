//go:build windows

package main

import (
	"path/filepath"
	"syscall"
	"unsafe"
)

// the drive a folder is on : its root ("E:\")
func mountRoot(dir string) string {
	dir, _ = filepath.Abs(dir)
	v := filepath.VolumeName(dir)
	if v == "" {
		return dir
	}
	return v + `\`
}

var kernel32 = syscall.NewLazyDLL("kernel32.dll")

// the drive's label and total size
func driveInfo(root string) (string, int64) {
	p, _ := syscall.UTF16PtrFromString(root)
	var name [261]uint16
	kernel32.NewProc("GetVolumeInformationW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&name[0])), 261, 0, 0, 0, 0, 0)
	var free, total, totalFree uint64
	kernel32.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&totalFree)))
	label := syscall.UTF16ToString(name[:])
	if label == "" {
		label = filepath.VolumeName(root)
	}
	return label, int64(total)
}

// the drive's file system ("FAT32", "NTFS", "exFAT" ...)
func driveFS(root string) string {
	p, _ := syscall.UTF16PtrFromString(root)
	var fs [64]uint16
	kernel32.NewProc("GetVolumeInformationW").Call(uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&fs[0])), 64)
	return syscall.UTF16ToString(fs[:])
}

// (Linux only : the mounts list)
func unescapeMount(s string) string { return s }
