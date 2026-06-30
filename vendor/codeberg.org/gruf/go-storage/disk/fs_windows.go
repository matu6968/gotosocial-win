//go:build windows

package disk

import (
	"syscall"

	"codeberg.org/gruf/go-storage"
	"codeberg.org/gruf/go-storage/internal"
)

// Chown is emulated on Windows (no-op, always succeeds).
// Windows uses a different permission model (ACLs), so this is a no-op for compatibility.
func (fs FS) Chown(path string, uid, gid int) error {
	// Generate path from relative to validate it exists.
	path, err := fs.Filepath(path)
	if err != nil {
		return err
	}

	// Check if file exists by attempting to stat it.
	var st Stat_t
	err = stat(path, &st)
	switch err {
	case syscall.ENOENT:
		// Translate not-found errors and wrap with the path.
		err = internal.ErrWithKey(storage.ErrNotFound, path)
	}

	// Return nil on success (no-op), or the error if stat failed.
	return err
}

// Chmod is emulated on Windows using SetFileAttributes.
// Windows has a simpler permission model, so we map Unix permissions to Windows attributes.
func (fs FS) Chmod(path string, mode uint32) error {
	// Generate path from relative.
	path, err := fs.Filepath(path)
	if err != nil {
		return err
	}

	// Perform chmod on file.
	err = chmod(path, mode)
	switch err {
	case syscall.ENOENT:
		// Translate not-found errors and wrap with the path.
		err = internal.ErrWithKey(storage.ErrNotFound, path)
	}

	return err
}

// Symlink is emulated on Windows using os.Symlink.
// Note: Creating symlinks on Windows requires admin privileges or Developer Mode.
func (fs FS) Symlink(oldpath, newpath string) error {
	// Acquire path builder buffer.
	pb := internal.GetPathBuilder()

	// Generate file path for old path.
	old, err1 := fs.filepath(pb, oldpath)

	// Generate file path for new path.
	new, err2 := fs.filepath(pb, newpath)

	// Done with path buffer.
	internal.PutPathBuilder(pb)

	if err1 != nil {
		return err1
	} else if err2 != nil {
		return err2
	}

	// Create disk symlink.
	err := symlink(old, new)
	switch err {
	case syscall.ENOENT:
		// Translate not-found errors and wrap with the path.
		err = internal.ErrWithKey(storage.ErrNotFound, oldpath)
	}

	return err
}

// Link is emulated on Windows using CreateHardLink.
// Windows does support hard links.
func (fs FS) Link(oldpath, newpath string) error {
	// Acquire path builder buffer.
	pb := internal.GetPathBuilder()

	// Generate file path for old path.
	old, err1 := fs.filepath(pb, oldpath)

	// Generate file path for new path.
	new, err2 := fs.filepath(pb, newpath)

	// Done with path buffer.
	internal.PutPathBuilder(pb)

	if err1 != nil {
		return err1
	} else if err2 != nil {
		return err2
	}

	// Create disk hardlink.
	err := link(old, new)
	switch err {
	case syscall.ENOENT:
		// Translate not-found errors and wrap with the path.
		err = internal.ErrWithKey(storage.ErrNotFound, oldpath)
	}

	return err
}
