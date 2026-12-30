---
status: draft
next: "Scope and verify one candidate before proposing its design; no new feature direction is approved here."
---

# Future-work candidates

Rechecked against source on December 29, 2026. This page retains useful
unfinished ideas from the earlier roadmap. It is research, not an implementation
plan or a promise to ship every candidate. The [roadmap](../roadmap.md) owns their
relative order. The file-size and retention decision lives in the
[charter](../charter.md#OQ-S1).

Verification was local: command registration, implementations, and existing
regression tests were inspected. External package availability, hosted workflows,
and service behavior were not established by this reconciliation.

## Sync safety and recovery

Both transports already support multi-machine sync, conflict copies, scheduled
pulls, deletion safeguards, and reverse mirroring. The current behavior belongs
in [configuration](../CONFIGURATION.md#sync-safeguards) and the
[Git multi-machine guide](../GIT_MULTI_MACHINE.md), not a future-feature list.

The remaining candidates are:

- **Rclone reinstall recovery.** Git can seed an empty-history replacement store
  from its own machine branch. Rclone's peer merge skips its own subtree, even
  during resync. Investigate recovery without weakening the protection against
  two stores writing as the same machine. Existing behavior is visible in
  [pull](../../internal/pull/pull.go) and its
  [two-machine tests](../../test/integration/multimachine_test.go).
- **Peer retirement.** There is no public command to retire a machine's remote
  branch/subtree and its local peer cache and last-seen history reference.
  Retiring an old shared Git branch is already implemented; it is a different
  operation. A design needs explicit ownership and recovery rules before it
  permits remote deletion.
- **Conflict assistance.** Today users reconcile the original file and delete
  the conflict copy manually. A helper could show differences and select groups
  of changed lines for text, while preserving both versions of binary files.
  Keep the existing [conflict workflow](../../USAGE.md) usable without a helper.

Start with a reproducible recovery scenario and a proposed failure contract,
not new destructive commands. Existing sync safeguards must remain in force.

## Larger files and store maintenance

Streaming, atomic mirror copies are implemented; their guarantees and limits
are recorded in [QA](../qa/repository-readiness.md#mirror-safety-and-remaining-large-file-limits).
Moving the central store is also supported through
[the store location setting](../CONFIGURATION.md#store_dir).

The [workload decision](../charter.md#OQ-S1) is settled: target large PDFs,
rendered images, assets, and reference materials (~1 GB or more per file, not
VM images or terabyte-scale), retain live files indefinitely with configurable
cleanup for deleted files, and keep large file bytes outside Git history. Do not
build a custom file-sync engine or reinvent Syncthing — large-file support
must not overshadow the rest of Swarf. Evaluate lightweight integration with an
existing tool (such as Syncthing, an external rclone blob area, or
[Git Large File Storage](https://git-lfs.com/)) alongside streaming pull/merge,
configurable peer-cache placement, and provider-specific size limits. No
integration approach or migration has been selected yet.

Repacking is distinct from limiting history: retained large-file versions still
occupy storage. Any retirement of an old store must first identify the active
store, verify unique files and history, and preserve a recovery path. Creating
an empty replacement under old manifests is not a safe relocation strategy.
Machine-specific maintenance remains an operational task, not a new product
feature or permission to delete data.

## Verification performance

A local docs-only verification on December 29 passed lint and unit tests, but
integration tests exceeded Go's default ten-minute suite deadline. The timeout
snapshot was in an ordinary file write; several other packages were also much
slower than the previous passing run. A subsequent sample showed heavy
machine-wide CPU waiting and elevated I/O pressure. This points to shared-runner
contention, but precise attribution still needs measurement.

The unchanged race-enabled integration suite subsequently passed in 375.545
seconds with a thirty-minute diagnostic deadline, with no assertion failures.
That confirms the tests can finish; it does not erase the failed normal gate
or establish a stable duration budget.

Investigate scheduling, filesystem costs, and meaningful test-duration budgets
before changing the permanent gate. Do not remove coverage or declare a CI
regression from these environment-sensitive runs.

## Automation and diagnosis

The [public command tree](../../main.go) has no JSON mode for doctor/status,
no file-list command, and no backend/remote/service-choice flags for first-run
init. [Setup](../../internal/setup/setup.go) still reads stdin directly; complete
first-run automation and reliable missing-input refusal need work. Reusing an
existing configuration in a script does not satisfy that contract.

Scope these candidates before adding flags:

- Backend and remote selection without prompts, explicit install/no-install
  service choices, and clean refusal when input is unavailable.
- Stable structured results and exit codes for diagnosis and status; decide
  whether file listing is a separate command before adding its JSON mode.
- Diagnostics for stale watched-project state and running-versus-installed
  version mismatches. Existing PID checks and broken-service-path guidance
  cover narrower cases; they do not provide those comparisons or restarts.

Doctor is read-only by default. Explicit project repair already exists through
`doctor --fix`; init owns setup. The old universal interactive fix-it proposal
and the claim that every mutating command runs doctor contradict that boundary
and are not carried forward as requirements.

## Second-machine onboarding

`pull` already bootstraps a store from configured peers and reports projects
that are not registered locally; init materializes a registered project. There
is no separate clone command. Pull still needs global configuration first.

The remaining exploration is configuration onboarding: accepting a remote and
backend without prior configuration, how conflicting existing settings are
handled, and whether any configuration can safely travel with a store. Do not
assume credentials or machine-local settings belong in shared history. An
optional offer to initialize matching local projects also needs a defined scope.
Investigate these through the existing pull/init flow rather than resurrecting
an obsolete clone interface.

The rclone remote picker, default directory, and no-remotes guidance already
exist. Remaining usability work includes headless authentication guidance and
surfacing appropriate provider permissions during setup. Reduced Google Drive
scope advice is already documented; verify its suitability before adding it to
an interactive recommendation.

## History, recovery, and search

Git already retains store history and supports manual recovery. What is missing
is a Swarf-level interface for browsing and restoring it.

Retain these design alternatives:

- A log/history command scoped to a project or file, with a useful choice of
  summaries, changed paths, or differences.
- Restoration from a selected revision, with an unambiguous distinction between
  recovering historical content and restoring a missing project link.
- Per-project commits versus store-wide commits, and richer messages that name
  projects/files instead of only a changed-file count. Neither granularity nor
  message format has been selected.
- Cross-project content search over registered projects. Searching the central
  store is a plausible implementation, not an existing public search command.

Recovery must preserve the current conflict and deletion protections. Choose a
small user workflow before combining history, restore, and search into a design.

## Distribution and updates

Homebrew, PyPI, Go installation, and source builds are already documented in the
[installation guide](../../README.md#install); release automation already builds
Linux/macOS archives. Remaining hosted publication prerequisites belong to the
[release plan](../plans/repository-readiness.md), not a second packaging backlog.
Ephemeral installation locations are already diagnosed and blocked for service
installation; automatic binary copying is not an established requirement.

Unselected distribution candidates are:

- A Nix package, either source-built or based on published archives. A flake,
  a package-set contribution, and a container image are different deliverables;
  static release archives alone do not supply them. Inspect the consumer's
  needs before choosing among them or host-binary mounting.
- A standalone shell installer and an Arch User Repository package, including
  their maintenance and update mechanisms. The earlier installer URL was a
  proposal, not evidence of a deployed endpoint.
- Self-update versus release notifications versus relying on each package
  manager. Binary replacement and daemon restart behavior must be designed
  before selecting self-update. Existing installations must not depend on a
  temporary virtual environment disappearing beneath the service.

No new channel priority or update mechanism is approved here. Recheck external
package status and provider constraints before implementation; repository-local
absence does not establish that an external package is unavailable.

## Agent-facing discovery

Help and embedded docs already explain the private directory and swept links.
There is no framework-specific setup command or project convention file that
implements the earlier discovery proposals. Managed Git-exclude comments are
present but do not provide the proposed explanatory agent instructions.

The unselected alternatives are a project convention file, explanatory exclude
comments, an explicit agent-setup command, optional editor/framework integration,
or Git wrappers/hooks. Automatic injection into users' instruction files is
another historical proposal, not permission to change their content. A design
must establish consent and ownership before adding any injection or hooks.

Start by testing which discovery failure remains despite current help/docs.
Keep Swarf useful without any particular editor or agent runtime, as the
[charter's boundaries](../charter.md#what-stays-out) require.
