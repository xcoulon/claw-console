## Why

The current naming uses "Signup" which focuses on the action rather than the domain entity being configured. Renaming to "Configuration" or "Claw" aligns the codebase with the actual domain model (Claw instances) and makes the API more intuitive for users managing Claw resources.

## What Changes

- Rename `SignupHandler` to `ConfigurationHandler` in `internal/handlers/`
- Update HTTP endpoint from `POST /api/signup` to `POST /api/claw`
- Update status endpoint from `GET /api/signup/:id/status` to `GET /api/claw/:id/status`
- Rename `models.SignupRequest` to `models.ClawRequest`
- Rename `models.SignupResponse` to `models.ClawResponse`
- Rename `models.StatusResponse` to keep as-is (already generic)
- Update handler file from `signup.go` to `configuration.go`
- Update test file from `signup_test.go` to `configuration_test.go`
- Update all function names, comments, and documentation to reflect new naming

## Capabilities

### New Capabilities
<!-- None - this is a refactoring change -->

### Modified Capabilities
<!-- None - requirements remain unchanged, only naming is updated -->

## Impact

**Backend:**
- `internal/handlers/signup.go` → `internal/handlers/configuration.go`
- `internal/handlers/signup_test.go` → `internal/handlers/configuration_test.go`
- `internal/models/signup.go` updated with new type names
- `cmd/main.go` route registration updated

**Frontend:**
- API client calls updated to use `/api/claw` endpoint
- Any UI components referencing signup updated to use configuration terminology

**Breaking Changes:**
- **BREAKING**: API endpoint changed from `/api/signup` to `/api/claw`
- **BREAKING**: Status endpoint changed from `/api/signup/:id/status` to `/api/claw/:id/status`
