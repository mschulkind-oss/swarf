#!/bin/sh
# Select the newest dated CHANGELOG heading, refusing missing/future dates,
# duplicate versions, and invalid calendar dates. Adapted from the Apache-2.0
# mschulkind-oss/flapboard release-version script.
# Usage: release-version.sh [changelog-file]; --unreleased reports empty/content.
# RELEASE_VERSION_TODAY overrides the UTC date only for offline tests.
set -eu

mode=version
if [ "${1:-}" = "--unreleased" ]; then
    mode=unreleased
    shift
fi
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
file=${1:-$root/CHANGELOG.md}
if [ ! -r "$file" ]; then
    echo "✗ cannot read $file — run this from a swarf checkout." >&2
    exit 2
fi

# One pass: the first dated heading (version, date), and whether [Unreleased]
# holds any line that is neither blank, an HTML comment nor a bare subheading
# (an empty `### Added` left for the next release is not notes). Fenced code is
# skipped, as changelog-section.sh skips it, so a `## ` line inside one is code.
parsed=$(awk '
    BEGIN { fence = 0; inunrel = 0; unrel = "empty"; v = ""; d = "" }
    /^[ \t]*(```|~~~)/ { fence = !fence; if (inunrel) unrel = "content"; next }
    fence { if (inunrel) unrel = "content"; next }
    /^##[ \t]/ {
        inunrel = 0
        h = $0
        sub(/^##[ \t]+/, "", h)
        if (h ~ /^\[[Uu]nreleased\]/) { inunrel = 1; next }
        if (v == "" && match(h, /^\[[^]]+\][ \t]+(-|—|–)[ \t]+[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]/)) {
            v = h; sub(/^\[/, "", v); sub(/\].*$/, "", v)
            d = h; sub(/^\[[^]]+\][ \t]+(-|—|–)[ \t]+/, "", d); d = substr(d, 1, 10)
        }
        next
    }
    /^#[ \t]/ { inunrel = 0; next }
    inunrel && $0 !~ /^[ \t]*$/ && $0 !~ /^[ \t]*<!--.*-->[ \t]*$/ && $0 !~ /^###/ { unrel = "content" }
    END { print unrel; print v; print d }
' "$file")
unreleased=$(printf '%s\n' "$parsed" | sed -n 1p)
version=$(printf '%s\n' "$parsed" | sed -n 2p)
date=$(printf '%s\n' "$parsed" | sed -n 3p)

if [ "$mode" = unreleased ]; then
    echo "$unreleased"
    exit 0
fi

if [ -z "$version" ]; then
    if [ "$unreleased" = content ]; then
        echo "✗ CHANGELOG.md has no dated release section — rename '## [Unreleased]' to '## [X.Y.Z] - $(date -u +%Y-%m-%d)' for the version you are releasing, commit, and run 'just release' again." >&2
    else
        echo "✗ CHANGELOG.md has no dated release section and nothing under [Unreleased] — write the release's notes under '## [X.Y.Z] - YYYY-MM-DD', commit, and run 'just release' again." >&2
    fi
    exit 1
fi
version=${version#v}
if ! printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$'; then
    echo "✗ CHANGELOG.md's newest dated section is '[$version]', which is not a release version (want X.Y.Z or X.Y.Z-pre) — fix its heading, commit, and run 'just release' again." >&2
    exit 1
fi
# Refuse duplicate dated versions and impossible calendar dates before dispatch.
python3 - "$file" "$date" "$version" <<'PYVALIDATE'
import datetime
import re
import sys
try:
    datetime.date.fromisoformat(sys.argv[2])
except ValueError:
    sys.exit("Invalid release date; use a real YYYY-MM-DD calendar date.")
version = sys.argv[3]
core, separator, prerelease = version.partition("-")
if not re.fullmatch(r"(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", core):
    sys.exit("Invalid SemVer release version; remove leading zeroes.")
if separator:
    for identifier in prerelease.split("."):
        if not re.fullmatch(r"[0-9A-Za-z-]+", identifier) or (identifier.isdigit() and len(identifier) > 1 and identifier.startswith("0")):
            sys.exit("Invalid SemVer prerelease identifier.")
versions = []
fence = False
for line in open(sys.argv[1], encoding="utf-8"):
    if re.match(r"^\s*(```|~~~)", line):
        fence = not fence
    if fence:
        continue
    match = re.match(r"^##\s+\[v?([^]]+)\]\s+[-—–]\s+\d{4}-\d{2}-\d{2}", line)
    if match:
        versions.append(match[1])
if len(set(versions)) != len(versions):
    sys.exit("Duplicate dated version headings; keep one section per release.")
PYVALIDATE
today=${RELEASE_VERSION_TODAY:-$(date -u +%Y-%m-%d)}
# ISO dates order as strings.
if [ "$(printf '%s\n%s\n' "$date" "$today" | sort | tail -n 1)" != "$today" ]; then
    echo "✗ CHANGELOG.md dates $version $date, after today ($today, UTC) — set the heading's date to the day you release, commit, and run 'just release' again." >&2
    exit 1
fi
echo "$version"
