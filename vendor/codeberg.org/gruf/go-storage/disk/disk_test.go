package disk_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"

	"codeberg.org/gruf/go-storage"
	"codeberg.org/gruf/go-storage/disk"
)

func TestDiskStorage(t *testing.T) {
	// Set test path, defer deleting it
	testPath := "diskstorage.test"
	t.Cleanup(func() {
		os.RemoveAll(testPath)
	})

	// Open new diskstorage instance
	st, err := disk.Open(testPath, nil)
	if err != nil {
		t.Fatalf("Failed opening storage: %v", err)
	}

	// Run the storage tests
	// (this closes it)
	testStorage(t, st)

	// Test reopen storage path
	st, err = disk.Open(testPath, nil)
	if err != nil {
		t.Fatalf("Failed opening storage: %v", err)
	}

	_ = st
}

func TestDiskStorageDirTraversal(t *testing.T) {
	for _, path := range []string{
		".",
		"/",
		"diskstorage.test",
		"./diskstorage.test",
		"/tmp/diskstorage.test",
		"/tmp/../tmp/diskstorage.test",
	} {
		testDiskStorageDirTraversal(t, path)
	}
}

func testDiskStorageDirTraversal(t *testing.T, path string) {
	ctx := context.Background()

	// NOTE WE DON'T ADD A CLEANUP
	// HOOK TO REMOVE ALL PATH HERE

	// Open new diskstorage instance
	st, err := disk.Open(path, nil)
	if err != nil {
		t.Fatalf("Failed opening storage: %v", err)
	}

	// Attempt directory traversals
	for _, npath := range []string{
		".",
		"/",
		"../file.txt",
		"./../file.txt",
		"../../../file.txt",
		"./../dir/../file.txt",
	} {
		if _, err := st.Stat(ctx, npath); !errors.Is(err, storage.ErrInvalidKey) {
			t.Fatal("directory traversal did not result in error")
		}
	}
}

func TestDiskStorageClean(t *testing.T) {
	// Set test path, defer deleting it
	testPath := "diskstorage.test"
	t.Cleanup(func() {
		os.RemoveAll(testPath)
	})

	// Create empty dir in storage for disk clean to pickup
	if err := os.MkdirAll(testPath+"/store/empty", 0o755); err != nil {
		t.Fatalf("Failed creating empty storage dir: %v", err)
	}

	// Open new diskstorage instance
	st, err := disk.Open(testPath, nil)
	if err != nil {
		t.Fatalf("Failed opening storage: %v", err)
	}

	// Clean this storage instance with empty dir
	if err := st.Clean(context.TODO()); err != nil {
		t.Fatalf("Failed cleaning storage instance: %v", err)
	}

	// Ensure you can't remove storage root.
	if err := st.Rmdir("."); err == nil {
		t.Fatal("should not be able to rmdir on storage root")
	}
}

func testStorage(t *testing.T, st storage.Storage) {
	expected := map[string][]byte{
		"test1": fmt.Appendf(nil, "hello world!"),
		"test2": fmt.Appendf(nil, "hello world!\nhelloworld!\nhelloworld!\nhewwoooo wooowddd\n"),
		"test3": fmt.Appendf(nil, "i dunno some random data here %d", 64),
		"test4": fmt.Appendf(nil, "aaaaaaaaaaaaaaaa asfj;asdflkjasd;kfnasdklf"),
	}

	// Write bytes first to give something for later reads
	t.Run("Storage.WriteBytes()", func(t *testing.T) {
		testStorageWriteBytes(t, st, "test1", expected["test1"])
		testStorageWriteBytes(t, st, "test2", expected["test2"])
	})
	t.Run("Storage.WriteStream()", func(t *testing.T) {
		testStorageWriteStream(t, st, "test3", expected["test3"])
		testStorageWriteStream(t, st, "test4", expected["test4"])
	})

	// Now attempt to read from previous tests
	t.Run("Storage.ReadBytes()", func(t *testing.T) {
		testStorageReadBytes(t, st, "test1", expected["test1"])
		testStorageReadBytes(t, st, "test2", expected["test2"])
	})
	t.Run("Storage.ReadStream()", func(t *testing.T) {
		testStorageReadStream(t, st, "test3", expected["test3"])
		testStorageReadStream(t, st, "test4", expected["test4"])
	})

	// Check that files from previous tests exist
	t.Run("Storage.Stat()", func(t *testing.T) {
		for key := range expected {
			testStorageStat(t, st, key)
		}
	})

	// Attempt to remove 1 of files from previous test
	t.Run("Storage.Remove()", func(t *testing.T) {
		testStorageRemove(t, st, "test1")
		delete(expected, "test1")
	})

	// Walk keys and check expected
	t.Run("Storage.WalkKeys()", func(t *testing.T) {
		expect := make([]string, 0, len(expected))
		for key := range expected {
			expect = append(expect, key)
		}
		testStorageWalkKeys(t, st, expect)
	})

	// We run clean last so there is something to clean
	t.Run("Storage.Clean()", func(t *testing.T) { testStorageClean(t, st) })
}

