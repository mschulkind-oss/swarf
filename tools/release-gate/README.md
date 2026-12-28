# Exact-commit CI proof

This helper is adapted from the Apache-2.0 `mschulkind-oss/flapboard`
implementation, with its offline fake-API tests. It does not invoke Git, create
tags, or publish anything.

```sh
go run ./tools/release-gate --repo OWNER/REPO --sha FULL_SHA --timeout 60m
```

The fixed policy requires `.github/workflows/ci.yml`, the same repository,
`main`, and the exact SHA. A push run must have that head SHA. A dispatch run
must have the SHA-specific `CI release <SHA>` title because its head SHA records
the orchestration revision, not the target input. Both require successful
`Linux (check-ci)` and `macOS (build & test)` jobs on the latest run attempt.
The newest eligible run wins; older green results cannot hide a newer failure.

`--dispatch-on-missing` can dispatch CI once when proof is absent or the newest
push was canceled. It never retries a failed run or a canceled dispatch. Without
the flag the helper is read-only. It prints JSON proof on success, diagnostic
progress/refusals on stderr, and exits 1 on missing proof or API failure; bad
arguments exit 2. Credentials come from `GH_TOKEN`, then `GITHUB_TOKEN`.

HTTP redirects are refused, bodies and tokens are not echoed, API requests and
polling have bounded deadlines, and pagination verifies all required jobs.
Tests use fake HTTP, clocks, and sleepers; no GitHub credentials are required.
See [the release process](../../docs/reference/release-process.md).
