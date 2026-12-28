"""Offline tests for the public release entrypoint and trusted input boundary."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]


class ReleaseScriptsTest(unittest.TestCase):
    def setUp(self):
        self.scratch = tempfile.TemporaryDirectory(dir=os.environ["TMPDIR"])
        self.addCleanup(self.scratch.cleanup)
        self.base = Path(self.scratch.name)
        self.repo = self.base / "repo"
        self.repo.mkdir()
        shutil.copytree(ROOT / "scripts", self.repo / "scripts", ignore=shutil.ignore_patterns("__pycache__"))
        self.env = dict(os.environ, RELEASE_VERSION_TODAY="2026-12-28")
        self.gh_calls = self.base / "gh-calls"
        bin_dir = self.base / "bin"
        bin_dir.mkdir()
        gh = bin_dir / "gh"
        gh.write_text('#!/bin/sh\nprintf "%s\\n" "$*" >> "$GH_CALLS"\nexit "${GH_EXIT:-0}"\n')
        gh.chmod(0o755)
        self.env.update(PATH=str(bin_dir) + os.pathsep + self.env["PATH"], GH_CALLS=str(self.gh_calls))
        self.git("init", "-q", "-b", "main")
        self.git("config", "user.name", "Release test")
        self.git("config", "user.email", "release-test@example.invalid")
        self.notes("## [1.2.3] - 2026-12-20\n\nYou can restore files from another machine.\n")
        self.git("add", ".")
        self.git("commit", "-qm", "test: prepare release fixture")
        self.sha = self.git("rev-parse", "HEAD").strip()
        self.origin = self.base / "origin.git"
        subprocess.run(["git", "init", "-q", "--bare", str(self.origin)], check=True)
        self.git("remote", "add", "origin", str(self.origin))
        self.git("push", "-q", "origin", "main")

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.repo, env=self.env, text=True)

    def notes(self, body):
        (self.repo / "CHANGELOG.md").write_text("# Changelog\n\n" + body)

    def script(self, name, *args, **env):
        return subprocess.run(["sh", "scripts/" + name, *args], cwd=self.repo,
                              env=dict(self.env, **env), text=True, capture_output=True)

    def assert_no_dispatch(self, result):
        self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertFalse(self.gh_calls.exists())
        self.assertEqual(self.git("ls-remote", "--tags", "origin"), "")

    def test_request_dispatches_frozen_sha_without_tagging(self):
        result = self.script("request-release.sh")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(self.gh_calls.read_text().strip(),
                         "workflow run release-request.yml --repo mschulkind-oss/swarf --ref main -f version=1.2.3 -f sha=" + self.sha)
        self.assertEqual(self.git("ls-remote", "--tags", "origin"), "")

    def test_request_refuses_argument(self):
        self.assert_no_dispatch(self.script("request-release.sh", "1.2.3"))

    def test_request_refuses_dirty_tree(self):
        (self.repo / "extra").write_text("uncommitted")
        self.assert_no_dispatch(self.script("request-release.sh"))

    def test_request_refuses_other_branch(self):
        self.git("checkout", "-qb", "topic")
        self.assert_no_dispatch(self.script("request-release.sh"))

    def test_request_refuses_unpushed_commit(self):
        self.git("commit", "--allow-empty", "-qm", "test: unpushed commit")
        self.assert_no_dispatch(self.script("request-release.sh"))

    def test_request_refuses_existing_tag(self):
        self.git("tag", "-a", "v1.2.3", "-m", "test fixture")
        self.git("push", "-q", "origin", "v1.2.3")
        result = self.script("request-release.sh")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("already exists", result.stderr)
        self.assertFalse(self.gh_calls.exists())

    def test_request_reports_dispatch_failure(self):
        result = self.script("request-release.sh", GH_EXIT="1")
        self.assertNotEqual(result.returncode, 0)
        self.assertNotIn("Requested", result.stdout)
        self.assertEqual(self.git("ls-remote", "--tags", "origin"), "")

    def test_version_refuses_unreleased_future_duplicate_and_invalid_date(self):
        for body in [
            "## [Unreleased]\n\nYou can restore files.\n",
            "## [1.2.3] - 2999-01-01\n\nYou can restore files.\n",
            "## [1.2.3] - 2026-12-01\n\nNotes.\n\n## [1.2.3] - 2026-11-01\n\nDuplicate.\n",
            "## [1.2.3] - 2026-02-30\n\nYou can restore files.\n",
            "## [01.2.3] - 2026-12-20\n\nYou can restore files.\n",
            "## [1.2.3-.] - 2026-12-20\n\nYou can restore files.\n",
            "## [1.2.3-01] - 2026-12-20\n\nYou can restore files.\n",
        ]:
            with self.subTest(body=body):
                self.notes(body)
                self.assertNotEqual(self.script("release-version.sh").returncode, 0)

    def test_request_refuses_stub_notes_before_dispatch(self):
        self.notes("## [1.2.3] - 2026-12-20\n\nTODO\n")
        self.assert_no_dispatch(self.script("request-release.sh"))

    def test_trusted_inputs_refuse_rerun_wrong_ref_bad_sha_and_wrong_checkout(self):
        valid = dict(GITHUB_REF="refs/heads/main", GITHUB_RUN_ATTEMPT="1", GITHUB_SHA=self.sha,
                     RELEASE_SHA=self.sha, RELEASE_VERSION="1.2.3")
        result = self.script("check-release-inputs.sh", **valid)
        self.assertEqual(result.returncode, 0, result.stderr)
        for override in [dict(GITHUB_RUN_ATTEMPT="2"), dict(GITHUB_REF="refs/heads/topic"),
                         dict(RELEASE_SHA="main"), dict(RELEASE_VERSION="1.2.3;exit 0"),
                         dict(GITHUB_SHA="0" * 40), dict(RELEASE_SHA="0" * 40)]:
            with self.subTest(override=override):
                result = self.script("check-release-inputs.sh", **dict(valid, **override))
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)

    def test_verify_release_tag_rejects_lightweight_or_mismatched_tag_before_api(self):
        valid = dict(GITHUB_REF="refs/heads/main", GITHUB_RUN_ATTEMPT="1", GITHUB_SHA=self.sha,
                     RELEASE_SHA=self.sha, RELEASE_VERSION="1.2.3", RUNNER_TEMP=str(self.base))
        self.git("tag", "v1.2.3")
        self.git("push", "-q", "origin", "v1.2.3")
        result = self.script("verify-release-tag.sh", **valid)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("annotated tag", result.stderr)
        self.git("push", "-q", "origin", ":refs/tags/v1.2.3")
        self.git("tag", "-d", "v1.2.3")
        self.git("commit", "--allow-empty", "-qm", "test: different release target")
        newer = self.git("rev-parse", "HEAD").strip()
        self.git("push", "-q", "origin", "main")
        self.git("tag", "-a", "v1.2.3", "-m", "test mismatch")
        self.git("push", "-q", "origin", "v1.2.3")
        result = self.script("verify-release-tag.sh", **dict(valid, GITHUB_SHA=newer))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("differs", result.stderr)


class ReleaseWiringTest(unittest.TestCase):
    def test_workflow_capability_boundary_and_dispatch_triggers(self):
        request = (ROOT / ".github/workflows/release-request.yml").read_text()
        eligibility, remainder = request.split("  prepare-target:", 1)
        preparation, mutation = remainder.split("  tag-and-release:", 1)
        self.assertIn("--dispatch-on-missing", eligibility)
        self.assertNotIn("contents: write", eligibility + preparation)
        self.assertIn("persist-credentials: false", preparation)
        self.assertIn("needs: [eligibility, prepare-target]", mutation)
        self.assertIn("--sha \"$RELEASE_SHA\"", mutation)
        self.assertIn("sh scripts/check-release-inputs.sh", mutation)
        self.assertIn('git tag -a "v${RELEASE_VERSION}"', mutation)
        self.assertIn('"$RELEASE_SHA"', mutation)
        self.assertNotIn("ref: ${{ inputs.sha }}", mutation)
        for workflow in ["release.yml", "publish.yml"]:
            content = (ROOT / ".github/workflows" / workflow).read_text()
            self.assertIn("  workflow_dispatch:", content)
            self.assertNotIn("  push:", content)
            self.assertNotIn("  release:\n", content)
            self.assertIn("run: sh scripts/verify-release-tag.sh", content)
            self.assertIn("needs: eligibility", content)
            self.assertIn("if: github.run_attempt != 1", content)
        release = (ROOT / ".github/workflows/release.yml").read_text()
        self.assertIn("--release-notes ${{ runner.temp }}/release-notes.md", release)
        self.assertIn('changelog-section.sh --link-base "$base" --unwrap', release)
        publish = (ROOT / ".github/workflows/publish.yml").read_text()
        self.assertIn("--license Apache-2.0", publish)
        self.assertIn("--trusted-publishing always", publish)

    def test_ci_identity_and_non_cancelling_release_proof(self):
        ci = (ROOT / ".github/workflows/ci.yml").read_text()
        self.assertIn("format('CI release {0}', inputs.sha)", ci)
        self.assertIn("format('CI-release-{0}', inputs.sha)", ci)
        self.assertIn("cancel-in-progress: ${{ github.event_name != 'workflow_dispatch' }}", ci)
        for name in ["Linux (check-ci)", "macOS (build & test)"]:
            self.assertIn("name: " + name, ci)
        self.assertIn("run: just check-ci", ci)

    def test_agent_briefing_size_budget(self):
        data = (ROOT / "AGENTS.md").read_bytes()
        self.assertLessEqual(len(data), 12 * 1024)
        self.assertLessEqual(len(data.splitlines()), 150)


if __name__ == "__main__":
    unittest.main()
