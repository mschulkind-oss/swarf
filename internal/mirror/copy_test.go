package mirror

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCopyOnlyStreamsLargeBinary(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	data := bytes.Repeat([]byte{0, 255, 128, '\n', 1}, 1024*1024)
	path := filepath.Join(src, "large.bin")
	if err := os.WriteFile(path, data, 0750); err != nil {
		t.Fatal(err)
	}
	original := readFile
	t.Cleanup(func() { readFile = original })
	readFile = func(p string) ([]byte, error) {
		if p == path {
			return nil, fmt.Errorf("whole-file read forbidden")
		}
		return original(p)
	}
	if err := CopyOnly(src, dst, nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dst, "large.bin"))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("binary copy mismatch: %v", err)
	}
}

func TestCopyFileAtomicallyReplacesDestination(t *testing.T) {
	dir := t.TempDir()
	src, dst, old := filepath.Join(dir, "source"), filepath.Join(dir, "destination"), filepath.Join(dir, "old")
	if err := os.WriteFile(src, []byte("new contents"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(dst, old); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, dst, info); err != nil {
		t.Fatal(err)
	}
	assertFile(t, dst, "new contents")
	assertFile(t, old, "old")
	info, err = os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("existing mode changed: %v", info.Mode())
	}
}
