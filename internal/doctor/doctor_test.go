package doctor_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mschulkind-oss/swarf/internal/config"
	"github.com/mschulkind-oss/swarf/internal/daemon/backends"
	"github.com/mschulkind-oss/swarf/internal/deletehold"
	"github.com/mschulkind-oss/swarf/internal/doctor"
	"github.com/mschulkind-oss/swarf/internal/exclude"
	"github.com/mschulkind-oss/swarf/internal/paths"
	"github.com/mschulkind-oss/swarf/internal/pull"
	"github.com/mschulkind-oss/swarf/internal/testutil"
)

func TestCheckGlobalConfigMissing(t *testing.T) {
	testutil.GitRepo(t)
	gc, c := doctor.CheckGlobalConfig()
	if c.OK {
		t.Fatal("expected config missing")
	}
	if gc != nil {
		t.Fatal("expected nil config")
	}
}

func TestCheckGlobalConfigPresent(t *testing.T) {
	testutil.GitRepo(t)
	config.WriteGlobalConfig(&config.GlobalConfig{Backend: "git", Remote: "test", Debounce: "5s"})
	gc, c := doctor.CheckGlobalConfig()
	if !c.OK {
		t.Fatalf("expected config present: %s", c.Msg)
	}
	if gc == nil {
		t.Fatal("expected non-nil config")
	}
}

func TestCheckGlobalConfigNoRemote(t *testing.T) {
	testutil.GitRepo(t)
	config.WriteGlobalConfig(&config.GlobalConfig{Backend: "git", Remote: "", Debounce: "5s"})
	gc, c := doctor.CheckGlobalConfig()
	if c.OK {
		t.Fatal("expected no-remote failure")
	}
	if gc == nil {
		t.Fatal("expected non-nil config even without remote")
	}
}

func TestCheckStoreExists(t *testing.T) {
	testutil.InitializedSwarf(t)
	c := doctor.CheckStore(nil)
	if !c.OK {
		t.Fatalf("expected store to exist: %s", c.Msg)
	}
}

func TestCheckStoreMissing(t *testing.T) {
	testutil.GitRepo(t)
	c := doctor.CheckStore(nil)
	if c.OK {
		t.Fatal("expected store to not exist")
	}
}

func TestCheckStoreNoLongerAutoCreates(t *testing.T) {
	// Doctor must never create the store — that's init's job.
	testutil.GitRepo(t)
	gc := &config.GlobalConfig{Backend: "git", Remote: "test", Debounce: "5s"}
	c := doctor.CheckStore(gc)
	if c.OK {
		t.Fatalf("expected store failure, got: %s", c.Msg)
	}
	if paths.IsDir(paths.StoreDir) {
		t.Fatal("doctor should not have created the store directory")
	}
}

func TestCheckStoreRemoteMissing(t *testing.T) {
	testutil.InitializedSwarf(t)
	c := doctor.CheckStoreRemote()
	if c.OK {
		t.Fatal("expected no remote")
	}
}

func TestCheckDaemonNotRunning(t *testing.T) {
	tmp := t.TempDir()
	paths.PIDFile = filepath.Join(tmp, "nonexistent.pid")
	c := doctor.CheckDaemonRunning()
	if c.OK {
		t.Fatal("expected daemon not running")
	}
}

func TestCheckDaemonStalePid(t *testing.T) {
	tmp := t.TempDir()
	pidFile := filepath.Join(tmp, "daemon.pid")
	os.WriteFile(pidFile, []byte("999999999"), 0o644)
	paths.PIDFile = pidFile
	c := doctor.CheckDaemonRunning()
	if c.OK {
		t.Fatal("expected daemon not running (stale)")
	}
}

func TestCheckLinksHealthy(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)
	target := filepath.Join(repo, "AGENTS.md")
	os.Symlink(source, target)
	c := doctor.CheckLinks(repo)
	if !c.OK {
		t.Fatalf("expected links healthy: %s", c.Msg)
	}
}

func TestCheckLinksReportsMissingNoLongerFixes(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)
	// No symlink created.

	c := doctor.CheckLinks(repo)
	if c.OK {
		t.Fatalf("expected failure for missing symlink, got ok: %s", c.Msg)
	}
	// Doctor must not auto-create it.
	if _, err := os.Lstat(filepath.Join(repo, "AGENTS.md")); err == nil {
		t.Fatal("doctor must not create the symlink")
	}
}

