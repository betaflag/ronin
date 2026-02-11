## 1. CI Workflow

- [x] 1.1 Create `.github/workflows/ci.yml` — triggers on push and pull_request, runs on `ubuntu-latest`, checks out code, sets up Go 1.25, runs `go vet ./...`, builds `./cmd/ronin` and `./cmd/ronin-agent`

## 2. Release Workflow

- [x] 2.1 Create `.github/workflows/release.yml` — triggers on `v*` tag push, runs on `ubuntu-latest`, checks out code, sets up Go 1.25, extracts version from tag (`v0.2.0` → `0.2.0`), cross-compiles all 4 binaries with version ldflags, creates GitHub Release with `softprops/action-gh-release` and attaches binaries
