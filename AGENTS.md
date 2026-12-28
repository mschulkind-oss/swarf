Docs: [charter](docs/charter.md), [operating principles](docs/operating-principles.md), [roadmap](docs/roadmap.md), [glossary](docs/glossary.md).

# Swarf development

Go CLI. `just setup` downloads modules; `just build` writes `dist/swarf`.
`just check` formats, lints, and runs race-enabled tests. `just done` runs the
non-mutating CI gate and reports Git status. See [contributor setup](CONTRIBUTING.md).

Integration tests compile the CLI at runtime and must run uncached. Never clear
shared Go caches to diagnose a failure. `install` and `deploy` are host-only.

Release preparation and recovery: [release process](docs/reference/release-process.md).
No local recipe creates a tag; `just release` requests exact-commit CI proof.
