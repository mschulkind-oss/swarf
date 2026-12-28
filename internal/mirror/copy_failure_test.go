package mirror

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

var errCopyInjected = errors.New("injected copy failure")

type failingCopySource struct {
	io.Reader
	failRead, failClose bool
}

func (s *failingCopySource) Read(p []byte) (int, error) {
	if len(p) > 32*1024 {
		return 0, errors.New("copy buffer exceeds 32 KiB")
	}
	n, err := s.Reader.Read(p)
	if s.failRead && n > 0 {
		return n, errCopyInjected
	}
	return n, err
}
func (s *failingCopySource) Close() error {
	if s.failClose {
		return errCopyInjected
	}
	return nil
}

type failingCopyTemp struct {
	copyTemp
	failWrite, failClose bool
}

func (f *failingCopyTemp) Write(p []byte) (int, error) {
	if f.failWrite {
		n, err := f.copyTemp.Write(p[:len(p)/2])
		if err != nil {
			return n, err
		}
		return n, errCopyInjected
	}
	return f.copyTemp.Write(p)
}
func (f *failingCopyTemp) Close() error {
	err := f.copyTemp.Close()
	if f.failClose {
		return errCopyInjected
	}
	return err
}

func TestCopyFileFailurePreservesDestination(t *testing.T) {
	for _, failure := range []string{"read", "source-close", "write", "temp-close", "rename"} {
		t.Run(failure, func(t *testing.T) {
			dir := t.TempDir()
			src, dst := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
			data := bytes.Repeat([]byte{0, 255, 128}, 32768)
			if err := os.WriteFile(src, data, 0750); err != nil {
				t.Fatal(err)
			}
			if failure == "rename" {
				if err := os.Mkdir(dst, 0755); err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(dst, "keep"), "old")
			} else {
				writeFile(t, dst, "old")
			}
			originalOpen, originalTemp := openCopySource, createCopyTemp
			t.Cleanup(func() { openCopySource = originalOpen; createCopyTemp = originalTemp })
			openCopySource = func(string) (io.ReadCloser, error) {
				return &failingCopySource{Reader: bytes.NewReader(data), failRead: failure == "read", failClose: failure == "source-close"}, nil
			}
			createCopyTemp = func(dir string, mode fs.FileMode) (copyTemp, error) {
				f, err := originalTemp(dir, mode)
				if err != nil {
					return nil, err
				}
				return &failingCopyTemp{copyTemp: f, failWrite: failure == "write", failClose: failure == "temp-close"}, nil
			}
			info, err := os.Stat(src)
			if err != nil {
				t.Fatal(err)
			}
			err = copyFile(src, dst, info)
			if err == nil {
				t.Fatal("copy succeeded despite injected failure")
			}
			if failure != "rename" && !errors.Is(err, errCopyInjected) {
				t.Fatalf("lost copy error: %v", err)
			}
			if failure == "rename" {
				assertFile(t, filepath.Join(dst, "keep"), "old")
			} else {
				assertFile(t, dst, "old")
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 2 {
				t.Fatalf("temporary file leaked: %v", entries)
			}
		})
	}
}

func TestCopyFilePreservesDestinationSymlink(t *testing.T) {
	for _, dangling := range []bool{false, true} {
		t.Run(map[bool]string{false: "existing", true: "dangling"}[dangling], func(t *testing.T) {
			dir := t.TempDir()
			src, dst, real := filepath.Join(dir, "src"), filepath.Join(dir, "dst"), filepath.Join(dir, "real")
			writeFile(t, src, "new binary\x00\xff")
			if !dangling {
				writeFile(t, real, "old")
			}
			if err := os.Symlink("real", dst); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(src)
			if err != nil {
				t.Fatal(err)
			}
			if err := copyFile(src, dst, info); err != nil {
				t.Fatal(err)
			}
			link, err := os.Readlink(dst)
			if err != nil || link != "real" {
				t.Fatalf("destination symlink changed: %q %v", link, err)
			}
			assertFile(t, real, "new binary\x00\xff")
		})
	}
}

func TestTrackedMirrorLargeBinaryRoundTrip(t *testing.T) {
	project, store := t.TempDir(), t.TempDir()
	manifest := filepath.Join(t.TempDir(), "manifest")
	original := bytes.Repeat([]byte{0, 255, 128, 1, 2}, 1024*1024)
	path := filepath.Join(project, "large.bin")
	if err := os.WriteFile(path, original, 0750); err != nil {
		t.Fatal(err)
	}
	originalOpen := openCopySource
	t.Cleanup(func() { openCopySource = originalOpen })
	// Hide File's optimized copy methods and enforce a bounded read buffer.
	openCopySource = func(path string) (io.ReadCloser, error) {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		return &boundedCopySource{f}, nil
	}
	if _, err := TrackedDir(project, store, manifest, nil, Guard{}); err != nil {
		t.Fatal(err)
	}
	assertBinary := func(path string, want []byte) {
		t.Helper()
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("binary mismatch at %s: %v", path, err)
		}
	}
	assertBinary(filepath.Join(store, "large.bin"), original)
	info, err := os.Stat(filepath.Join(store, "large.bin"))
	if err != nil {
		t.Fatal(err)
	}
	sourceInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != sourceInfo.Mode().Perm() {
		t.Fatalf("new copy mode: %v, source: %v", info.Mode(), sourceInfo.Mode())
	}
	updated := append(original, 0, 254, 127)
	if err := os.WriteFile(filepath.Join(store, "large.bin"), updated, 0750); err != nil {
		t.Fatal(err)
	}
	if err := TrackedReverse(store, project, manifest, nil, nil); err != nil {
		t.Fatal(err)
	}
	assertBinary(path, updated)
	if _, ok := readManifest(manifest)["large.bin"]; !ok {
		t.Fatal("binary missing from manifest")
	}
}

type boundedCopySource struct{ f *os.File }

func (s *boundedCopySource) Read(p []byte) (int, error) {
	if len(p) > 32*1024 {
		return 0, errors.New("copy buffer exceeds 32 KiB")
	}
	return s.f.Read(p)
}
func (s *boundedCopySource) Close() error { return s.f.Close() }
