# Operating principles

These local constraints summarize existing documentation and tests. They do not
introduce new product priorities. General trade-off rules still need maintainer
elicitation; no external doctrine is claimed as adopted by this reconstruction.

| Constraint | Sharp test | Enforced by |
| --- | --- | --- |
| Keep source and personal storage separate. | Can a swept path already tracked by source Git be accepted? It must be refused. | Sweep checks and `internal/link` tests. |
| Preserve divergent versions. | Do conflicting peer edits leave both versions recoverable? | Pull sidecar tests and [sync safeguards](CONFIGURATION.md#sync-safeguards). |
| Delete only files whose synchronization was recorded. | Does a first mirror pass erase an unseen file? It must not. | Manifest-aware mirror tests and [hardening plan](SYNC_HARDENING.md). |
| Serialize local sync operations. | Can push, pull, and a daemon cycle mutate the store together? | Sync-lock tests in unit and integration suites. |
| Publish one immutable, tested commit. | Can a newer branch tip or an older green run stand in for the requested SHA? It must not. | `tools/release-gate`, release-script fixtures, and [release process](reference/release-process.md). |

A release claim needs observable user behavior and a check against the current
tree. A test that was not run is not a pass. CI and local QA reports must name
unverified environments and partial failures rather than rounding them away.

## Standing implementation constraints

- Integration tests build the CLI at runtime, so they run uncached even when
  package-level tests can use Go's cache.
- `clean` removes project build output only. It must not clear shared Go caches.
- Host installation and deployment refuse a jail, where changing an active host
  service would cross the build boundary.

These are enforced by the Justfile. Source protection and multi-machine sync
rules predate this document; the exact-commit release boundary is implemented
with this documentation update.
