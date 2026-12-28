package testutil_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mschulkind-oss/swarf/internal/gitexec"
	"github.com/mschulkind-oss/swarf/internal/paths"
	"github.com/mschulkind-oss/swarf/internal/testutil"
)

func TestDiscoveryIsolation(t *testing.T) {
	ancestor := t.TempDir()
	if out, err := exec.Command("git", "init", ancestor).CombinedOutput(); err != nil {
		t.Fatalf("git init: %s: %v", out, err)
	}
	oldName := paths.SwarfDirName
	if err := os.Mkdir(filepath.Join(ancestor, oldName), 0o755); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(ancestor, "nonproject")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CEILING_DIRECTORIES", "")
	if !gitexec.IsRepo(child) || paths.FindHostRoot(child) != ancestor {
		t.Fatal("fixture must discover its ancestor Git and swarf directories")
	}
	t.Run("isolated", func(t *testing.T) {
		testutil.IsolateGitDiscovery(t, child)
		testutil.IsolateSwarfDiscovery(t)
		if gitexec.IsRepo(child) {
			t.Fatal("negative fixture discovered ancestor repository")
		}
		if got := paths.FindHostRoot(child); got != "" {
			t.Fatalf("negative fixture discovered ancestor project: %s", got)
		}
	})
	if paths.SwarfDirName != oldName || paths.FindHostRoot(child) != ancestor || !gitexec.IsRepo(child) {
		t.Fatal("cleanup did not restore ancestor discovery")
	}
}
