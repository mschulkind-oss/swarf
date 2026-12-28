# Repository readiness QA

Verified locally on December 28, 2026. Shared Go caches were preserved; scratch
stayed inside the checkout. No tag, release, push, or PR merge was performed.

## Final integrated gate

The combined implementation passed the contributor gate:

```sh
GOTMPDIR="$PWD/.scratch" just format
GOTMPDIR="$PWD/.scratch" just done
```

The gate ran vet, staticcheck, tracked Go formatting checks, 78 changelog
extraction cases, 14 offline release/workflow tests, and race-enabled Go tests.
Integration tests ran uncached and passed in 144.862 seconds after the offline
release fixtures moved to Go. Unit-test caching remained enabled. The final
status output was empty. No broad Git-config overrides were needed for this
successful run.

Additional checks passed:

- Build and Actionlint 1.7.12 across all workflows. Shellcheck integration was
  disabled; offline fixtures exercised the release scripts.
- Release-helper race tests and five Goldfish level-1 CLI checks, including
  help on stdout, examples, unknown-input refusal, and no help side effects.
- A release-helper fuzz smoke run exceeded 11,000 executions. The recipe now
  caps workers at two; this is not exhaustive fuzz evidence.
- Vantage 0.14.0 document checks and planning-index generation. The large-file
  workload question is saved in the [charter](../charter.md#OQ-S1) and routed by
  the [roadmap](../roadmap.md).
- Contributor TOML validation: 44 checks passed, 20 host/ambient warnings,
  and 8 skipped. No image build or host-service approval was performed.

## Mirror safety and remaining large-file limits

Forward and reverse mirror copies now stream contents into a temporary file
beside the resolved destination. Replacement occurs after copying and closing
both files successfully. Read, write, close, or rename failures retain the old
destination and clean up the temporary file. Existing copy-permission behavior
is retained; this does not promise source modification-time preservation or
power-loss durability.

Regression tests cover binary and larger files, partial-copy failures,
destination symlinks, symlink cycles, dangling destinations, and symlink targets
that combine another symlink with a parent-directory reference. Two-machine
binary-conflict tests cover both transports. The mirror race suite passed.

Independent review found a serious initial symlink-resolution defect that
could replace an unrelated file. Its exact reproduction failed before repair,
passed afterward, and passed focused independent re-review. Release safeguards
also passed independent review with no blocking findings.

This improves the mirror stage only. Pull still buffers whole files; both
transports keep contents in Git history; moving the store does not relocate
peer caches. There is no new end-to-end large-file size guarantee.

## Test-helper timing

Replacing three external basename calls with shell filename expansion removed
process launches from repeated fake-rclone directory walks. Direct helper
regressions preserve hidden names, names with spaces, nested binary data, and
file-versus-directory conflict failures.

A single paired local stable-sync test measured 19.37 seconds before and
8.40 seconds afterward. Host load varied substantially in other runs. These
measurements do not establish a GitHub CI median or an external audit pass.

## Failures found and repaired

- Staticcheck exposed an intentional synchronization section, an unused daemon
  helper, and an unused test assignment. A deferred unlock retained shutdown
  waiting; the unused code was removed. Drain regression tests passed with race
  detection.
- The first integrated gate failed because negative fixtures under the checkout
  discovered ancestor Git/Swarf projects. Test-only discovery isolation now
  prevents that contamination and restores state afterward. Its regression test
  creates real ancestor projects and verifies restoration. Production discovery
  behavior was not changed.
- The remote-URL unit test failed under ambient URL rewriting. Only that test now
  isolates Git configuration; production transport configuration is unchanged.
- Goldfish rejected help on stderr and missing examples in the new release
  helper. Regression tests now require successful help on stdout. Existing help
  assertions were updated, and the final gate passed.
- Vantage found two unlinked contributor-file references; both were corrected.
- The portfolio stack check flagged the newly introduced Python test suite.
  All 14 cases were ported to Go, preserving their assertions. The Python
  baseline and Go translation each passed all 14 cases before deletion of the
  Python test file. Python still validates release dates and versions in the
  unchanged release-version script.

## Hosted and owner follow-up

Linux/macOS Actions, PyPI publishing, Homebrew updates, coverage, and mutation
testing were not run here. Existing checkout/setup-go versions were preserved
pending their separate PR approvals.

An independent portfolio audit confirmed the core repository hygiene checks
pass and measured release readiness at 7/9. The remaining two release checks
require an owner-approved dated changelog entry and successful version selection
from it. No version, release date, or historical notes were invented to make
those checks pass. A subsequent independent audit against the Go test
translation confirmed the stack check passes. Hosted CI timing and the host-side
requirements below remain outstanding.

Live legacy jail migration, maintainer access and metadata, branch protection,
portfolio license-list inclusion, tap-token access, PyPI trusted publishing,
and history/secret auditing remain unverified. See the
[release prerequisite plan](../plans/repository-readiness.md). Supported file
sizes and retention await the [workload decision](../charter.md#OQ-S1).
