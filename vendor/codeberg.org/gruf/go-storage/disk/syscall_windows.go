//go:build windows

package disk

import (
	"errors"
	"os"
	"syscall"
)

// open file for read args.
var readArgs = OpenArgs{
	Flags: syscall.O_RDONLY,
	Perms: 0,
}

// Windows file type constants (matching Unix DT_* constants)
const (
	DT_REG = 8 // Regular file
	DT_DIR = 4 // Directory
)

// Stat_t is a Windows-compatible stat structure.
type Stat_t struct {
	Size int64
	Mtim syscall.Timespec
}

// Dirent is a Windows-compatible directory entry wrapper.
type Dirent struct {
	Type uint8
	Name [syscall.MAX_PATH]uint16
}

// IsRegular returns whether entry file type is regular.
func (d *Dirent) IsRegular() bool {
	return d.Type == DT_REG
}

// IsDir returns whether entry file type is directory.
func (d *Dirent) IsDir() bool {
	return d.Type == DT_DIR
}

// IsCurDir returns whether Dirent represents ".".
func (d *Dirent) IsCurDir() bool {
	return d.Name[0] == '.' && d.Name[1] == 0
}

// IsPrevDir returns whether Dirent represents "..".
func (d *Dirent) IsPrevDir() bool {
	return d.Name[0] == '.' &&
		d.Name[1] == '.' &&
		d.Name[2] == 0
}

// NameStr returns the Dirent name as usable Go string.
func (d *Dirent) NameStr() string {
	return string(d.nameptr())
}

// nameptr returns a byte slice of the currently set Dirent{} name.
//
// NOTE: IS DIRECTLY TIED TO DIRENT MEMORY!
func (d *Dirent) nameptr() []byte {
	// Find the null terminator in UTF-16 string
	var i int
	for ; i < len(d.Name); i++ {
		if d.Name[i] == 0 {
			break
		}
	}

	if i == 0 {
		return nil
	}

	// Convert UTF-16 to UTF-8
	name := syscall.UTF16ToString(d.Name[:i])
	return []byte(name)
}

// readdir is a wrapper to read directory entries using FindFirstFile/FindNextFile.
func readdir(path string, each func(*Dirent) error) error {
	if each == nil {
		panic("nil func")
	}

	// Append \* for Windows directory search pattern
	pattern := path
	if len(pattern) > 0 && pattern[len(pattern)-1] != '\\' && pattern[len(pattern)-1] != '/' {
		pattern += "\\*"
	} else {
		pattern += "*"
	}

	// Convert to UTF-16 for Windows API
	patternPtr, err := syscall.UTF16PtrFromString(pattern)
	if err != nil {
		return err
	}

	// Find first file
	var findData syscall.Win32finddata
	handle, err := syscall.FindFirstFile(patternPtr, &findData)
	if err != nil {
		if err == syscall.ERROR_FILE_NOT_FOUND {
			// Empty directory is not an error
			return nil
		}
		return err
	}
	defer syscall.FindClose(handle)

	// Process first entry
	if err := processWindowsEntry(&findData, each); err != nil {
		return err
	}

	// Find remaining files
	for {
		err := syscall.FindNextFile(handle, &findData)
		if err != nil {
			if err == syscall.ERROR_NO_MORE_FILES {
				break
			}
			return err
		}

		if err := processWindowsEntry(&findData, each); err != nil {
			return err
		}
	}

	return nil
}

// processWindowsEntry converts Win32finddata to Dirent and calls the callback.
func processWindowsEntry(findData *syscall.Win32finddata, each func(*Dirent) error) error {
	var ent Dirent

	// Copy name
	copy(ent.Name[:], findData.FileName[:])

	// Skip . and .. entries
	if ent.IsCurDir() || ent.IsPrevDir() {
		return nil
	}

	// Determine file type
	if findData.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0 {
		ent.Type = DT_DIR
	} else {
		ent.Type = DT_REG
	}

	return each(&ent)
}

// open calls os.OpenFile for Windows.
func open(path string, args OpenArgs) (*os.File, error) {
	return os.OpenFile(path, args.Flags, os.FileMode(args.Perms))
}

// open_fd opens a file and returns its file descriptor.
func open_fd(path string, args OpenArgs) (fd int, err error) {
	file, err := os.OpenFile(path, args.Flags, os.FileMode(args.Perms))
	if err != nil {
		return 0, err
	}
	return int(file.Fd()), nil
}

// stat retrieves file information using os.Stat.
func stat(path string, st *Stat_t) error {
	// Use os.Stat for Windows as it handles the conversion properly
	fi, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return syscall.ENOENT
		}
		return err
	}

	// Fill in the stat structure
	st.Size = fi.Size()

	// Convert ModTime to Timespec
	modTime := fi.ModTime()
	st.Mtim.Sec = modTime.Unix()
	st.Mtim.Nsec = int64(modTime.Nanosecond())

	return nil
}

