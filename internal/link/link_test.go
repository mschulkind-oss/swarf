package link_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/mschulkind-oss/swarf/internal/console"
	"github.com/mschulkind-oss/swarf/internal/link"
	"github.com/mschulkind-oss/swarf/internal/paths"
	"github.com/mschulkind-oss/swarf/internal/testutil"
)

func TestLinkCreatesSymlinks(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)

	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Created) != 1 {
		t.Fatalf("expected 1 created, got %d", len(result.Created))
	}

	target := filepath.Join(repo, "AGENTS.md")
	fi, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected symlink")
	}

	linkTarget, _ := os.Readlink(target)
	if filepath.IsAbs(linkTarget) {
		t.Fatalf("expected relative symlink, got absolute: %s", linkTarget)
	}
}

func TestLinkIdempotent(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)

	link.Run(repo, false)
	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Created) != 0 {
		t.Fatalf("expected 0 created on second run, got %d", len(result.Created))
	}
	if len(result.Skipped) != 1 {
		t.Fatalf("expected 1 skipped, got %d", len(result.Skipped))
	}
}

func TestLinkNestedDirs(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	nested := filepath.Join(paths.LinksDir(repo), "docs", "notes.md")
	os.MkdirAll(filepath.Dir(nested), 0o755)
	os.WriteFile(nested, []byte("# Notes\n"), 0o644)

	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Created) != 1 {
		t.Fatalf("expected 1 created, got %d", len(result.Created))
	}

	target := filepath.Join(repo, "docs", "notes.md")
	fi, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected symlink")
	}

	linkTarget, _ := os.Readlink(target)
	if filepath.IsAbs(linkTarget) {
		t.Fatalf("expected relative symlink, got absolute: %s", linkTarget)
	}
}

func TestLinkHealsIdenticalRegularFile(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	content := []byte("# Agents\n")
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, content, 0o644)

	// Create symlink first, then replace with identical regular file.
	link.Run(repo, true)
	target := filepath.Join(repo, "AGENTS.md")
	os.Remove(target)
	os.WriteFile(target, content, 0o644)

	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Healed) != 1 {
		t.Fatalf("expected 1 healed, got %d", len(result.Healed))
	}

	// Target should be a symlink again.
	fi, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected symlink after heal")
	}

	// .links/ content should be unchanged.
	data, _ := os.ReadFile(source)
	if string(data) != string(content) {
		t.Fatalf("expected .links/ content to be unchanged, got %q", string(data))
	}
}

func TestLinkHealsDivergentRegularFile(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	oldContent := []byte("# Agents v1\n")
	newContent := []byte("# Agents v2 — with extra rules\n")
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, oldContent, 0o644)

	// Create symlink first, then replace with divergent regular file
	// (simulates an atomic-save editor clobbering the symlink).
	link.Run(repo, true)
	target := filepath.Join(repo, "AGENTS.md")
	os.Remove(target)
	os.WriteFile(target, newContent, 0o644)

	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Healed) != 1 {
		t.Fatalf("expected 1 healed, got %d", len(result.Healed))
	}

	// Target should be a symlink again.
	fi, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected symlink after heal")
	}

	// .links/ content should now match the newer host content.
	data, _ := os.ReadFile(source)
	if string(data) != string(newContent) {
		t.Fatalf("expected .links/ to have new content, got %q", string(data))
	}

	// Reading through the symlink should return new content.
	data, _ = os.ReadFile(target)
	if string(data) != string(newContent) {
		t.Fatalf("expected target to read new content through symlink, got %q", string(data))
	}
}

func TestLinkHealsMissingHostPath(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)

	// Don't create the host file — just run link. It should create the symlink.
	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Created) != 1 {
		t.Fatalf("expected 1 created, got %d", len(result.Created))
	}

	target := filepath.Join(repo, "AGENTS.md")
	fi, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected symlink")
	}
}

