## ADDED Requirements

### Requirement: CI runs on every push and pull request
The CI workflow SHALL trigger on every push to any branch and on every pull request.

#### Scenario: Push to main
- **WHEN** a commit is pushed to the `main` branch
- **THEN** the CI workflow runs

#### Scenario: Push to feature branch
- **WHEN** a commit is pushed to any feature branch
- **THEN** the CI workflow runs

#### Scenario: Pull request opened
- **WHEN** a pull request is opened or updated
- **THEN** the CI workflow runs

### Requirement: CI checks code with go vet
The CI workflow SHALL run `go vet ./...` to catch common Go issues.

#### Scenario: go vet passes
- **WHEN** the code has no vet warnings
- **THEN** the step succeeds

#### Scenario: go vet fails
- **WHEN** the code has vet warnings
- **THEN** the workflow fails

### Requirement: CI compiles both binaries
The CI workflow SHALL compile `./cmd/ronin` and `./cmd/ronin-agent` to verify the code builds.

#### Scenario: Both binaries compile
- **WHEN** the Go code is valid
- **THEN** both `go build ./cmd/ronin` and `go build ./cmd/ronin-agent` succeed

#### Scenario: Compilation fails
- **WHEN** the Go code has compile errors
- **THEN** the workflow fails
