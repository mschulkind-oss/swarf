# Swarf Roadmap

## Current sequencing

1. Finish repository hygiene and the exact-commit release boundary before the
   next release. See the [audit and plan](plans/repository-readiness.md).
2. Keep multi-machine behavior safe on both transports. Both already support
   cross-machine sync; adding that capability is not future work.
3. Improve large-file handling in finite steps. Stream and atomically replace
   mirror copies, with binary preservation and failed-copy tests. This improves
   the mirror only: pull still buffers whole blobs, every transport retains
   content in Git history, and `store_dir` does not relocate peer caches.
4. Before promising large-file support, obtain owner decisions on target sizes,
   acceptable memory/disk use, and retention. A separate blob store or Git LFS
   would require a storage design and migration, not a transport switch.

Large-file acceptance for the mirror step: preserve binary bytes, mode and
modification time; retain the previous destination if copying fails; add
uncached two-machine binary regression coverage. Remaining work: bounded-memory
pull/merge, history-growth policy, peer-cache placement, and provider limits.
The historical exploration below is retained, including unresolved questions.


## Distribution & Installation

Swarf is a Go binary but currently distributed via PyPI. This creates friction:
users need Python, then need to understand pip vs pipx vs uvx, and most install
paths break the daemon (see user-stories.md). We need multiple distribution
channels, prioritized by reach and daemon-safety.

### Now

1. **PyPI (current)** — widest reach for the AI tooling audience. Works today
   but the daemon problem is real: `pip install` into a venv gives a binary
   that disappears. `pipx install` and `uv tool install` work but require
   users to know about those tools. Short-term fix: `daemon install` should
   detect ephemeral binary paths and warn/copy.

2. **Nix package** — near-term priority for jail/container support. A flake
   or nixpkgs package lets jail configs add swarf to their package list.
   Updates via flake lock or nixpkgs channel.

3. **Homebrew tap** — `brew tap mschulkind-oss/tap && brew install swarf`.
   Covers macOS and Linux homebrew users. Updates via `brew upgrade`.
   Source-build formula in the tap repo, auto-updated by the release workflow.

### Later

4. **Shell installer** — `curl -fsSL https://swarf.dev/install.sh | sh`.
   Downloads the correct platform binary from GitHub releases to
   `~/.local/bin/swarf`. No Python needed. **Update story:** user re-runs
   the installer to update, or we add `swarf self-update` that pulls the
   latest release.

5. **AUR (Arch User Repository)** — `yay -S swarf` or `paru -S swarf`.
   Arch users expect this. A PKGBUILD that pulls the GitHub release binary
   is simple to maintain. Updates when the PKGBUILD version is bumped
   (can be automated with a GitHub Action that submits to AUR on release).

6. **go install** — `go install github.com/mschulkind-oss/swarf@latest`.
   Free, no maintenance, but only for people with Go installed. Good for
   contributors, not end users.

### Update problem

Every channel except brew and nix/AUR leaves updates to the user. Options:

- **`swarf self-update`** — checks GitHub releases, downloads the new binary,
  replaces itself. Simple, works everywhere. Risk: replacing a running binary
  (fine on Linux, tricky on Windows). This is probably the right answer for
  the shell installer path.
- **Release notification** — `swarf doctor` or `swarf status` could check for
  newer versions and print a hint. Low-friction, no auto-mutation.
- **Per-channel native updates** — brew upgrade, nix flake update, AUR
  helpers. No extra work from us, but only covers those channels.

### Container / jail distribution

The primary use case: a jail config lists swarf as a package and it's
available at `/usr/bin/swarf` on startup. This requires either:

- A Nix package (jail uses Nix for package management)
- A static binary baked into the container image
- A bind-mount of the host binary into the container

Nix is the right short-term answer since yolo jails already use nixpkgs.
The package should build from source (Go is well-supported in Nix) or
fetch the release binary.

---

## Planned Features

### Doctor as the Universal Fix-It

Doctor is the central mechanism for noticing and fixing problems. Today it
handles:

- ✓ Missing symlinks → re-created
- ✓ Absolute symlinks → converted to relative
- ✓ Missing system service → offers to install (systemd or launchd)
- ✓ Ephemeral binary location → warns, blocks service install

Init and clone both run doctor as their final step. The pattern is:
**every command that changes state finishes with doctor** so the user
always ends in a healthy state.

Future doctor checks to add:
- Missing global config → offer to create (prompts for backend/remote)
- Missing store → offer to create or clone
- Stale daemon (running but not watching current project) → restart
- Version mismatch (service binary vs current binary) → offer to reinstall
- Missing gitignore entries → add them (already partially done)

**`swarf init` and `swarf doctor` share the same engine** but have one
key difference: init creates `swarf/` in the current directory if it
doesn't exist yet, doctor does not. Both fix system-level issues
(global config, store, service) interactively.

