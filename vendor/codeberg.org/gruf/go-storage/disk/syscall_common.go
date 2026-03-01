package disk

import (
	"errors"
	"fmt"

	"codeberg.org/gruf/go-byteutil"
	"codeberg.org/gruf/go-fastpath/v2"
	"codeberg.org/gruf/go-storage/internal"
)

// DirEntry represents a directory entry with path and type.
type DirEntry struct {
	Path string
	Type uint8
}

// walk_dir traverses the dir tree of the supplied path, performing the supplied walkFn on each entry.
func walk_dir(pb *fastpath.Builder, path string, walk func(absdir, reldir string, ent *Dirent) error) error {
	type dirframe struct {
		abs string
		rel string
	}

	if walk == nil {
		panic("nil func")
	}

	// ...
	stack := make([]dirframe, 0, 64)
	stack = append(stack, dirframe{
		abs: path,
		rel: "",
	})

	for len(stack) > 0 {
		// Pop next frame from stack.
		frame := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// Iterate the entries in this frame's directory path.
		if err := readdir(frame.abs, func(ent *Dirent) error {

			if ent.IsDir() {
				// Get a temp. copy of entry name.
				name := byteutil.B2S(ent.nameptr())

				// Append subdirectory entries
				// as frames to walking stack.
				stack = append(stack, dirframe{
					abs: pb.Join(frame.abs, name),
					rel: pb.Join(frame.rel, name),
				})
			}

			// Pass each entry to walk funtion.
			return walk(frame.abs, frame.rel, ent)
		}); err != nil {
			return err
		}
	}

	return nil
}

// clean_dirs traverses the dir tree of supplied
// path, removing any folders with zero children.
func clean_dirs(path string) error {
	pb := internal.GetPathBuilder()
	_, err := clean_dir(pb, path)
	internal.PutPathBuilder(pb)
	return err
}

// clean_dir performs the actual dir cleaning logic for the above top-level version.
func clean_dir(pb *fastpath.Builder, path string) (empty bool, err error) {
	var dirs []string
	empty = true

	// Iterate through entries, collecting subdirs.
	if err = readdir(path, func(ent *Dirent) error {

		// Any entry indicates
		// current is not empty.
		empty = false

		if ent.IsDir() {
			// Get a temp. copy of entry name.
			name := byteutil.B2S(ent.nameptr())

			// Append path of subdir.
			dir := pb.Join(path, name)
			dirs = append(dirs, dir)
		}

		return nil
	}); err != nil {
		return
	}

	if empty {
		return
	}

	// Reset empty.
	empty = true

	var errs []error
	for _, dir := range dirs {
		// Recursively clean subdirectories.
		eachEmpty, err := clean_dir(pb, dir)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		if eachEmpty {
			// Dir is empty,
			// now remove it!
			err = rmdir(dir)
			if err != nil {
				err = fmt.Errorf("error deleting subdir %s: %w", dir, err)
				errs = append(errs, err)
				continue
			}
		} else {
			// Unset empty.
			empty = false
		}
	}

	// Return combined errors.
	err = errors.Join(errs...)
	return
}
