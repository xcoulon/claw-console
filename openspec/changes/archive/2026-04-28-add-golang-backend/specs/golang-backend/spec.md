## ADDED Requirements

### Requirement: Backend directory structure
The system SHALL include a complete Golang backend directory structure copied from claw-console, consisting of `cmd/` for application entry points and `internal/` for backend packages.

#### Scenario: cmd directory exists with entry points
- **WHEN** the backend is imported
- **THEN** the `cmd/` directory SHALL exist at the project root
- **THEN** the `cmd/` directory SHALL contain application entry point subdirectories

#### Scenario: internal directory exists with backend packages
- **WHEN** the backend is imported
- **THEN** the `internal/` directory SHALL exist at the project root
- **THEN** the `internal/` directory SHALL contain backend packages and business logic

### Requirement: Go module configuration
The system SHALL include Go module files (`go.mod` and `go.sum`) with the correct module path for claw-console.

#### Scenario: go.mod exists with correct module path
- **WHEN** the Go module configuration is imported
- **THEN** `go.mod` SHALL exist at the project root
- **THEN** the module path in `go.mod` SHALL be `github.com/xcoulon/claw-console`

#### Scenario: go.sum exists with dependency checksums
- **WHEN** the Go module configuration is imported
- **THEN** `go.sum` SHALL exist at the project root
- **THEN** `go.sum` SHALL contain dependency checksums from claw-console

### Requirement: Build configuration files
The system SHALL include build configuration files (`Makefile` and `Containerfile`) for local development and containerized builds.

#### Scenario: Makefile exists for build automation
- **WHEN** build configuration is imported
- **THEN** `Makefile` SHALL exist at the project root
- **THEN** `Makefile` SHALL contain targets for building the backend

#### Scenario: Containerfile exists for container builds
- **WHEN** build configuration is imported
- **THEN** `Containerfile` SHALL exist at the project root
- **THEN** `Containerfile` SHALL contain instructions for building a container image

### Requirement: Import path updates
The system SHALL update all import statements in Go source files to reference the claw-console module path instead of claw-console.

#### Scenario: Go imports reference claw-console
- **WHEN** Go source files are copied
- **THEN** all internal package imports SHALL use `github.com/xcoulon/claw-console/internal/...` paths
- **THEN** no imports SHALL reference the claw-console module path

### Requirement: Build verification
The system SHALL verify that the Golang backend builds successfully after import.

#### Scenario: Go build succeeds
- **WHEN** the backend import is complete
- **THEN** running `go build ./cmd/...` SHALL complete without errors
- **THEN** all Go modules SHALL be properly resolved

#### Scenario: Container build succeeds
- **WHEN** the backend import is complete
- **THEN** building the container image SHALL complete without errors
- **THEN** the container image SHALL include the built backend binary
