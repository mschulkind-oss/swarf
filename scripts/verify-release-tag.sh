#!/bin/sh
# Run from trusted main before any publication job checks out target code.
set -eu
sh scripts/check-release-inputs.sh
tag="v$RELEASE_VERSION"
git fetch --quiet --no-tags origin "refs/tags/$tag:refs/tags/$tag"
[ "$(git cat-file -t "refs/tags/$tag")" = tag ] || { echo "Release requires an annotated tag." >&2; exit 1; }
[ "$(git rev-parse "refs/tags/$tag^{commit}")" = "$RELEASE_SHA" ] || { echo "Tag differs from the requested SHA; never move it." >&2; exit 1; }
go run ./tools/release-gate --repo "$GITHUB_REPOSITORY" --sha "$RELEASE_SHA" --timeout 15m
git show "${RELEASE_SHA}:CHANGELOG.md" > "$RUNNER_TEMP/CHANGELOG.md"
[ "$(sh scripts/release-version.sh "$RUNNER_TEMP/CHANGELOG.md")" = "$RELEASE_VERSION" ]
sh scripts/changelog-section.sh "$RELEASE_VERSION" "$RUNNER_TEMP/CHANGELOG.md" >/dev/null
