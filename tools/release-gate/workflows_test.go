package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// These offline fixtures run the real release scripts against a local Git origin
// and a recording gh stub. No GitHub access or release mutation is permitted.
type releaseScriptsFixture struct {
	t                        *testing.T
	base, repo, sha, ghCalls string
	env                      []string
}

func workflowsRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func readWorkflowFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeWorkflowFile(t *testing.T, path, content string, mode fs.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func newReleaseScriptsFixture(t *testing.T) *releaseScriptsFixture {
	t.Helper()
	root := workflowsRoot(t)
	scratch := filepath.Join(root, ".scratch")
	if err := os.MkdirAll(scratch, 0755); err != nil {
		t.Fatal(err)
	}
	base, err := os.MkdirTemp(scratch, "release-workflows-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(base); err != nil {
			t.Error(err)
		}
	})
	f := &releaseScriptsFixture{t: t, base: base, repo: filepath.Join(base, "repo"), ghCalls: filepath.Join(base, "gh-calls")}
	scripts := filepath.Join(root, "scripts")
	if err := filepath.WalkDir(scripts, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == "__pycache__" && entry.IsDir() {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(f.repo, rel)
		if entry.IsDir() {
			return os.MkdirAll(dest, 0755)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, data, info.Mode().Perm())
	}); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(base, "bin")
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	writeWorkflowFile(t, filepath.Join(bin, "gh"), "#!/bin/sh\nprintf \"%s\\n\" \"$*\" >> \"$GH_CALLS\"\nexit \"${GH_EXIT:-0}\"\n", 0755)
	f.env = append(os.Environ(), "RELEASE_VERSION_TODAY=2026-12-28", "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_CALLS="+f.ghCalls, "TMPDIR="+base)
	f.git("init", "-q", "-b", "main")
	f.git("config", "user.name", "Release test")
	f.git("config", "user.email", "release-test@example.invalid")
	f.notes("## [1.2.3] - 2026-12-20\n\nYou can restore files from another machine.\n")
	f.git("add", ".")
	f.git("commit", "-qm", "test: prepare release fixture")
	f.sha = strings.TrimSpace(f.git("rev-parse", "HEAD"))
	origin := filepath.Join(base, "origin.git")
	f.git("init", "-q", "--bare", origin)
	f.git("remote", "add", "origin", origin)
	f.git("push", "-q", "origin", "main")
	return f
}

func (f *releaseScriptsFixture) git(args ...string) string {
	f.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = f.repo, f.env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		f.t.Fatalf("git %q: %v\n%s", args, err, stderr.String())
	}
	return string(out)
}

func (f *releaseScriptsFixture) notes(body string) {
	f.t.Helper()
	writeWorkflowFile(f.t, filepath.Join(f.repo, "CHANGELOG.md"), "# Changelog\n\n"+body, 0644)
}

type releaseScriptResult struct {
	stdout, stderr string
	code           int
}

func (f *releaseScriptsFixture) script(name string, env []string, args ...string) releaseScriptResult {
	f.t.Helper()
	cmd := exec.Command("sh", append([]string{"scripts/" + name}, args...)...)
	cmd.Dir, cmd.Env = f.repo, append(append([]string{}, f.env...), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			f.t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	return releaseScriptResult{stdout.String(), stderr.String(), code}
}

func requireReleaseScriptSuccess(t *testing.T, result releaseScriptResult) {
	t.Helper()
	if result.code != 0 {
		t.Fatalf("exit %d: %s%s", result.code, result.stdout, result.stderr)
	}
}
func requireReleaseScriptFailure(t *testing.T, result releaseScriptResult) {
	t.Helper()
	if result.code == 0 {
		t.Fatalf("script succeeded: %s%s", result.stdout, result.stderr)
	}
}
func (f *releaseScriptsFixture) noGHCalls() {
	f.t.Helper()
	if _, err := os.Stat(f.ghCalls); !errors.Is(err, os.ErrNotExist) {
		f.t.Fatalf("gh calls file must not exist: %v", err)
	}
}
func (f *releaseScriptsFixture) noRemoteTags() {
	f.t.Helper()
	if tags := f.git("ls-remote", "--tags", "origin"); tags != "" {
		f.t.Fatalf("remote tags = %q, want none", tags)
	}
}
func (f *releaseScriptsFixture) noDispatch(result releaseScriptResult) {
	f.t.Helper()
	requireReleaseScriptFailure(f.t, result)
	f.noGHCalls()
	f.noRemoteTags()
}
func requireWorkflowContains(t *testing.T, content string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(content, want) {
			t.Errorf("missing %q in:\n%s", want, content)
		}
	}
}
func requireWorkflowExcludes(t *testing.T, content string, unwanted ...string) {
	t.Helper()
	for _, value := range unwanted {
		if strings.Contains(content, value) {
			t.Errorf("unexpected %q in:\n%s", value, content)
		}
	}
}

