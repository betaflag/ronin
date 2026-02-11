## Context

Ronin has no CI or release automation. Builds are done locally via `make build-all`. Version is hardcoded in the Makefile (`VERSION := 0.1.0`) and injected via ldflags. The project produces 4 binaries: 1 TUI server (macOS ARM) and 3 cross-compiled agents (macOS ARM, macOS Intel, Windows).

## Goals / Non-Goals

**Goals:**
- Catch build breakage on every push/PR
- Automate cross-compiled release creation from git tags
- Bake the version from the git tag into all binaries

**Non-Goals:**
- Running tests (none exist)
- Linting beyond `go vet`
- Signing or notarizing binaries
- Linux agent builds
- Auto-updating agents from GitHub Releases (separate future change)

## Decisions

### 1. Tag-based release trigger
Releases are triggered by pushing a `v*` tag (e.g., `v0.2.0`). This is the standard Go project convention and gives explicit control over when releases happen.

**Alternative considered:** Release on every push to `main`. Rejected — too noisy for a small project with one developer. Tags are intentional.

### 2. Version extraction from tag
The tag name is stripped of the `v` prefix and passed to ldflags: `v0.2.0` → `-X main.Version=0.2.0`. This replaces the hardcoded `VERSION` in the Makefile for CI builds. The Makefile is left unchanged for local dev builds.

### 3. Single job with matrix-free sequential builds
All 4 binaries are built in a single job using sequential `go build` commands with `GOOS`/`GOARCH` env vars. No build matrix needed — Go cross-compilation is fast and doesn't require separate OS runners.

**Alternative considered:** Matrix strategy with per-OS runners. Rejected — Go cross-compiles natively, and we don't need to run platform-specific tests. A single `ubuntu-latest` runner handles everything.

### 4. GitHub's built-in release action
Use `softprops/action-gh-release` to create the GitHub Release and attach binaries. It's the most widely used release action, handles asset uploads, and supports auto-generated release notes from commit history.

### 5. CI workflow scope
CI runs `go vet ./...` and builds both binaries (`./cmd/ronin` and `./cmd/ronin-agent`) on every push and PR. This is the minimum useful check given there are no tests or linter config.

## Risks / Trade-offs

- **[No code signing]** → macOS Gatekeeper will quarantine downloaded binaries. Users need `xattr -cr` or right-click → Open. Acceptable for internal fleet tooling. Signing can be added later.
- **[ubuntu runner for macOS binary]** → Cross-compiled macOS binaries work fine for pure Go. CGo dependencies would break this, but Ronin doesn't use CGo.
- **[No checksum file]** → Could add SHA256 checksums as a release asset. Skipping for now since distribution is internal.
