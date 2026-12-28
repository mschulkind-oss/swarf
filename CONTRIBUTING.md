# Contributing

Install the tools in [`mise.toml`](mise.toml) with `mise install`, or use the generic
[`yolo-jail.toml`](yolo-jail.toml) contributor environment. Put machine-specific jail settings in
`yolo-jail.local.toml`, which is ignored. Git and rclone are needed for transport
and integration coverage; Python 3 validates release dates and versions in
[`release-version.sh`](scripts/release-version.sh). Go tests cover the offline
release scripts and workflow wiring.

```sh
just setup
just build
just check
just done
```

`check` formats the Go tree; `check-ci` and `done` check formatting without
changing it. Both gates run vet, staticcheck, release-script fixtures, and
race-enabled Go tests. Integration tests always run uncached because they build
the CLI dynamically. Tests use `.scratch/` for temporary files and preserve the
shared Go build and module caches.

Use `just coverage` for a coverage report and `just fuzz` for a short release-CLI
input fuzz run. `just mutate` is an opt-in external mutation runner, not a
required gate. It can be slower and is not evidence of a pass unless run.

Start with the [charter](docs/charter.md) and [roadmap](docs/roadmap.md). Keep
user-visible unreleased changes in [the changelog](CHANGELOG.md); write release
notes before tagging. See the [release process](docs/reference/release-process.md).

Builds stay local. `just install` replaces `~/.local/bin/swarf` on the host and
`just deploy` also reinstalls/restarts the daemon service. Neither runs in a jail.