If you have a halfway-done install and come back later, `swarf doctor`
picks up where you left off for system setup. To actually set up a
new project, use `swarf init` — that's the only command that creates
the local `swarf/` directory.

---

### Smarter Clone (Second-Machine Setup)

`swarf clone` today requires global config to already exist (with the remote
URL). On a brand-new machine, this creates a chicken-and-egg problem: you need
the config to clone, but the config is what you're trying to restore.

**Desired flow:**
1. `swarf clone <remote-url>` — accepts the remote URL as an argument (no
   prior config needed). Clones the store, writes global config from it.
2. Doctor runs and notices/fixes everything else (service, etc.).
3. Lists projects found in the store with instructions to `swarf init` each.
4. Optionally: if the user is in a project directory that matches a store
   entry, offer to run init immediately.

**Open questions:**
- Should clone accept rclone remotes too? (`swarf clone gdrive:swarf-store`)
  If so, how does it know the backend without a config file?
- Should the store contain a copy of the global config so clone can restore
  it? That would make the second-machine experience truly one command.
- If the user has an existing config (different remote), should clone warn
  or refuse?

---

### Git-Backed Rclone (Done)

The store is always a local git repo. The rclone backend syncs the entire
store directory to the remote — both working files and `.git/`. This means:

- **Files are browseable.** Open Google Drive and see your projects organized
  by name, with all your docs and notes right there. No opaque blob storage.
- **Full history.** The `.git/` directory is on the remote too, so `swarf clone`
  on a new machine gets the complete commit log.
- **One codepath.** Both backends commit locally the same way. The only
  difference is transport: `git push` vs `rclone sync`.

**API cost:** Each commit creates a few loose git objects. At Google Drive's
3 writes/sec limit, a typical sync (3-7 new objects + working file changes)
takes a few seconds. `git gc --auto` handles repacking when needed.

---

### Non-Interactive Mode (Agent & Script Support)

All prompts in init (and clone) need flag equivalents so agents and scripts
can drive swarf without stdin.

**Flags needed:**
- `swarf init --backend git --remote URL` — skip config prompt
- `swarf init --install-service` / `--no-install-service` — skip daemon prompt
- Combined: `swarf init --backend git --remote URL --install-service`

**Also needed:**
- `swarf clone <remote-url>` accepting the URL as a positional argument
  (see Smarter Clone above)
- All commands should exit cleanly when stdin is not a TTY and required
  input is missing (error with usage hint, not a hung prompt)

---

### Machine-Readable Output

Agents parse JSON, not prose. Key commands need `--json` flags:

- `swarf doctor --json` — array of check objects with name, ok, msg
- `swarf status --json` — daemon health, project list, sync state
- `swarf list --json` — all files across all projects with paths and types

This also enables tooling integrations (editor plugins, CI checks).

---

### Rclone Init UX (Mostly Done)

The init flow now handles rclone well:

- ✓ Detection of available rclone remotes (from `rclone listremotes`)
- ✓ Numbered remote picker instead of freeform prompt
- ✓ Default directory path (`swarf-store`) shown in brackets, accepted on Enter
- ✓ Guidance when no remotes exist ("run `rclone config` first, then re-run")

Still needed:
- `drive.file` scope recommendation for Google Drive surfaced during init
- Headless environment detection with link to rclone docs

---

### Cross-Project Search

`swarf search "auth middleware"` that searches across all registered
projects' swarf content. The store has everything in one git repo — this
is essentially a `git grep` on the store.

Useful for long-running agents that accumulate context across many projects
and want to find prior research, decisions, or patterns from other repos.

---

### Remote Pull-Down (Multi-Peer — Done)

Swarf now supports multi-machine sync with a conflict-safe per-machine
layout for both backends:

- Each machine pushes exclusively to its own place on the remote: the
  subtree `<remote>/machines/<machine_id>/` with rclone, the *machine
  branch* (the branch `machines/<machine_id>`, which only that machine
  pushes) with git.
- `swarf pull` fetches every other machine's subtree or branch, applies
  the file changes it made since the last pull, and falls back to a
  keep-both sidecar strategy (`<path>.conflict.<peer>.<timestamp>`) when
  both sides changed a file.
- Histories never lose commits; working-tree conflicts are visible as
  files in the store for manual reconciliation.

Addressed by [Sync Hardening](SYNC_HARDENING.md):

- ~~**Automatic pull.**~~ Done: `[sync] pull_interval` (for example
  `"10m"`) makes the daemon pull on that interval, with either backend.
  Off by default.
- ~~**Reverse-mirror to projects.**~~ Done: `swarf pull` ends by copying
  the store back into each project's `swarf/`, deleting a project file
  only when swarf synced it before and the store no longer has it.
