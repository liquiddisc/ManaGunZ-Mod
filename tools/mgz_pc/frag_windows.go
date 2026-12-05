//go:build windows

package main

import (
	"encoding/binary"
	"os"
	"syscall"
	"unsafe"
)

// a file's pieces on the drive : FSCTL_GET_RETRIEVAL_POINTERS (NTFS, exFAT, FAT32 ; no administrator needed)
func filePieces(p string) (int, error) {
	name, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return 0, err
	}
	const FILE_READ_ATTRIBUTES = 0x80
	h, err := syscall.CreateFile(name, FILE_READ_ATTRIBUTES, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, err
	}
	defer syscall.CloseHandle(h)
	const FSCTL_GET_RETRIEVAL_POINTERS = 0x00090073
	const ERROR_MORE_DATA = syscall.Errno(234)
	const ERROR_HANDLE_EOF = syscall.Errno(38)
	in := make([]byte, 8)
	out := make([]byte, 64<<10)
	count := 0
	for {
		var ret uint32
		err := syscall.DeviceIoControl(h, FSCTL_GET_RETRIEVAL_POINTERS, &in[0], 8, &out[0], uint32(len(out)), &ret, nil)
		if err == ERROR_HANDLE_EOF {
			return count, nil // (an empty file, or the data inside the file record : one piece at most)
		}
		if err != nil && err != ERROR_MORE_DATA {
			return 0, err
		}
		n := int(binary.LittleEndian.Uint32(out[0:4]))
		count += n
		if err == nil || n == 0 {
			return count, nil
		}
		// the next call starts at the last extent's NextVcn
		last := 16 + (n-1)*16
		copy(in, out[last:last+8])
	}
}

// the copy's whole size set first : NTFS gives it its clusters at once
func preallocate(f *os.File, size int64) {
	f.Truncate(size)
}

var procGetDiskFreeSpaceExW = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")

func diskFree(dir string) (uint64, error) {
	p, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	var free uint64
	r, _, e := procGetDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), 0, 0)
	if r == 0 {
		return 0, e
	}
	return free, nil
}
