#!/bin/sh
# Trusted orchestration only: never execute scripts from the release target.
set -eu
[ "${GITHUB_REF:-}" = refs/heads/main ] || { echo "Run release workflows from main." >&2; exit 1; }
[ "${GITHUB_RUN_ATTEMPT:-}" = 1 ] || { echo "Reruns are refused; inspect partial release state read-only." >&2; exit 1; }
printf '%s\n' "${RELEASE_VERSION:-}" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$' || { echo "Use an X.Y.Z or X.Y.Z-pre release version without v." >&2; exit 1; }
printf '%s\n' "${RELEASE_SHA:-}" | grep -Eq '^[0-9a-f]{40}$' || { echo "Use the full lowercase commit SHA." >&2; exit 1; }
[ "$(git rev-parse HEAD)" = "$GITHUB_SHA" ] || { echo "Trusted checkout does not match workflow SHA." >&2; exit 1; }
git fetch --quiet --no-tags origin main
git merge-base --is-ancestor "$RELEASE_SHA" FETCH_HEAD || { echo "Release target must be contained in origin/main." >&2; exit 1; }
