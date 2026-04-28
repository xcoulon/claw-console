## 1. Copy Backend Structure

- [x] 1.1 Copy `cmd/` directory from `../claw-console` to project root
- [x] 1.2 Copy `internal/` directory from `../claw-console` to project root
- [x] 1.3 Copy `go.mod` file from `../claw-console` to project root
- [x] 1.4 Copy `go.sum` file from `../claw-console` to project root
- [x] 1.5 Copy `Containerfile` from `../claw-console` to project root
- [x] 1.6 Copy `Makefile` from `../claw-console` to project root

## 2. Update Go Module Configuration

- [x] 2.1 Update module path in `go.mod` to `github.com/xcoulon/claw-console`
- [x] 2.2 Verify `go.mod` has correct Go version and dependencies

## 3. Update Import Paths

- [x] 3.1 Find all `.go` files in `cmd/` and `internal/` directories
- [x] 3.2 Replace all import statements referencing claw-console module with claw-console module paths
- [x] 3.3 Update internal package imports to use `github.com/xcoulon/claw-console/internal/...`
- [x] 3.4 Verify no claw-console import references remain in codebase

## 4. Verify Builds

- [x] 4.1 Run `go mod tidy` to ensure module dependencies are resolved
- [x] 4.2 Run `go build ./cmd/...` to verify backend compiles successfully
- [x] 4.3 Verify Makefile targets work (e.g., `make build`, `make test` if applicable)
- [x] 4.4 Verify container build works using Containerfile
- [x] 4.5 Check that no build errors reference missing or incorrect import paths
