package mirror

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func TestCopyFileDestinationSymlinkComponents(t *testing.T) {
	for _, dangling := range []bool{false, true} {
		for _, direct := range []bool{false, true} {
			t.Run(fmt.Sprintf("dangling=%t/direct=%t", dangling, direct), func(t *testing.T) {
				dir := t.TempDir()
				if resolved, err := filepath.EvalSymlinks(dir); err == nil {
					dir = resolved
				}
				project, external := filepath.Join(dir, "project"), filepath.Join(dir, "external")
				if err := os.MkdirAll(project, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(external, "deep"), 0755); err != nil {
					t.Fatal(err)
				}
				src, dst := filepath.Join(dir, "src"), filepath.Join(project, "dst")
				writeFile(t, src, "new contents")
				writeFile(t, filepath.Join(project, "victim"), "unrelated")
				real := filepath.Join(external, "victim")
				if !dangling {
					writeFile(t, real, "old")
				}
				if err := os.Symlink(filepath.Join(external, "deep"), filepath.Join(project, "alias")); err != nil {
					t.Fatal(err)
				}
				link := "alias/../victim"
				if direct {
					dst = project + "/" + link
				} else if err := os.Symlink(link, dst); err != nil {
					t.Fatal(err)
				}
				originalTemp := createCopyTemp
				t.Cleanup(func() { createCopyTemp = originalTemp })
				createCopyTemp = func(parent string, mode os.FileMode) (copyTemp, error) {
					if parent != external {
						t.Errorf("temporary parent = %q, want %q", parent, external)
					}
					return originalTemp(parent, mode)
				}
				if err := copyFileAtomic(src, dst, 0644); err != nil {
					t.Fatal(err)
				}
				assertFile(t, real, "new contents")
				assertFile(t, filepath.Join(project, "victim"), "unrelated")
				if !direct {
					if got, err := os.Readlink(dst); err != nil || got != link {
						t.Fatalf("destination symlink changed: %q %v", got, err)
					}
				}
			})
		}
	}
}

func TestCopyFileDestinationSymlinkChains(t *testing.T) {
	for _, tc := range []struct {
		name     string
		links    map[string]string
		dangling bool
		wantErr  bool
	}{
		{name: "repeated-parent", links: map[string]string{"dst": "alias/alias/victim", "alias": "."}},
		{name: "dangling-chain", links: map[string]string{"dst": "next", "next": "alias/alias/victim", "alias": "."}, dangling: true},
		{name: "absolute-link", links: map[string]string{"dst": "$ROOT/alias/alias/victim", "alias": "."}},
		{name: "final-cycle", links: map[string]string{"dst": "next", "next": "dst"}, wantErr: true},
		{name: "parent-cycle", links: map[string]string{"dst": "alias/victim", "alias": "alias"}, wantErr: true},
		{name: "missing-parent", links: map[string]string{"dst": "missing/victim"}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src, dst, real := filepath.Join(dir, "src"), filepath.Join(dir, "dst"), filepath.Join(dir, "victim")
			writeFile(t, src, "new contents")
			if !tc.dangling {
				writeFile(t, real, "old")
			}
			for name, link := range tc.links {
				link = strings.ReplaceAll(link, "$ROOT", dir)
				if err := os.Symlink(link, filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
			err := copyFileAtomic(src, dst, 0644)
			if tc.wantErr {
				if err == nil {
					t.Fatal("copy succeeded despite unresolvable destination")
				}
				assertFile(t, real, "old")
			} else {
				if err != nil {
					t.Fatal(err)
				}
				assertFile(t, real, "new contents")
			}
			for name, link := range tc.links {
				got, err := os.Readlink(filepath.Join(dir, name))
				if err != nil || got != strings.ReplaceAll(link, "$ROOT", dir) {
					t.Fatalf("symlink %s changed: %q %v", name, got, err)
				}
			}
			matches, err := filepath.Glob(filepath.Join(dir, ".swarf-copy-*"))
			if err != nil || len(matches) != 0 {
				t.Fatalf("temporary files leaked: %v %v", matches, err)
			}
		})
	}
}