- **Safety.** A delete hold stops a wiped project from pruning the
  store (`swarf push --allow-deletes` confirms), `swarf pull --resync`
  recovers a store that already lost files, an owner token stops two
  machines sharing a `machine_id` from overwriting each other
  (`swarf push --take-over` for a real replacement), and a sync lock
  keeps push, pull, and the daemon from running at once. These terms
  are defined in [Configuration → Sync safeguards](CONFIGURATION.md#sync-safeguards).

Still open:

- **Smarter conflict UX.** Today's keep-both sidecar is safe but
  coarse-grained. A `swarf resolve` helper that shows a unified diff
  and lets you pick hunks would be nicer for long files.
- **Peer pruning.** When you stop using a machine, its folder (rclone)
  or machine branch (git) lingers on the remote forever.
  `swarf peers rm <id>` would delete it and drop the local peer cache
  and last-seen ref.
- **Reinstall recovery for rclone.** A reinstalled git machine's first
  pull starts its store from its own machine branch; an rclone machine
  never pulls its own subtree back.

**Git backend:** done in [Git Multi-Machine](GIT_MULTI_MACHINE.md). Each
machine pushes to its own machine branch, `swarf pull` merges every other
machine's branch with the same per-peer code as rclone, and the old
shared branch (a *legacy branch*: any branch not under `machines/`) is
folded into the store and removed from the remote, or replaced with a
*tombstone* commit (holding only `SWARF-BRANCHES.md`) where the remote
refuses the delete. The remote is an archive, not something to browse.
Every machine sharing a remote must run the new swarf.

---

### History Browsing and Recovery

The central store is a git repo with auto-commits, so file history exists
but is completely opaque to the user today.

**Problem:** There's no way to browse what changed, when, or recover a
previous version of a file. The git log is there, but the commit messages
are auto-generated and the store path (`~/.local/share/swarf/`) is not
something users think about.

**Open questions:**

- **Granularity.** Each daemon sync creates one commit covering all projects.
  Should we commit per-project instead, so history is cleaner?
- **Interface.** CLI subcommand (`swarf history`, `swarf restore`)? Or just
  document how to use `git log` / `git show` in the store?
- **What to show.** Flat file list with timestamps? Diff view? Just the
  commit log?
- **Recovery UX.** `swarf restore AGENTS.md` could mean "restore from store"
  (re-link) or "restore a previous version" (git checkout from history).
  Need to disambiguate.

**Possible approach:**

1. `swarf log [file]` — shows history for a file (or all files in the
   current project). Translates project-relative paths to store paths,
   runs `git log --oneline` under the hood.
2. `swarf restore <file> [--at <ref>]` — restores a file from history.
   Without `--at`, restores the latest version from the store (useful after
   accidental deletion). With `--at`, checks out a specific revision.
3. Per-project commits in the store for cleaner history.
4. Better auto-commit messages: include project name and changed file list.

---

### Agent Awareness

Agents that arrive after swarf is set up don't know about it. They see files
in `swarf/` and try to `git add` them, getting gitignore errors they don't
understand. They don't know that symlinks in the project root point into
`swarf/.links/`, or that swarf files are synced separately from git.

**The core problem:** swarf is invisible by design — that's the feature. But
invisibility means agents have no way to discover the convention unless
something explicitly tells them.

**Why it's hard:**

- Agents arrive long after `swarf init` ran. They have no memory of setup.
- AGENTS.md or CLAUDE.md could contain swarf documentation, but:
  - Who puts it there? The user has to remember.
  - If AGENTS.md is itself swept into swarf, the symlink exists but the
    agent may not read it before trying to operate on it.
  - Different agent frameworks read different files (.copilot/, .cursor/, etc.)
- The `.git/info/exclude` mechanism is silent — `git add` just fails with
  a confusing error, no hint about why or what to do instead.

**Possible approaches:**

1. **Auto-inject agent hints.** When swarf sweeps AGENTS.md (or similar),
   append a short block explaining swarf conventions. Problem: modifying
   user content is presumptuous.

2. **Convention file.** `swarf init` creates a small `.swarf-info` or
   `swarf/README.md` that agents can discover. Agents that see `swarf/`
   in the tree can read this file to understand the setup. Doesn't help
   if the agent never looks.

3. **Git wrapper or hook.** A `pre-commit` or custom git alias that
   intercepts `git add swarf/...` and prints a helpful message explaining
   that these files are managed by swarf. Invasive, but directly addresses
   the failure mode.

4. **Gitignore comment hints.** Add a comment in `.git/info/exclude`
   above the swarf entries explaining the setup. Agents that read
   gitignore files would see this. Fragile — most don't.

5. **Agent framework integrations.** Provide swarf-aware plugins or
   MCP tools that agents can use to interact with swarf properly.
   Requires per-framework work.

6. **`swarf agent-setup`** command that generates the right config file
   for a given agent framework (Copilot, Cursor, Claude Code, etc.)
   with swarf-aware instructions baked in. User runs it once per project.

No clear winner yet. The fundamental tension is between swarf's invisibility
(don't pollute the repo) and agents' need for discoverability (need to know
what's there). Solution probably involves multiple approaches — a convention
file for discovery, plus framework-specific integrations for the major agents.
