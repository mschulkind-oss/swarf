# Release process

Release announcements come from `CHANGELOG.md`, not commit subjects. Tags are
immutable because Go proxies and package consumers retain their original trees.
No release was created when this process was added.

## Prepare, then request

1. Review the changes since the last tag against current behavior. Keep only
   user-visible changes in `[Unreleased]`.
2. Choose the next SemVer version and real release date. Rename that heading to
   `## [X.Y.Z] - YYYY-MM-DD`, commit, and merge through the normal process.
3. Run `just done` and inspect hosted Linux/macOS CI. On a clean `main` whose
   HEAD equals `origin/main`, an authorized maintainer runs `just release`.

The local command takes no arguments. It checks notes, a dated version, clean
state, the branch, remote HEAD, and absence of the tag. It dispatches
`release-request.yml` on main with the full frozen SHA. It never creates a tag.
The current changelog deliberately has no dated version: choosing a version/date
is release preparation, not a side effect of installing this gate.

## Pre-tag capability boundary

- **Eligibility:** trusted workflow code from main validates inputs, ancestry,
  tag absence, and exact-commit CI proof. Its token has read-only contents and
  Actions dispatch permission, not tag/release permission.
- **Prepare target:** checks out the frozen SHA with no persisted credentials.
  It validates that the newest dated notes name the requested version and builds
  the target. This job has only read-only repository permission.
- **Tag and dispatch:** checks out trusted main, never the target, with write
  permission. It refuses run attempts other than 1, rechecks ancestry and exact
  CI proof, refuses an existing tag, creates an annotated `vX.Y.Z` directly at
  the frozen SHA, and dispatches `release.yml` on main. No branch is updated and
  no synthetic artifact commit replaces the tested SHA.

The [gate helper](../../tools/release-gate/README.md) verifies workflow identity,
repository, main, exact SHA, latest run/attempt, and required successful Linux and
macOS jobs. A SHA-specific CI dispatch has a non-canceling concurrency group so
new pushes do not cancel release verification. Missing proof can trigger one CI
dispatch. Failed CI is never retried automatically, and unrelated green runs
cannot satisfy the gate.

## Publication boundary

`release.yml` and `publish.yml` accept explicit dispatches, not tag-push or
release events that `GITHUB_TOKEN` does not propagate. Each starts with trusted
main code that validates the annotated tag, requested SHA, ancestry, notes, and
exact CI proof. Publication jobs depend on that check and refuse reruns.

GoReleaser builds the tag and uses the extracted changelog section as its release
body. Relative links become tag-pinned URLs. After artifacts and the Homebrew
formula finish, the workflow explicitly dispatches PyPI. Wheels build at the tag
without publication credentials, advertise Apache-2.0, and publish in the `pypi`
environment through required OIDC trusted publishing. Keep PyPI's registration
bound to the actual filename `publish.yml` and the environment.

Publishing necessarily executes the approved target's build configuration with
publication authority in the GoReleaser job. Maintainer review of the target and
protection of main remain required; this gate does not make malicious approved
source safe. No publication token is available to pre-tag target preparation.

## Failure and read-only diagnosis

Stop on a partial failure. Do not move/delete a tag, rerun a publication job, or
retry a failed request automatically. Existing tags are refused even when they
match; a new request is not an implicit resume.

```sh
git ls-remote origin 'refs/tags/vX.Y.Z' 'refs/tags/vX.Y.Z^{}'
gh run list --repo mschulkind-oss/swarf --workflow release-request.yml --limit 10
gh run view RUN_ID --repo mschulkind-oss/swarf --log-failed
gh release view vX.Y.Z --repo mschulkind-oss/swarf
gh run list --repo mschulkind-oss/swarf --workflow release.yml --limit 10
gh run list --repo mschulkind-oss/swarf --workflow publish.yml --limit 10
```

If no tag exists, fix the underlying problem and request the reviewed commit
again only after deciding whether a new request is safe. If a tag exists, compare
its peeled commit to the requested SHA and inspect uploaded assets, formula, and
PyPI state. An owner must decide what remains to publish before authorizing a
fresh explicit dispatch. There is no generic replay command that safely repairs
all partial states.

## Before the first hosted request

Independent review and a hosted CI run are still required. Confirm Actions token
permissions, protected-main policy, the tap secret's selected-repository grant,
and PyPI's trusted publisher. The offline fixtures do not prove those settings.
The extractor, version/refusal scripts, fake-API gate tests, and workflow wiring
checks run under `just check-ci`.