func TestReleaseScriptsRequestDispatchesFrozenSHAWithoutTagging(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	result := f.script("request-release.sh", nil)
	requireReleaseScriptSuccess(t, result)
	want := "workflow run release-request.yml --repo mschulkind-oss/swarf --ref main -f version=1.2.3 -f sha=" + f.sha
	if got := strings.TrimSpace(readWorkflowFile(t, f.ghCalls)); got != want {
		t.Fatalf("gh calls = %q, want %q", got, want)
	}
	f.noRemoteTags()
}
func TestReleaseScriptsRequestRefusesArgument(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	f.noDispatch(f.script("request-release.sh", nil, "1.2.3"))
}
func TestReleaseScriptsRequestRefusesDirtyTree(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	writeWorkflowFile(t, filepath.Join(f.repo, "extra"), "uncommitted", 0644)
	f.noDispatch(f.script("request-release.sh", nil))
}
func TestReleaseScriptsRequestRefusesOtherBranch(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	f.git("checkout", "-qb", "topic")
	f.noDispatch(f.script("request-release.sh", nil))
}
func TestReleaseScriptsRequestRefusesUnpushedCommit(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	f.git("commit", "--allow-empty", "-qm", "test: unpushed commit")
	f.noDispatch(f.script("request-release.sh", nil))
}
func TestReleaseScriptsRequestRefusesExistingTag(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	f.git("tag", "-a", "v1.2.3", "-m", "test fixture")
	f.git("push", "-q", "origin", "v1.2.3")
	result := f.script("request-release.sh", nil)
	requireReleaseScriptFailure(t, result)
	requireWorkflowContains(t, result.stderr, "already exists")
	f.noGHCalls()
}
func TestReleaseScriptsRequestReportsDispatchFailure(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	result := f.script("request-release.sh", []string{"GH_EXIT=1"})
	requireReleaseScriptFailure(t, result)
	requireWorkflowExcludes(t, result.stdout, "Requested")
	f.noRemoteTags()
}
func TestReleaseScriptsVersionRefusesUnreleasedFutureDuplicateAndInvalidDate(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	for i, body := range []string{
		"## [Unreleased]\n\nYou can restore files.\n",
		"## [1.2.3] - 2999-01-01\n\nYou can restore files.\n",
		"## [1.2.3] - 2026-12-01\n\nNotes.\n\n## [1.2.3] - 2026-11-01\n\nDuplicate.\n",
		"## [1.2.3] - 2026-02-30\n\nYou can restore files.\n",
		"## [01.2.3] - 2026-12-20\n\nYou can restore files.\n",
		"## [1.2.3-.] - 2026-12-20\n\nYou can restore files.\n",
		"## [1.2.3-01] - 2026-12-20\n\nYou can restore files.\n",
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			f.notes(body)
			requireReleaseScriptFailure(t, f.script("release-version.sh", nil))
		})
	}
}
func TestReleaseScriptsRequestRefusesStubNotesBeforeDispatch(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	f.notes("## [1.2.3] - 2026-12-20\n\nTODO\n")
	f.noDispatch(f.script("request-release.sh", nil))
}
func (f *releaseScriptsFixture) trustedInputs() []string {
	return []string{"GITHUB_REF=refs/heads/main", "GITHUB_RUN_ATTEMPT=1", "GITHUB_SHA=" + f.sha, "RELEASE_SHA=" + f.sha, "RELEASE_VERSION=1.2.3"}
}
func TestReleaseScriptsTrustedInputsRefuseRerunWrongRefBadSHAAndWrongCheckout(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	valid := f.trustedInputs()
	requireReleaseScriptSuccess(t, f.script("check-release-inputs.sh", valid))
	for _, override := range []string{"GITHUB_RUN_ATTEMPT=2", "GITHUB_REF=refs/heads/topic", "RELEASE_SHA=main", "RELEASE_VERSION=1.2.3;exit 0", "GITHUB_SHA=" + strings.Repeat("0", 40), "RELEASE_SHA=" + strings.Repeat("0", 40)} {
		t.Run(override, func(t *testing.T) {
			requireReleaseScriptFailure(t, f.script("check-release-inputs.sh", append(append([]string{}, valid...), override)))
		})
	}
}
func TestReleaseScriptsVerifyReleaseTagRejectsLightweightOrMismatchedTagBeforeAPI(t *testing.T) {
	f := newReleaseScriptsFixture(t)
	valid := append(f.trustedInputs(), "RUNNER_TEMP="+f.base)
	f.git("tag", "v1.2.3")
	f.git("push", "-q", "origin", "v1.2.3")
	result := f.script("verify-release-tag.sh", valid)
	requireReleaseScriptFailure(t, result)
	requireWorkflowContains(t, result.stderr, "annotated tag")
	f.git("push", "-q", "origin", ":refs/tags/v1.2.3")
	f.git("tag", "-d", "v1.2.3")
	f.git("commit", "--allow-empty", "-qm", "test: different release target")
	newer := strings.TrimSpace(f.git("rev-parse", "HEAD"))
	f.git("push", "-q", "origin", "main")
	f.git("tag", "-a", "v1.2.3", "-m", "test mismatch")
	f.git("push", "-q", "origin", "v1.2.3")
	result = f.script("verify-release-tag.sh", append(valid, "GITHUB_SHA="+newer))
	requireReleaseScriptFailure(t, result)
	requireWorkflowContains(t, result.stderr, "differs")
}

