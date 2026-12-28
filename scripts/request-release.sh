#!/bin/sh
# The local entrypoint only dispatches; it never tags or publishes.
set -eu
if [ -n "${1:-}" ] || [ "$#" -gt 1 ]; then
    echo "just release takes no arguments; prepare CHANGELOG.md, then run just release." >&2
    exit 2
fi
version=$(sh scripts/release-version.sh)
sh scripts/changelog-section.sh "$version" >/dev/null
[ -z "$(git status --porcelain)" ] || { echo "Commit or stash changes before releasing." >&2; exit 1; }
[ "$(git branch --show-current)" = main ] || { echo "Switch to main before releasing." >&2; exit 1; }
sha=$(git rev-parse HEAD)
git fetch --quiet --no-tags origin main
[ "$sha" = "$(git rev-parse FETCH_HEAD)" ] || { echo "HEAD must match origin/main; push or update main first." >&2; exit 1; }
refs=$(git ls-remote origin "refs/tags/v$version" "refs/tags/v$version^{}")
[ -z "$refs" ] || { echo "v$version already exists. Inspect release state; do not move the tag." >&2; exit 1; }
gh workflow run release-request.yml --repo mschulkind-oss/swarf --ref main -f "version=$version" -f "sha=$sha"
echo "Requested v$version at $sha. Inspect: gh run list --repo mschulkind-oss/swarf --workflow release-request.yml"
