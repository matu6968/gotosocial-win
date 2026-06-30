//go:build unix

package disk

import (
	"os"
	"syscall"
	"unsafe"
)

// Stat_t is an alias to syscall.Stat_t on Unix.
type Stat_t = syscall.Stat_t

// open file for read args.
var readArgs = OpenArgs{
	Flags: syscall.O_RDONLY,
	Perms: 0,
}

// Dirent is a sycall.Dirent wrapper
// with some useful utility methods.
type Dirent struct{ syscall.Dirent }

// IsRegular returns whether entry file type is regular.
func (d *Dirent) IsRegular() bool {
	return d.Dirent.Type == syscall.DT_REG
}

// IsDir returns whether entry file type is directory.
func (d *Dirent) IsDir() bool {
	return d.Dirent.Type == syscall.DT_DIR
}

// IsCurDir returns whether Dirent represents ".".
func (d *Dirent) IsCurDir() bool {
	return d.Name[0] == '.' &&
		d.Name[1] == 0
}

// IsPrevDir returns whether Dirent represents "..".
func (d *Dirent) IsPrevDir() bool {
	return d.Name[0] == '.' &&
		d.Name[1] == '.' &&
		d.Name[2] == 0
}

// NameStr returns the Dirent name as usable Go string.
func (d *Dirent) NameStr() string {

	// Return string copy of name.
	return string(d.nameptr())
}

// nameptr returns a byte slice of the
// currently set Dirent{} name byte slice.
//
// NOTE: IS DIRECTLY TIED TO DIRENT MEMORY!
func (d *Dirent) nameptr() []byte {
	var i int

	// Get string NUL terminator.
	for ; i < len(d.Name); i++ {
		if d.Name[i] == 0 {
			break
		}
	}

	// Empty str.
	if i == 0 {
		return nil
	}

	// Get name slice.
	name := d.Name[:i]

	// Cast []int8 name to string-able []uint8.
	bname := *(*[]byte)(unsafe.Pointer(&name))
	return bname
}

// readdir is a wrapper to repeatedly call syscall.ReadDirent() on the
// opened file descriptor at path, passing each syscall.Dirent{} to func.
func readdir(path string, each func(*Dirent) error) error {
	if each == nil {
		panic("nil func")
	}

	// Open directory at path for read.
	fd, err := open_fd(path, readArgs)
	if err != nil {
		return err
	}

	// Ensure closed.
	defer close(fd)

	// Alloc default buf size.
	buf := make([]byte, 4096)

	for {
		var nn int

		// Read next block of directory entries into buf.
		if nn, err = readdirent(fd, buf); err != nil {
			return err
		}

		if nn == 0 {
			// Reached end.
			break
		}

	iter:
		for off := 0; off < nn; {
			// Directly cast bytes at offset to Dirent{}.
			ent := (*Dirent)(unsafe.Pointer(&buf[off]))

			// Incr off by length.
			off += int(ent.Reclen)

			// Skip the '.' and '..' dir entries.
			if ent.IsCurDir() || ent.IsPrevDir() {
				continue iter
			}

			// Pass entry to given function.
			if err := each(ent); err != nil {
				return err
			}
		}
	}

	return nil
}

// readdirent is a simple wrapper around syscall.ReadDirent().
func readdirent(fd int, buf []byte) (n int, err error) {
	err = retry_on_eintr(func() error {
		n, err = syscall.ReadDirent(fd, buf)
		return err
	})
	return
}

// open calls openfd() and wraps fd in os.File{}, adding
// the file descriptor to Go runtime's netpoll system.
func open(path string, args OpenArgs) (*os.File, error) {
	fd, err := open_fd(path, args)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), path), nil
}

// openfd is a simple wrapper around syscall.Open().
func open_fd(path string, args OpenArgs) (fd int, err error) {
	err = retry_on_eintr(func() (err error) {
		fd, err = syscall.Open(path, args.Flags, args.Perms)
		return
	})
	return
}

// stat is a simple wrapper around syscall.Stat().
func stat(path string, stat *Stat_t) error {
	return retry_on_eintr(func() error {
		return syscall.Stat(path, stat)
	})
}

// lstat is a simple wrapper around syscall.Lstat().
func lstat(path string, stat *Stat_t) error {
	return retry_on_eintr(func() error {
		return syscall.Lstat(path, stat)
	})
}

// chown is a simple wrapper around syscall.Chown().
func chown(path string, uid, gid int) error {
	return retry_on_eintr(func() error {
		return syscall.Chown(path, uid, gid)
	})
}

// chmod is a simple wrapper around syscall.Chmod().
func chmod(path string, mode uint32) error {
	return retry_on_eintr(func() error {
		return syscall.Chmod(path, mode)
	})
}

// rename is a simple wrapper around syscall.Rename().
func rename(oldpath, newpath string) error {
	return retry_on_eintr(func() error {
		return syscall.Rename(oldpath, newpath)
	})
}

// unlink is a simple wrapper around syscall.Unlink().
func unlink(path string) error {
	return retry_on_eintr(func() error {
		return syscall.Unlink(path)
	})
}

// rmdir is a simple wrapper around syscall.Rmdir().
func rmdir(path string) error {
	return retry_on_eintr(func() error {
		return syscall.Rmdir(path)
	})
}

// symlink is a simple wrapper around syscall.Symlink().
func symlink(oldpath, newpath string) error {
	return retry_on_eintr(func() error {
		return syscall.Symlink(oldpath, newpath)
	})
}

// link is a simple wrapper around syscall.Link()
func link(oldpath, newpath string) error {
	return retry_on_eintr(func() error {
		return syscall.Link(oldpath, newpath)
	})
}

// close is a simple wrapper around syscall.Close().
func close(fd int) error {
	return retry_on_eintr(func() error {
		return syscall.Close(fd)
	})
}

// retry_on_eintr is a low-level filesystem function
// for retrying syscalls on O_EINTR received, i.e.
// the system call was interrupted and not resumed.
func retry_on_eintr(do func() error) error {
	for {
		err := do()
		if err == syscall.EINTR {
			continue
		}
		return err
	}
}