// TestLinkQuietSuppressesConsole locks in the spam fix: with quiet=true the
// warning must be returned to the caller (so the daemon can decide whether to
// log it) but nothing may be written to the console. Previously quiet=true
// still printed every warning, so the daemon re-dumped the same unresolved
// conflicts to the journal on every relink cycle.
func TestLinkQuietSuppressesConsole(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)
	// A directory at the host path is an unresolvable conflict (heal can't read
	// it), so link.Run returns a warning we can assert on. A divergent regular
	// file would just be healed and produce no warning.
	os.Mkdir(filepath.Join(repo, "AGENTS.md"), 0o755)

	var out, errOut bytes.Buffer
	oldOut, oldErr := console.Stdout, console.Stderr
	console.Stdout, console.Stderr = &out, &errOut
	defer func() { console.Stdout, console.Stderr = oldOut, oldErr }()

	result, err := link.Run(repo, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Warnings) != 1 {
		t.Fatalf("expected 1 warning in result, got %d", len(result.Warnings))
	}
	if out.Len() != 0 || errOut.Len() != 0 {
		t.Fatalf("quiet=true wrote to console: stdout=%q stderr=%q", out.String(), errOut.String())
	}
}

// TestLinkSkipsSweptDirectory locks in the phantom-conflict fix. When swarf
// has swept a whole directory, the host tree holds a single *directory*
// symlink (sub -> .links/sub) rather than per-file symlinks. Walking .links
// file by file builds target = hostRoot/sub/f.txt; Lstat follows the ancestor
// sub symlink and lands on the real file, which used to be misreported as a
// "real file exists" conflict on every relink cycle. Since the file already
// resolves to the source through that ancestor symlink, it must be reported as
// Skipped with zero Warnings.
func TestLinkSkipsSweptDirectory(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "sub", "f.txt")
	os.MkdirAll(filepath.Dir(source), 0o755)
	os.WriteFile(source, []byte("# swept\n"), 0o644)

	// Simulate a directory sweep: host `sub` is a single symlink to the swept
	// subtree in .links, mirroring `.hs -> .links/.hs`.
	dirTarget := filepath.Join(repo, "sub")
	rel, err := filepath.Rel(repo, filepath.Dir(source))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(rel, dirTarget); err != nil {
		t.Fatal(err)
	}

	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("expected 0 warnings for swept directory, got %d: %v", len(result.Warnings), result.Warnings)
	}
	if len(result.Skipped) != 1 {
		t.Fatalf("expected 1 skipped, got %d: %v", len(result.Skipped), result.Skipped)
	}
	if len(result.Created) != 0 {
		t.Fatalf("expected 0 created, got %d", len(result.Created))
	}
}

func TestLinkEmptyLinksDir(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Created) != 0 {
		t.Fatalf("expected 0 created for empty links, got %d", len(result.Created))
	}
}

func TestLinkNoProject(t *testing.T) {
	testutil.IsolateSwarfDiscovery(t)
	t.Chdir(t.TempDir())
	_, err := link.Run("", false)
	if err == nil {
		t.Fatal("expected error for no project")
	}
}

func TestLinkFixesStaleSymlink(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)

	// Create stale symlink pointing to wrong location
	target := filepath.Join(repo, "AGENTS.md")
	os.Symlink("/nonexistent/old/path", target)

	result, err := link.Run(repo, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Created) != 1 {
		t.Fatalf("expected 1 created (stale fix), got %d", len(result.Created))
	}
}

func TestLinkHealIsIdempotent(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)

	// First run creates symlink.
	r1, _ := link.Run(repo, true)
	if len(r1.Created) != 1 {
		t.Fatalf("expected 1 created on first run, got %d", len(r1.Created))
	}

	// Second run should skip (already healthy).
	r2, _ := link.Run(repo, true)
	if len(r2.Skipped) != 1 {
		t.Fatalf("expected 1 skipped on second run, got %d", len(r2.Skipped))
	}
	if len(r2.Created) != 0 || len(r2.Healed) != 0 {
		t.Fatal("expected no created or healed on second run")
	}
}

func TestRunWithFixUntracksSweptFile(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)

	// Stage and commit the file so it's tracked.
	target := filepath.Join(repo, "AGENTS.md")
	os.WriteFile(target, []byte("# Agents\n"), 0o644)
	testutil.GitAdd(t, repo, "AGENTS.md")
	testutil.GitCommit(t, repo, "add AGENTS.md")

	// RunWithFix should untrack it and heal the symlink.
	result, err := link.RunWithFix(repo, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Healed) != 1 {
		t.Fatalf("expected 1 healed, got %d", len(result.Healed))
	}

	// Verify it's a symlink now.
	fi, err := os.Lstat(target)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected symlink after fix")
	}
}
