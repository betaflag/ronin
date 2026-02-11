## ADDED Requirements

### Requirement: Release triggers on version tags
The release workflow SHALL trigger when a tag matching `v*` is pushed (e.g., `v0.2.0`).

#### Scenario: Version tag pushed
- **WHEN** a tag `v0.2.0` is pushed
- **THEN** the release workflow runs

#### Scenario: Non-version tag pushed
- **WHEN** a tag `latest` is pushed
- **THEN** the release workflow does NOT run

### Requirement: Version is extracted from the git tag
The release workflow SHALL extract the version from the tag by stripping the `v` prefix and inject it into all binaries via `-ldflags "-X main.Version=<version>"`.

#### Scenario: Tag v0.2.0
- **WHEN** the tag is `v0.2.0`
- **THEN** all binaries are built with `-X main.Version=0.2.0`

### Requirement: Release builds all four binaries
The release workflow SHALL cross-compile four binaries: `ronin-darwin-arm64`, `ronin-agent-darwin-arm64`, `ronin-agent-darwin-amd64`, `ronin-agent-windows-amd64.exe`.

#### Scenario: All binaries produced
- **WHEN** the release workflow completes successfully
- **THEN** four binaries exist: `ronin-darwin-arm64`, `ronin-agent-darwin-arm64`, `ronin-agent-darwin-amd64`, `ronin-agent-windows-amd64.exe`

### Requirement: Release creates a GitHub Release with attached binaries
The release workflow SHALL create a GitHub Release named after the tag and attach all four binaries as release assets. Release notes SHALL be auto-generated from commit history.

#### Scenario: Successful release
- **WHEN** all binaries build successfully
- **THEN** a GitHub Release is created with the tag name as title, auto-generated release notes, and all four binaries attached as downloadable assets
