# Changelog

User-visible changes are recorded here, newest first, following
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

You can share a git-backed store across machines without pushing to a shared
branch. Each machine publishes its own branch, and `swarf pull` brings in changes
from peers. Read the [migration guide](docs/GIT_MULTI_MACHINE.md) before upgrading
machines that share a remote.

### Added

You can move the central store with `[sync] store_dir` and remove a swept file
from both the project and store with `swarf unlink --rm`.

### Changed

`swarf pull` replaces the removed `swarf clone` command for bootstrapping a store.

### Fixed

Mirror copies stream file contents instead of loading entire files into memory.
If a read, write, or close fails, the previous destination remains intact.
Destination symlinks retain their filesystem meaning, including targets that
combine symlinks with parent-directory references. Pull still buffers files,
and both transports retain content in Git history; this is not a promise of
bounded memory or history for the entire sync process.

If a project's files disappear, a delete hold keeps a large deletion from
propagating until you restore the files or confirm with `swarf push --allow-deletes`.
Pulling preserves local edits saved before the daemon copies them to the store.
See [sync safeguards](docs/CONFIGURATION.md#sync-safeguards) for recovery commands.
