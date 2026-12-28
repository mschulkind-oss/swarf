# Repository readiness QA

Local verification uses the existing shared Go caches and workspace `.scratch/`
for scratch. No tag, release, external ticket write, push, or hook bypass was
performed. Existing checkout/setup-go action versions were preserved.

## Passed

- `just format`, `go mod tidy` (no module changes), `just lint-ci`: vet,
  staticcheck, tracked Go formatting, 78 changelog extraction cases, and 14
  offline release-script/workflow/briefing-size tests.
- `go test -race ./tools/release-gate`: exact-SHA proof, pagination, API failures,
  job/run identity, cancellation, bounded dispatch, and invalid CLI input.
- `just fuzz 1s`: more than 11,000 CLI-input executions; the recipe now explicitly
  caps fuzz workers at two. This is a smoke run, not exhaustive fuzz evidence.
- `just build` and Actionlint 1.7.12 across all workflow YAML (shellcheck
  integration disabled; the shell scripts are exercised by their offline tests).
- `yolo check --no-build`: contributor TOML parsed and merged semantically;
  44 checks passed, 20 host/ambient warnings, 8 skipped. No image build or host
  service approval was performed; shared caches were not pruned.
- Race-enabled package tests outside integration passed except the ambient
  Git URL rewrite case noted below. Re-running `internal/gitexec` with
  `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1` passed.
- Targeted integration tests `TestE2EInitNotGitRepo` and `TestE2EDocs` passed with
  isolated fixture Git configuration and workspace scratch. The non-Git case
  failed before its ceiling fix when placed under an actual Git parent, then
  passed with `GIT_CEILING_DIRECTORIES` set to that parent. This makes the test
  independent of the checkout/TMPDIR ancestry. Debouncer Drain blocking and
  never-starts-callback regression tests passed under the race detector.

## Failures, omissions, and handoff

The first staticcheck run found an intentional empty synchronization section,
an unused daemon helper, and an unused integration-test assignment. The
supervisor approved a behavior-preserving deferred unlock, removal of the
unreferenced helper, and assignment cleanup; the final lint run passed.

The ambient package test `internal/gitexec.TestRemoteURL` failed because the jail
rewrites HTTPS Git URLs to its broker scheme. Its isolated-config rerun passed;
production configuration was not changed. Git config isolation applied only to
tests, never commits or hooks.

The parent is running the integrated full gate after combining the separately
owned mirror/symlink changes. This worker did not repeat the full integration
suite on its older snapshot, per supervisor direction. `just check`/`just done`
end-to-end acceptance is pending that integrated run. No hosted macOS/Actions,
PyPI, Homebrew update, release dispatch, coverage, or mutation run was performed.
No hosted CI speed baseline is claimed.

Host audit follow-up: live legacy jail config migration, maintainer access and
metadata, branch protection, portfolio license-list inclusion, tap token grant,
PyPI trusted publisher, and an independent history/secret audit remain
unverified. Owner size/retention decisions remain open in the charter/roadmap.
