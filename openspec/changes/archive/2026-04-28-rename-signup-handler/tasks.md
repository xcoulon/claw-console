## 1. Backend Model Updates

- [x] 1.1 Rename `SignupRequest` to `ClawRequest` in `internal/models/signup.go`
- [x] 1.2 Rename `SignupResponse` to `ClawResponse` in `internal/models/signup.go`
- [x] 1.3 Update all references to renamed types in model file
- [x] 1.4 Update comments and documentation in model file

## 2. Backend Handler Rename

- [x] 2.1 Use `git mv` to rename `internal/handlers/signup.go` to `internal/handlers/configuration.go`
- [x] 2.2 Use `git mv` to rename `internal/handlers/signup_test.go` to `internal/handlers/configuration_test.go`
- [x] 2.3 Rename `SignupHandler` type to `ConfigurationHandler` in configuration.go
- [x] 2.4 Rename `NewSignupHandler` function to `NewConfigurationHandler`
- [x] 2.5 Update all function method receivers from `h *SignupHandler` to `h *ConfigurationHandler`
- [x] 2.6 Update all comments referencing "signup" to use "configuration" or "claw"

## 3. Backend Handler Implementation Updates

- [x] 3.1 Update `HandleSignup` method to `HandleConfiguration` (or keep HandleClaw)
- [x] 3.2 Update all log messages to use "configuration" or "claw" terminology
- [x] 3.3 Update error messages to use new terminology
- [x] 3.4 Update variable names from signup-related to configuration/claw-related

## 4. Backend Test Updates

- [x] 4.1 Update `newTestHandler` function to return `*ConfigurationHandler`
- [x] 4.2 Update all test function names from `TestHandleSignup_*` to `TestHandleConfiguration_*`
- [x] 4.3 Update test assertions and messages to use new terminology
- [x] 4.4 Update any mock/fixture data variable names

## 5. Backend Route Updates

- [x] 5.1 Update route in `cmd/main.go` from `POST /api/signup` to `POST /api/claw`
- [x] 5.2 Update route in `cmd/main.go` from `GET /api/signup/:id/status` to `GET /api/claw/:id/status`
- [x] 5.3 Update handler initialization to use `NewConfigurationHandler`
- [x] 5.4 Update variable name from `signupHandler` to `configurationHandler`

## 6. Backend Verification

- [x] 6.1 Run `go build ./cmd` to verify compilation
- [x] 6.2 Run `go test ./...` to verify all tests pass
- [x] 6.3 Run `go test -race ./...` to check for race conditions
- [x] 6.4 Verify no references to old naming remain using `grep -r "Signup" internal/ cmd/`

## 7. Frontend API Client Updates

- [x] 7.1 Update API endpoint from `/api/signup` to `/api/claw` in frontend code
- [x] 7.2 Update status endpoint from `/api/signup/:id/status` to `/api/claw/:id/status`
- [x] 7.3 Update any TypeScript types or interfaces referencing signup
- [x] 7.4 Update variable names and comments in API client code

## 8. Documentation Updates

- [x] 8.1 Update CLAUDE.md to reflect new handler and endpoint names
- [x] 8.2 Update any API documentation with new endpoint paths
- [x] 8.3 Update README if it references the API endpoints
- [x] 8.4 Update inline code comments in examples

## 9. Final Verification

- [x] 9.1 Build and run the full application locally
- [x] 9.2 Test signup/configuration flow end-to-end with new endpoints
- [x] 9.3 Verify frontend successfully calls `/api/claw` endpoint
- [x] 9.4 Verify status polling works with new endpoint
- [x] 9.5 Check browser console and server logs for any errors