func TestReleaseWiringWorkflowCapabilityBoundaryAndDispatchTriggers(t *testing.T) {
	root := workflowsRoot(t)
	workflow := func(name string) string { return readWorkflowFile(t, filepath.Join(root, ".github/workflows", name)) }
	request := workflow("release-request.yml")
	eligibility, remainder, ok := strings.Cut(request, "  prepare-target:")
	if !ok {
		t.Fatal("missing prepare-target job")
	}
	preparation, mutation, ok := strings.Cut(remainder, "  tag-and-release:")
	if !ok {
		t.Fatal("missing tag-and-release job")
	}
	requireWorkflowContains(t, eligibility, "--dispatch-on-missing")
	requireWorkflowExcludes(t, eligibility+preparation, "contents: write")
	requireWorkflowContains(t, preparation, "persist-credentials: false")
	requireWorkflowContains(t, mutation, "needs: [eligibility, prepare-target]", `--sha "$RELEASE_SHA"`, "sh scripts/check-release-inputs.sh", `git tag -a "v${RELEASE_VERSION}"`, `"$RELEASE_SHA"`)
	requireWorkflowExcludes(t, mutation, "ref: ${{ inputs.sha }}")
	for _, name := range []string{"release.yml", "publish.yml"} {
		content := workflow(name)
		requireWorkflowContains(t, content, "  workflow_dispatch:", "run: sh scripts/verify-release-tag.sh", "needs: eligibility", "if: github.run_attempt != 1")
		requireWorkflowExcludes(t, content, "  push:", "  release:\n")
	}
	requireWorkflowContains(t, workflow("release.yml"), "--release-notes ${{ runner.temp }}/release-notes.md", `changelog-section.sh --link-base "$base" --unwrap`)
	requireWorkflowContains(t, workflow("publish.yml"), "--license Apache-2.0", "--trusted-publishing always")
}
func TestReleaseWiringCIIdentityAndNonCancellingReleaseProof(t *testing.T) {
	ci := readWorkflowFile(t, filepath.Join(workflowsRoot(t), ".github/workflows/ci.yml"))
	requireWorkflowContains(t, ci, "format('CI release {0}', inputs.sha)", "format('CI-release-{0}', inputs.sha)", "cancel-in-progress: ${{ github.event_name != 'workflow_dispatch' }}", "name: Linux (check-ci)", "name: macOS (build & test)", "run: just check-ci")
}
func TestReleaseWiringAgentBriefingSizeBudget(t *testing.T) {
	data := readWorkflowFile(t, filepath.Join(workflowsRoot(t), "AGENTS.md"))
	if len(data) > 12*1024 {
		t.Errorf("AGENTS.md = %d bytes, limit 12288", len(data))
	}
	// Count CR, LF, and CRLF lines as Python's bytes.splitlines did.
	lineData := strings.ReplaceAll(strings.ReplaceAll(data, "\r\n", "\n"), "\r", "\n")
	lines := strings.Count(lineData, "\n")
	if len(lineData) > 0 && !strings.HasSuffix(lineData, "\n") {
		lines++
	}
	if lines > 150 {
		t.Errorf("AGENTS.md = %d lines, limit 150", lines)
	}
}
