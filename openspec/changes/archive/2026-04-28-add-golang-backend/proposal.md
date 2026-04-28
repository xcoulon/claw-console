## Why

This change adds a Golang backend to claw-console by importing proven backend infrastructure from the claw-console project. Currently, claw-console only has a React frontend (PatternFly + Vite). Adding the backend enables server-side logic, API endpoints, and integration capabilities needed for a complete application.

## What Changes

- Import Golang backend structure from `../claw-console`
- Copy `cmd/` directory containing application entry points
- Copy `internal/` directory containing backend business logic and packages
- Import Go module files (`go.mod`, `go.sum`) for dependency management
- Add `Containerfile` for container image builds
- Add `Makefile` for build automation and development workflows

## Capabilities

### New Capabilities
- `golang-backend`: Backend infrastructure including command entry points, internal packages, build configuration, and containerization support

### Modified Capabilities
<!-- No existing capabilities are being modified -->

## Impact

- Adds Golang as a language to the project
- Introduces backend build and deployment workflows
- Adds container build capability
- Creates foundation for backend API development
- May require updates to development environment setup (Go toolchain)
- Frontend-backend integration will be needed in future changes
