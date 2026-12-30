# Swarf roadmap

Reconciled December 29, 2026 against the local implementation and existing tests.

Finish release verification before publishing, then address recovery risks before
expanding storage or interface commitments. This page orders work; linked sources
own its scope, evidence, and stopping conditions. Host-specific maintenance is
tracked separately and does not authorize product changes or data deletion.

## Next

1. [Finish release prerequisites and hosted verification](plans/repository-readiness.md)
   before the next release, because locally passing safeguards do not establish
   publisher permissions or successful Linux/macOS execution.

2. [Scope the remaining sync-recovery gaps](research/future-work.md#sync-safety-and-recovery)
   before adding convenience features, because replacement-machine recovery and
   peer retirement can affect the only surviving copy of a file. Investigate
   rclone self-recovery, safe peer retirement, and conflict assistance without
   weakening existing protections.

3. [Evaluate lightweight external-tool integration for large files](research/future-work.md#larger-files-and-store-maintenance)
   following the settled [workload decision](charter.md#OQ-S1), keeping large
   PDFs, renders, and assets (~1 GB+, outside Git history, indefinite live
   retention with configurable deleted-file cleanup) synced without reinventing
   a file-sync engine like Syncthing.

4. [Investigate verification performance](research/future-work.md#verification-performance)
   before weakening test budgets, because the latest local gate timed out under
   shared-runner pressure and a longer diagnostic run is not a normal-gate pass.

## Exploration

These candidates need scope and design before implementation; listing them is
not approval to build every historical proposal.

5. [Improve automation and diagnosis](research/future-work.md#automation-and-diagnosis)
   ahead of new integrations, because reliable first-run input handling and
   structured results make existing commands easier to operate. Keep
   [second-machine onboarding](research/future-work.md#second-machine-onboarding)
   within the existing pull/init model.

6. [Explore history, restoration, and search](research/future-work.md#history-recovery-and-search)
   after recovery safety, because inspecting saved material is useful only if
   restoration preserves current files and conflict safeguards.

7. [Evaluate additional distribution and update paths](research/future-work.md#distribution-and-updates)
   after validating existing channels, because each installer or updater adds a
   maintenance and daemon-lifecycle obligation.

8. [Investigate remaining agent-discovery failures](research/future-work.md#agent-facing-discovery)
   after improving the CLI, because framework-specific integration should solve
   a demonstrated gap without silently changing users' instruction files.

## Reference

- [Installation](../README.md#install): existing channels, not future packaging work.
- [Configuration and safeguards](CONFIGURATION.md): current storage and sync behavior.
- [Implementation verification](qa/repository-readiness.md): completed local safety
  and contributor checks; not an outstanding feature list.