func TestCheckLinksNoDir(t *testing.T) {
	repo := testutil.GitRepo(t)
	c := doctor.CheckLinks(repo)
	if !c.OK {
		t.Fatal("expected ok when no links dir")
	}
}

func TestCheckSymlinksRelativeAllGood(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)
	target := filepath.Join(repo, "AGENTS.md")
	relPath, _ := filepath.Rel(filepath.Dir(target), source)
	os.Symlink(relPath, target)

	c := doctor.CheckSymlinksRelative(repo)
	if !c.OK {
		t.Fatalf("expected ok: %s", c.Msg)
	}
	if !strings.Contains(c.Msg, "All symlinks are relative") {
		t.Fatalf("unexpected msg: %s", c.Msg)
	}
}

func TestCheckSymlinksRelativeReportsAbsoluteNoLongerFixes(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	source := filepath.Join(paths.LinksDir(repo), "AGENTS.md")
	os.WriteFile(source, []byte("# Agents\n"), 0o644)
	target := filepath.Join(repo, "AGENTS.md")
	os.Symlink(source, target) // absolute

	c := doctor.CheckSymlinksRelative(repo)
	if c.OK {
		t.Fatalf("expected failure for absolute symlink: %s", c.Msg)
	}
	// Doctor must not rewrite it.
	linkDest, _ := os.Readlink(target)
	if !filepath.IsAbs(linkDest) {
		t.Fatalf("doctor must not rewrite the symlink — still expected absolute, got %q", linkDest)
	}
}

func TestCheckSymlinksRelativeNoLinks(t *testing.T) {
	repo := testutil.GitRepo(t)
	c := doctor.CheckSymlinksRelative(repo)
	if !c.OK {
		t.Fatal("expected ok when no links dir")
	}
}

func TestCheckGitignore(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	exclude.UpdateExcludes(repo, nil)
	checks := doctor.CheckGitignore(repo)
	for _, c := range checks {
		if c.Name == paths.SwarfDirName+"/" && !c.OK {
			t.Fatalf("swarf dir should be gitignored: %s", c.Msg)
		}
	}
}

func TestCheckGitignoreNotInRepo(t *testing.T) {
	tmp := t.TempDir()
	testutil.IsolateGitDiscovery(t, tmp)
	checks := doctor.CheckGitignore(tmp)
	if len(checks) != 1 || checks[0].OK {
		t.Fatal("expected 'not in repo' check failure")
	}
}

func TestCheckStoreNotGitRepo(t *testing.T) {
	testutil.GitRepo(t)
	os.MkdirAll(paths.StoreDir, 0o755)
	testutil.IsolateGitDiscovery(t, paths.StoreDir)
	c := doctor.CheckStore(nil)
	if c.OK {
		t.Fatal("expected failure for non-git store")
	}
}

func TestCheckStoreRemoteNoStore(t *testing.T) {
	testutil.GitRepo(t)
	c := doctor.CheckStoreRemote()
	if c.OK {
		t.Fatal("expected failure when store doesn't exist")
	}
}

func TestCheckStoreRemotePresent(t *testing.T) {
	testutil.InitializedSwarf(t)
	os.MkdirAll(paths.StoreDir, 0o755)
	cmd := exec.Command("git", "-C", paths.StoreDir, "remote", "add", "origin", "https://example.com/repo.git")
	cmd.Run()
	c := doctor.CheckStoreRemote()
	if !c.OK {
		t.Fatalf("expected remote present: %s", c.Msg)
	}
}

func TestCheckRemoteReachableNoConfig(t *testing.T) {
	testutil.GitRepo(t)
	c := doctor.CheckRemoteReachable()
	if c.OK {
		t.Fatal("expected failure with no config")
	}
}

func TestCheckRemoteReachableGitBadRemote(t *testing.T) {
	testutil.GitRepo(t)
	config.WriteGlobalConfig(&config.GlobalConfig{Backend: "git", Remote: "/nonexistent/repo.git", Debounce: "5s"})
	c := doctor.CheckRemoteReachable()
	if c.OK {
		t.Fatal("expected failure for bad git remote")
	}
}