func testStorageClean(t *testing.T, st storage.Storage) {
	err := st.Clean(context.TODO())
	if err != nil {
		t.Fatalf("Error cleaning storage: %v", err)
	}
}

func testStorageReadBytes(t *testing.T, st storage.Storage, key string, value []byte) {
	b, err := st.ReadBytes(context.TODO(), key)
	if err != nil {
		t.Fatalf("Error reading from storage: %v", err)
	}
	if string(b) != string(value) {
		t.Fatalf("Error reading expected value '%s' from storage stream '%s'", value, b)
	}
	if _, err := st.ReadBytes(context.TODO(), key+"."); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Unexpected error reading non-existent file from storage: %v", err)
	}
}

func testStorageReadStream(t *testing.T, st storage.Storage, key string, value []byte) {
	r, err := st.ReadStream(context.TODO(), key)
	if err != nil {
		t.Fatalf("Error reading from storage: %v", err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("Error reading from storage stream: %v", err)
	}
	if string(b) != string(value) {
		t.Fatalf("Error reading expected value '%s' from storage stream '%s'", value, b)
	}
	if _, err := st.ReadStream(context.TODO(), key+"."); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Unexpected error reading non-existent file from storage: %v", err)
	}
}

func testStorageWriteBytes(t *testing.T, st storage.Storage, key string, value []byte) {
	n, err := st.WriteBytes(context.TODO(), key, value)
	if err != nil {
		t.Fatalf("Error writing to storage: %v", err)
	} else if n != len(value) {
		t.Fatalf("Error writing to storage: did not write expected no. bytes")
	}
}

func testStorageWriteStream(t *testing.T, st storage.Storage, key string, value []byte) {
	n, err := st.WriteStream(context.TODO(), key, bytes.NewReader(value))
	if err != nil {
		t.Fatalf("Error writing to storage: %v", err)
	} else if int(n) != len(value) {
		t.Fatalf("Error writing to storage: did not write expected no. bytes")
	}
}

func testStorageStat(t *testing.T, st storage.Storage, key string) {
	stat, err := st.Stat(context.TODO(), key)
	if err != nil {
		t.Fatalf("Error stat'ing storage: %v", err)
	}
	if stat == nil {
		t.Fatalf("Error stat'ing expected file in storage")
	}
}

func testStorageRemove(t *testing.T, st storage.Storage, key string) {
	if err := st.Remove(context.TODO(), key); err != nil {
		t.Fatalf("Error removing from storage: %v", err)
	}
	if err := st.Remove(context.TODO(), key+"."); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("Unexpected error removing non-existent file from storage: %#v", err)
	}
}

func testStorageWalkKeys(t *testing.T, st storage.Storage, expect []string) {
	remain := make([]string, len(expect))
	copy(remain, expect)

	err := st.WalkKeys(context.TODO(), storage.WalkKeysOpts{
		Step: func(entry storage.Entry) error {
			key := entry.Key

			var i int
			for i = 0; i < len(remain); i++ {
				if key == remain[i] {
					break
				}
			}

			if i == len(remain) {
				return fmt.Errorf("Error finding unexpected key in storage '%s'", key)
			} else {
				remain = append(remain[:i], remain[i+1:]...)
			}

			return nil
		},
	})
	if err != nil {
		t.Fatalf("Error walking keys in storage: %v", err)
	}

	if len(remain) > 0 {
		t.Fatalf("Error finding expected keys in storage, '%v' not found", remain)
	}
}