// lstat is an alias to stat on Windows (no symlink distinction).
func lstat(path string, st *Stat_t) error {
	return stat(path, st)
}

// chown is a no-op on Windows (always succeeds).
// Windows uses ACLs instead of Unix-style uid/gid.
func chown(path string, uid, gid int) error {
	// No-op for compatibility
	return nil
}

// chmod emulates Unix chmod on Windows using SetFileAttributes.
// Maps Unix permissions to Windows file attributes (read-only flag).
func chmod(path string, mode uint32) error {
	// Convert path to UTF-16
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	// Get current attributes
	attrs, err := syscall.GetFileAttributes(pathPtr)
	if err != nil {
		if err == syscall.ERROR_FILE_NOT_FOUND {
			return syscall.ENOENT
		}
		return err
	}

	// Map Unix write permission to Windows read-only attribute
	// If owner has write permission (0200), remove read-only flag
	if mode&0200 != 0 {
		attrs &^= syscall.FILE_ATTRIBUTE_READONLY
	} else {
		attrs |= syscall.FILE_ATTRIBUTE_READONLY
	}

	// Set the new attributes
	err = syscall.SetFileAttributes(pathPtr, attrs)
	if err != nil {
		if err == syscall.ERROR_FILE_NOT_FOUND {
			return syscall.ENOENT
		}
		return err
	}

	return nil
}

// rename is a simple wrapper around syscall.Rename().
func rename(oldpath, newpath string) error {
	return syscall.Rename(oldpath, newpath)
}

// unlink is a simple wrapper around syscall.Unlink().
func unlink(path string) error {
	return syscall.Unlink(path)
}

// rmdir is a simple wrapper around syscall.Rmdir().
func rmdir(path string) error {
	return syscall.Rmdir(path)
}

// symlink creates a symbolic link on Windows using os.Symlink.
// Falls back to copying the file/directory if symlink creation fails (MinGW-style).
// Note: Symlink creation requires admin privileges or Developer Mode on Windows 10+.
func symlink(oldpath, newpath string) error {
	// Try to create a real symbolic link first
	err := os.Symlink(oldpath, newpath)
	if err == nil {
		return nil // Success
	}

	// Map common errors that shouldn't trigger fallback
	if errors.Is(err, os.ErrNotExist) {
		return syscall.ENOENT
	}
	if errors.Is(err, os.ErrExist) {
		return syscall.EEXIST
	}

	// If symlink failed (likely due to permissions), fall back to copying
	// This matches MinGW behavior for compatibility
	return symlinkFallbackCopy(oldpath, newpath)
}

// symlinkFallbackCopy copies a file or directory tree as a fallback for symlink.
func symlinkFallbackCopy(oldpath, newpath string) error {
	// Check if source exists and get its info
	srcInfo, err := os.Stat(oldpath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return syscall.ENOENT
		}
		return err
	}

	// Check if destination already exists
	if _, err := os.Stat(newpath); err == nil {
		return syscall.EEXIST
	}

	// If source is a directory, copy the directory tree
	if srcInfo.IsDir() {
		return copyDir(oldpath, newpath)
	}

	// Otherwise, copy the file
	return copyFile(oldpath, newpath)
}

// copyFile copies a single file from src to dst.
func copyFile(src, dst string) error {
	// Read source file
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	// Get source file info for permissions
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	// Write to destination with same permissions
	return os.WriteFile(dst, data, srcInfo.Mode())
}

// copyDir recursively copies a directory tree.
func copyDir(src, dst string) error {
	// Get source directory info
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	// Create destination directory
	err = os.MkdirAll(dst, srcInfo.Mode())
	if err != nil {
		return err
	}

	// Read source directory entries
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	// Copy each entry
	for _, entry := range entries {
		srcPath := src + "\\" + entry.Name()
		dstPath := dst + "\\" + entry.Name()

		if entry.IsDir() {
			// Recursively copy subdirectory
			err = copyDir(srcPath, dstPath)
			if err != nil {
				return err
			}
		} else {
			// Copy file
			err = copyFile(srcPath, dstPath)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// link creates a hard link on Windows using CreateHardLink.
func link(oldpath, newpath string) error {
	// Convert paths to UTF-16
	oldPtr, err := syscall.UTF16PtrFromString(oldpath)
	if err != nil {
		return err
	}
	newPtr, err := syscall.UTF16PtrFromString(newpath)
	if err != nil {
		return err
	}

	// Create hard link using Windows API
	err = syscall.CreateHardLink(newPtr, oldPtr, 0)
	if err != nil {
		// Map common errors
		if err == syscall.ERROR_FILE_NOT_FOUND {
			return syscall.ENOENT
		}
		if err == syscall.ERROR_ALREADY_EXISTS {
			return syscall.EEXIST
		}
	}
	return err
}

// close closes a file descriptor.
func close(fd int) error {
	// On Windows, we need to close via os.File
	file := os.NewFile(uintptr(fd), "")
	if file == nil {
		return nil
	}
	return file.Close()
}