func TestCheckRemoteReachableUnknownBackend(t *testing.T) {
	testutil.GitRepo(t)
	config.WriteGlobalConfig(&config.GlobalConfig{Backend: "s3", Remote: "bucket", Debounce: "5s"})
	c := doctor.CheckRemoteReachable()
	if c.OK {
		t.Fatal("expected failure for unknown backend")
	}
	if !strings.Contains(c.Msg, "Unknown backend") {
		t.Fatalf("expected 'Unknown backend': %s", c.Msg)
	}
}

func TestCheckDaemonBadPidContent(t *testing.T) {
	tmp := t.TempDir()
	pidFile := filepath.Join(tmp, "daemon.pid")
	os.WriteFile(pidFile, []byte("notanumber"), 0o644)
	paths.PIDFile = pidFile
	c := doctor.CheckDaemonRunning()
	if c.OK {
		t.Fatal("expected daemon not running for bad PID")
	}
}

func TestCheckGitignoreLinkedFiles(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	linksDir := paths.LinksDir(repo)
	os.WriteFile(filepath.Join(linksDir, "AGENTS.md"), []byte("# Agents\n"), 0o644)
	exclude.UpdateExcludes(repo, []string{"AGENTS.md"})
	checks := doctor.CheckGitignore(repo)
	foundAgents := false
	for _, c := range checks {
		if c.Name == "AGENTS.md" {
			foundAgents = true
			if !c.OK {
				t.Fatalf("expected AGENTS.md to be gitignored: %s", c.Msg)
			}
		}
	}
	if !foundAgents {
		t.Fatal("expected AGENTS.md check in results")
	}
}

func TestRunChecks(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	config.WriteGlobalConfig(&config.GlobalConfig{Backend: "git", Remote: "test", Debounce: "5s"})
	result := doctor.RunChecks(repo)
	if len(result.Project) == 0 {
		t.Fatal("expected project checks")
	}
	if len(result.System) == 0 {
		t.Fatal("expected system checks")
	}
	if result.InJail {
		t.Fatal("expected InJail=false with global config present")
	}
}

func TestRunChecksJailMode(t *testing.T) {
	testutil.InitializedSwarf(t)
	// No global config written — simulates jail environment.
	result := doctor.RunChecks("")
	if !result.InJail {
		t.Fatal("expected InJail=true without global config")
	}
	if len(result.System) != 0 {
		t.Fatal("expected no system checks in jail mode")
	}
}

func TestCheckDeleteHolds(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	slug := filepath.Base(repo)
	config.RegisterDrawer(slug, repo)
	gc := &config.GlobalConfig{Backend: "git"}

	checks := doctor.CheckDeleteHolds(gc)
	if len(checks) != 1 || !checks[0].OK {
		t.Fatalf("no hold should be one passing check, got %+v", checks)
	}

	if err := deletehold.Write(paths.DeleteHoldMarker(slug), &deletehold.Hold{Count: 3, Sample: []string{"x.md"}}); err != nil {
		t.Fatal(err)
	}
	checks = doctor.CheckDeleteHolds(gc)
	if len(checks) != 1 || checks[0].OK {
		t.Fatalf("a held project should fail its check, got %+v", checks)
	}
	msg := checks[0].Msg
	for _, want := range []string{slug, "3 tracked file(s)", "--allow-deletes", "swarf pull"} {
		if !strings.Contains(msg, want) {
			t.Errorf("doctor message missing %q:\n%s", want, msg)
		}
	}
}

// swarf doctor lists each held project among its system checks.
func TestRunChecksReportsDeleteHold(t *testing.T) {
	repo := testutil.InitializedSwarf(t)
	slug := filepath.Base(repo)
	config.RegisterDrawer(slug, repo)
	config.WriteGlobalConfig(&config.GlobalConfig{Backend: "git", Remote: "test", Debounce: "5s"})
	if err := deletehold.Write(paths.DeleteHoldMarker(slug), &deletehold.Hold{Count: 3, Sample: []string{"x.md"}}); err != nil {
		t.Fatal(err)
	}

	for _, c := range doctor.RunChecks(repo).System {
		if c.Name == "delete hold" {
			if c.OK || !strings.Contains(c.Msg, slug) {
				t.Fatalf("expected a failing delete hold check naming %s, got %+v", slug, c)
			}
			return
		}
	}
	t.Fatal("RunChecks should include the delete hold check")
}

