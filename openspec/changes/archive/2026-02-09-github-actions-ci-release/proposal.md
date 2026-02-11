## Why

There is no CI or automated release process. Builds happen locally on the developer's machine, making releases manual and error-prone. Adding GitHub Actions provides build verification on every push and automated cross-compiled release artifacts when a version tag is pushed.

## What Changes

- Add a CI workflow (`ci.yml`) that runs `go vet` and compiles both binaries on every push and pull request, catching build breakage early.
- Add a release workflow (`release.yml`) triggered by `v*` tags that cross-compiles all four binaries with the version baked in via ldflags, then creates a GitHub Release with the binaries attached.
- Release artifacts: `ronin-darwin-arm64`, `ronin-agent-darwin-arm64`, `ronin-agent-darwin-amd64`, `ronin-agent-windows-amd64.exe`.
- Version is extracted from the git tag (e.g., `v0.2.0` → `0.2.0`) and injected into both binaries via `-X main.Version`.

## Capabilities

### New Capabilities
- `ci-workflow`: GitHub Actions workflow that verifies the build compiles and passes `go vet` on every push/PR.
- `release-workflow`: GitHub Actions workflow that cross-compiles all binaries and creates a GitHub Release on version tag push.

### Modified Capabilities

_None — this is purely additive CI/CD infrastructure._

## Impact

- New files: `.github/workflows/ci.yml`, `.github/workflows/release.yml`
- No changes to existing Go code or Makefile
- Requires the repository to be hosted on GitHub with Actions enabled
