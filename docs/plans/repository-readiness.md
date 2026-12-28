# Repository readiness plan and task record

Local implementation, independent review, and the integrated contributor gate
are complete. Hosted workflow observation and the prerequisites below remain
required. Evidence: [research](../research/repository-readiness.md) and
[QA](../qa/repository-readiness.md).

## Finished implementation units

- [x] Add contributor recipes, race tests, read-only formatting checks, and
  staticcheck; keep integration tests uncached and preserve shared Go caches.
- [x] Correct Go Dependabot coverage and Apache-2.0 wheel metadata.
- [x] Add a generic contributor jail config and machine-local override ignore.
- [x] Reconstruct foundation docs from existing claims, retain the entire
  historical roadmap, and identify owner intent questions.
- [x] Add unreleased changelog notes, extractor, version selection, and tests.
- [x] Add exact-SHA CI dispatch and the two-phase pre-tag release request.
- [x] Make GitHub release and PyPI publication explicit, gated dispatches.
- [x] Document immutable tags, rerun refusal, and read-only partial-state diagnosis.

## Owner/host follow-up, before publication

- [ ] Review the foundation's unsettled intent, especially size and retention.
- [ ] Publish through the normal review process and observe Linux/macOS CI for
  the exact resulting commit. Local independent review does not replace hosted
  execution.
- [ ] Migrate the live ignored legacy jail config on the host; keep local machine
  settings in the ignored TOML override and validate before restart.
- [ ] Confirm PyPI's trusted publisher still names `publish.yml` and the `pypi`
  environment; confirm the tap token grant and portfolio license coverage.
- [ ] Review unreleased user changes, choose the next SemVer/date, rename the
  heading, and commit before an owner-authorized `just release` request.

No tag, release, push, PR merge, hook bypass, or external ticket write is part of
this implementation. Release recovery after a partial publication is owner-led;
there is deliberately no automatic retry that might repeat external effects.
