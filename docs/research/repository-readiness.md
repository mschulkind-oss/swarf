# Repository readiness research

Scope: public Go CLI build, contributor hygiene, CI, and release publication.
The existing README, configuration guide, hardening plan, and Git multi-machine
plan are the evidence for the reconstructed foundation documents. Unsettled
intent is named, not filled in from code.

## Findings

- Canonical Apache-2.0 license, README installation instructions, releases through
  v0.4.0, Go module, and GitHub Actions already exist.
- The old gate used vet and non-race tests. It lacked staticcheck, a CI recipe,
  formatting, setup/done, coverage/fuzz/mutation entrypoints, and release dispatch.
- Dependabot incorrectly watched pip rather than Go modules. Python wheel
  metadata advertised MIT despite the repository's Apache-2.0 license.
- Release publication ran from tag pushes and PyPI ran from release events.
  Those events cannot be relied on when a workflow uses GITHUB_TOKEN to tag or
  publish. Neither path established exact-commit CI proof before tagging.
- There was no changelog. Unreleased notes are verified against the existing
  README and configuration/migration guides; no historical announcements or
  release date/version are invented.
- The available Apache-2.0 flapboard reference supplies a repository-neutral Go
  release gate and a mature shell extractor with offline fixtures. Swarf needs
  no web bundle or tag-only synthetic commit, so its tag points directly at the
  tested SHA. The fixed Linux/macOS job names are kept aligned with the gate.

## Boundaries and unverified evidence

This change does not change remote metadata, collaborator access, branch
protection, secrets, package registry settings, tags, releases, or public history.
No remote writes were authorized for execution. Confirm the maintainer's
portfolio license coverage, tap secret selection/sync, and PyPI trusted publisher
before publishing. This is not a forensic history/secret clearance.

The worktree had no tracked jail config; a generic TOML file is added. The live
workspace still has an ignored legacy JSONC config outside this worktree. Its
migration and approval require coordination with the host, not a tracked-file
rename here. The contributor TOML contains no machine paths or broker grants.

Large-file research found both transports already support multiple machines.
Every transport retains file bytes in Git history, pull buffers complete blobs,
and `store_dir` does not move peer caches. Streaming mirror copies are a separate
implementation unit; see the roadmap before claiming end-to-end large-file support.
