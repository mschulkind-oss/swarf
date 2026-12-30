export TMPDIR := justfile_directory() / ".scratch"

default:
    @just --list

VERSION := `git describe --tags 2>/dev/null || echo dev`
GIT_COMMIT := `git rev-parse --short HEAD 2>/dev/null || echo unknown`
DIRTY := `test -z "$(git status --porcelain 2>/dev/null)" && echo false || echo true`
LDFLAGS := "-X github.com/mschulkind-oss/swarf/internal/version.Version=" + VERSION + " -X github.com/mschulkind-oss/swarf/internal/version.GitCommit=" + GIT_COMMIT + " -X github.com/mschulkind-oss/swarf/internal/version.Dirty=" + DIRTY

check: format lint test

check-ci: lint-ci test

format: _scratch
    go fmt ./...

lint-ci: lint
    test -z "$(gofmt -l $(git ls-files '*.go'))"

setup: _scratch
    go mod download

done: check-ci
    git status --short

lint: _scratch
    go vet ./...
    staticcheck ./...
    TMPDIR="$PWD/.scratch" sh scripts/test-changelog-section.sh

# The integration tests build the swarf binary at run time, and Go's test
# cache cannot see that binary's sources, so a cached pass there could be
# stale. They always run uncached; everything else keeps the cache.
test *ARGS: _scratch
    go test -race $(go list ./... | grep -v /test/integration) {{ ARGS }}
    go test -race -count=1 ./test/integration/... {{ ARGS }}

test-fast *ARGS: _scratch
    go test ./... -count=1 -short {{ ARGS }}

build: _scratch
    @mkdir -p dist
    go build -ldflags '{{ LDFLAGS }}' -o dist/swarf .

# Installation changes the host's active binary and service, never the jail.
install:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -n "${YOLO_VERSION:-}" ] || [ -n "${YOLO_JAIL:-}" ] || [ -f /run/.containerenv ]; then
        echo "just install is host-only; use just build in the jail." >&2
        exit 1
    fi
    timeout 3 git fetch --tags --quiet origin 2>/dev/null || true
    just build
    mkdir -p "$HOME/.local/bin"
    rm -f "$HOME/.local/bin/swarf"
    cp dist/swarf "$HOME/.local/bin/swarf"

deploy: install
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -n "${YOLO_VERSION:-}" ] || [ -n "${YOLO_JAIL:-}" ] || [ -f /run/.containerenv ]; then
        echo "just deploy is host-only; use just build in the jail." >&2
        exit 1
    fi
    ~/.local/bin/swarf daemon install
    echo "swarf deployed. Verify: swarf --version"

coverage: _scratch
    go test -race -count=1 -coverprofile=coverage.out ./...
    go tool cover -func=coverage.out

fuzz time="5s": _scratch
    go test ./tools/release-gate -run '^$' -fuzz FuzzRunCLIInvalidSHA -fuzztime {{quote(time)}} -parallel 2

# Opt-in mutation testing; this may download the external runner.
mutate package="./tools/release-gate": _scratch
    go run github.com/zimmski/go-mutesting/cmd/go-mutesting@latest {{quote(package)}}

last-release:
    @git describe --tags --abbrev=0

release *args:
    sh scripts/request-release.sh {{quote(args)}}

# Clean build artifacts
clean:
    rm -rf dist

# Restart the systemd user service
restart-service:
    systemctl --user restart swarf

# Show systemd service status
status-service:
    systemctl --user status swarf

# Follow daemon logs via journald
logs:
    journalctl --user -u swarf -f

_scratch:
    @mkdir -p .scratch