// swarf doctor reports a machine subtree whose owner token belongs to a
// different store, and passes when the subtree is unclaimed or ours.
func TestCheckMachineOwner(t *testing.T) {
	if _, err := exec.LookPath("rclone"); err != nil {
		t.Skip("rclone not installed")
	}
	testutil.InitializedSwarf(t)
	remote := t.TempDir()
	gc := &config.GlobalConfig{Backend: "rclone", Remote: remote, MachineID: "box"}
	subtreeGit := filepath.Join(remote, backends.MachineSuffix, "box", ".git")

	if c := doctor.CheckMachineOwner(gc); !c.OK {
		t.Errorf("unclaimed subtree should pass: %+v", c)
	}

	// A store that has never pushed would claim a fresh token, so a
	// subtree someone else already claimed is a mismatch too.
	os.MkdirAll(subtreeGit, 0o755)
	os.WriteFile(filepath.Join(subtreeGit, backends.OwnerTokenFile), []byte("other\n"), 0o644)
	if c := doctor.CheckMachineOwner(gc); c.OK {
		t.Errorf("a claimed subtree should fail for a store with no token yet: %+v", c)
	}
	if _, ok := backends.ReadOwnerToken(paths.StoreDir); ok {
		t.Error("doctor must not create the owner token")
	}

	tok, err := backends.EnsureOwnerToken(paths.StoreDir)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(subtreeGit, 0o755)
	os.WriteFile(filepath.Join(subtreeGit, backends.OwnerTokenFile), []byte(tok+"\n"), 0o644)
	if c := doctor.CheckMachineOwner(gc); !c.OK {
		t.Errorf("our own subtree should pass: %+v", c)
	}

	os.WriteFile(filepath.Join(subtreeGit, backends.OwnerTokenFile), []byte("other\n"), 0o644)
	c := doctor.CheckMachineOwner(gc)
	if c.OK {
		t.Fatalf("a subtree another store owns should fail: %+v", c)
	}
	for _, want := range []string{"box", "different store", "--take-over", "[machine] id"} {
		if !strings.Contains(c.Msg, want) {
			t.Errorf("doctor message missing %q:\n%s", want, c.Msg)
		}
	}
	// Only the ways out are Fix lines; the note that pushes still commit
	// locally is not one.
	if !strings.Contains(c.Msg, "\n    Pushes commit locally") || strings.Contains(c.Msg, "Fix:   Pushes") {
		t.Errorf("the local-commit note should be its own line, not a Fix:\n%s", c.Msg)
	}
	if n := strings.Count(c.Msg, "Fix: "); n != 2 {
		t.Errorf("doctor message should list exactly two fixes, got %d:\n%s", n, c.Msg)
	}

	if c := doctor.CheckMachineOwner(&config.GlobalConfig{Backend: "git", Remote: remote}); !c.OK || c.Msg != "" {
		t.Errorf("git backend should skip the check, got %+v", c)
	}
}

