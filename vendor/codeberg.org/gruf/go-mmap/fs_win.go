//go:build windows

package mmap

import (
	"io/fs"
	"os"
	"syscall"
	"time"
	"unsafe"
)

type fileStat struct {
	name    string
	size    int64
	mode    fs.FileMode
	modTime time.Time
	sys     os.FileInfo
}

func (fs *fileStat) Name() string       { return fs.name }
func (fs *fileStat) Size() int64        { return fs.size }
func (fs *fileStat) IsDir() bool        { return fs.mode.IsDir() }
func (fs *fileStat) Mode() fs.FileMode  { return fs.mode }
func (fs *fileStat) ModTime() time.Time { return fs.modTime }
func (fs *fileStat) Sys() any           { return &fs.sys }

// open is a wrapper around os.OpenFile.
func open(filepath string, mode int, perm uint32) (fd int, err error) {
	var file *os.File
	file, err = os.OpenFile(filepath, mode, os.FileMode(perm))
	if err != nil {
		return 0, err
	}
	// Underlying file handle from os.File.Fd(). Windows expects syscall.Handle.
	// For now as int for compatibility
	return int(file.Fd()), nil
}

// stat gets file information using os.Stat and fills the fileStat struct.
func stat(filepath string) (*fileStat, error) {
	fi, err := os.Stat(filepath)
	if err != nil {
		return nil, err
	}
	return &fileStat{
		name:    fi.Name(),
		size:    fi.Size(),
		mode:    fi.Mode(),
		modTime: fi.ModTime(),
		sys:     fi,
	}, nil
}

// mmap maps the file into memory (read-only) using Windows API.
// Note: Go's syscall doesn't provide mmap on Windows, so use syscall.CreateFileMapping and syscall.MapViewOfFile.
func mmap(fd int, offset int64, length int, prot int, flags int) (b []byte, err error) {
	handle := syscall.Handle(uintptr(fd))
	const (
		PAGE_READONLY = 0x02
		FILE_MAP_READ = 0x0004
	)
	var protect, access uint32
	protect = PAGE_READONLY
	access = FILE_MAP_READ

	mapping, err := syscall.CreateFileMapping(handle, nil, protect, 0, 0, nil)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(mapping)

	ptr, err := syscall.MapViewOfFile(mapping, access, uint32(offset>>32), uint32(offset&0xffffffff), uintptr(length))
	if err != nil {
		return nil, err
	}
	slice := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), length)
	b = slice
	return
}

// munmap unmaps the memory region mapped by mmap.
func munmap(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	ptr := unsafe.Pointer(&b[0])
	return syscall.UnmapViewOfFile(uintptr(ptr))
}

// close_ closes the file handle on Windows.
func close_(fd int) error {
	return syscall.CloseHandle(syscall.Handle(uintptr(fd)))
}
