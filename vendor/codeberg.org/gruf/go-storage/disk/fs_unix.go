//go:build unix

package disk

import (
	"syscall"

	"codeberg.org/gruf/go-storage"
	"codeberg.org/gruf/go-storage/internal"
)

// Chown performs syscall.Chown() on the file in FS at relative path.
func (fs FS) Chown(path string, uid, gid int) error {

	// Generate path from relative.
	path, err := fs.Filepath(path)
	if err != nil {
		return err
	}

	// Perform chmown on file.
	err = chown(path, uid, gid)
	switch err {

	case syscall.ENOENT:
		// Translate not-found errors and wrap with the path.
		err = internal.ErrWithKey(storage.ErrNotFound, path)
	}

	return err
}

// Chmod performs syscall.Chmod() on the file in FS at relative path.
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

// Symlink performs syscall.Symlink() on the source and destination paths in FS.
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

// Link performs syscall.Link() on the source and destination paths in FS.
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