// With the git backend, swarf doctor reports this machine's machine
// branch when it exists and is not an ancestor of the store's HEAD: a
// different store with the same machine_id pushed it, and pushes are
// refused. An absent branch, or one this store pushed, passes.
func TestCheckMachineOwnerGit(t *testing.T) {
	testutil.InitializedSwarf(t)
	bare := testutil.BareRemote(t)
	gitC := func(dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitC(paths.StoreDir, "remote", "add", "origin", bare)
	gitC(paths.StoreDir, "commit", "--allow-empty", "-m", "mine")
	gc := &config.GlobalConfig{Backend: "git", Remote: bare, MachineID: "box"}

	if c := doctor.CheckMachineOwner(gc); !c.OK || !strings.Contains(c.Msg, "machines/box") {
		t.Errorf("an absent machine branch should pass and name it: %+v", c)
	}

	gitC(paths.StoreDir, "push", "origin", "HEAD:refs/heads/machines/box")
	gitC(paths.StoreDir, "commit", "--allow-empty", "-m", "not pushed yet")
	if c := doctor.CheckMachineOwner(gc); !c.OK {
		t.Errorf("a machine branch behind HEAD should pass: %+v", c)
	}

	other := t.TempDir()
	gitC(other, "init")
	gitC(other, "-c", "user.email=o@o", "-c", "user.name=o", "commit", "--allow-empty", "-m", "other store")
	gitC(other, "push", "--force", bare, "HEAD:refs/heads/machines/box")
	c := doctor.CheckMachineOwner(gc)
	if c.OK {
		t.Fatalf("a machine branch that is not an ancestor of HEAD should fail: %+v", c)
	}
	for _, want := range []string{"machines/box", "different store", "--take-over", "discards", "[machine] id"} {
		if !strings.Contains(c.Msg, want) {
			t.Errorf("doctor message missing %q:\n%s", want, c.Msg)
		}
	}
	if n := strings.Count(c.Msg, "Fix: "); n != 2 {
		t.Errorf("doctor message should list exactly two fixes, got %d:\n%s", n, c.Msg)
	}
}

// The git backend now keeps last-seen peer refs too, so doctor lists
// them as it does for rclone.
func TestCheckPeerRefsGitBackend(t *testing.T) {
	testutil.InitializedSwarf(t)
	config.WriteGlobalConfig(&config.GlobalConfig{Backend: "git", Remote: "r", Debounce: "5s"})
	testutil.GitCommit(t, paths.StoreDir, "seed")
	out, err := exec.Command("git", "-C", paths.StoreDir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "-C", paths.StoreDir, "update-ref", "refs/swarf-peers/laptop", strings.TrimSpace(string(out))).Run(); err != nil {
		t.Fatal(err)
	}
	c := doctor.CheckPeerRefs()
	if !strings.Contains(c.Msg, "laptop") {
		t.Errorf("doctor should list the git backend's last-seen peer refs, got %q", c.Msg)
	}
}

// A store with no commits whose machine branch is already on the remote
// is a reinstalled machine, and 'swarf pull' starts the store from that
// branch (reinstall recovery). doctor says to run it, not to take over
// the branch, which would discard the old store's only copy of its data.
func TestCheckMachineOwnerGitNoCommitsSaysPull(t *testing.T) {
	testutil.InitializedSwarf(t)
	bare := testutil.BareRemote(t)
	gitC := func(dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitC(paths.StoreDir, "remote", "add", "origin", bare)
	old := t.TempDir()
	gitC(old, "init")
	gitC(old, "-c", "user.email=o@o", "-c", "user.name=o", "commit", "--allow-empty", "-m", "old store")
	gitC(old, "push", bare, "HEAD:refs/heads/machines/box")
	gc := &config.GlobalConfig{Backend: "git", Remote: bare, MachineID: "box"}

	c := doctor.CheckMachineOwner(gc)
	if c.OK {
		t.Fatalf("a store with no commits and an existing machine branch needs a pull first: %+v", c)
	}
	for _, want := range []string{"machines/box", "swarf pull"} {
		if !strings.Contains(c.Msg, want) {
			t.Errorf("doctor message missing %q:\n%s", want, c.Msg)
		}
	}
	for _, unwanted := range []string{"--take-over"} {
		if strings.Contains(c.Msg, unwanted) {
			t.Errorf("doctor message should not contain %q:\n%s", unwanted, c.Msg)
		}
	}
}

// swarf doctor reports each legacy branch still on the git remote and
// why it is not retired yet: not folded into the store, folded but not
// yet on the machine branch, or refused by the remote. A tombstone is
// not waiting for anything.
func TestCheckLegacyBranches(t *testing.T) {
	testutil.InitializedSwarf(t)
	bare := testutil.BareRemote(t)
	gitC := func(dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitC(paths.StoreDir, "remote", "add", "origin", bare)
	gc := &config.GlobalConfig{Backend: "git", Remote: bare, MachineID: "box"}
	if c := doctor.CheckLegacyBranches(gc); !c.OK || strings.Contains(c.Msg, "main") {
		t.Errorf("a remote with no legacy branch should pass: %+v", c)
	}

	older := t.TempDir()
	gitC(older, "init")
	gitC(older, "-c", "user.email=o@o", "-c", "user.name=o", "commit", "--allow-empty", "-m", "older swarf")
	gitC(older, "push", bare, "HEAD:refs/heads/main")
	c := doctor.CheckLegacyBranches(gc)
	for _, want := range []string{"main", "not folded", "swarf pull"} {
		if !strings.Contains(c.Msg, want) {
			t.Errorf("an unfolded legacy branch should be reported with %q: %+v", want, c)
		}
	}

	gitC(paths.StoreDir, "fetch", bare, "main")
	gitC(paths.StoreDir, "reset", "--hard", "FETCH_HEAD")
	c = doctor.CheckLegacyBranches(gc)
	for _, want := range []string{"main", "machines/box", "swarf push"} {
		if !strings.Contains(c.Msg, want) {
			t.Errorf("a folded but unpushed legacy branch should be reported with %q: %+v", want, c)
		}
	}

	hook := "#!/bin/sh\necho 'main is protected' >&2\nexit 1\n"
	os.WriteFile(filepath.Join(bare, "hooks", "pre-receive"), []byte(hook), 0o755)
	gitC(paths.StoreDir, "update-ref", backends.PushedRef("box"), "HEAD")
	gitC(paths.StoreDir, "update-ref", backends.LegacyRef("main"), "HEAD")
	backends.RetireLegacyBranches(context.Background(), paths.StoreDir, "box")
	c = doctor.CheckLegacyBranches(gc)
	if c.OK {
		t.Fatalf("a legacy branch the remote refused to retire should fail: %+v", c)
	}
	for _, want := range []string{"main", "main is protected", "Fix: "} {
		if !strings.Contains(c.Msg, want) {
			t.Errorf("the refusal should be reported with %q:\n%s", want, c.Msg)
		}
	}

	os.Remove(filepath.Join(bare, "hooks", "pre-receive"))
	tomb := t.TempDir()
	gitC(tomb, "init")
	os.WriteFile(filepath.Join(tomb, backends.TombstoneFile), []byte("empty\n"), 0o644)
	gitC(tomb, "add", "-A")
	gitC(tomb, "-c", "user.email=o@o", "-c", "user.name=o", "commit", "-m", "retire\n\n"+backends.TombstoneTrailer)
	gitC(tomb, "push", "--force", bare, "HEAD:refs/heads/main")
	gitC(paths.StoreDir, "fetch", bare, "main")
	if c := doctor.CheckLegacyBranches(gc); !c.OK || strings.Contains(c.Msg, "not folded") {
		t.Errorf("a tombstone is not a legacy branch waiting to be retired: %+v", c)
	}
}

// A tombstone another machine wrote still counts as retired after the
// store garbage-collects: the pull that recognized it keeps a ref to it,
// so doctor does not report it as a legacy branch with commits not
// folded in.
func TestCheckLegacyBranchesTombstoneSurvivesGC(t *testing.T) {
	testutil.InitializedSwarf(t)
	bare := testutil.BareRemote(t)
	gitC := func(dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitC(paths.StoreDir, "remote", "add", "origin", bare)
	gc := &config.GlobalConfig{Backend: "git", Remote: bare, Debounce: "5s", MachineID: "box"}
	config.WriteGlobalConfig(gc)

	tomb := t.TempDir()
	gitC(tomb, "init")
	os.WriteFile(filepath.Join(tomb, backends.TombstoneFile), []byte("empty\n"), 0o644)
	gitC(tomb, "add", "-A")
	gitC(tomb, "-c", "user.email=o@o", "-c", "user.name=o", "commit", "-m", "retire\n\n"+backends.TombstoneTrailer)
	gitC(tomb, "push", bare, "HEAD:refs/heads/main")

	if err := pull.Run(context.Background(), pull.Options{}); err != nil {
		t.Fatalf("pull: %v", err)
	}
	gitC(paths.StoreDir, "reflog", "expire", "--expire=now", "--all")
	gitC(paths.StoreDir, "gc", "-q", "--prune=now")
	if c := doctor.CheckLegacyBranches(gc); !c.OK || strings.Contains(c.Msg, "not folded") {
		t.Errorf("a tombstone the store recognized should still count as retired after gc: %+v", c)
	}
}
