## Why

The current UUID-based tracking requires server reconstruction logic and provides unstable identifiers that change on restart. Using instance name as the identifier simplifies the system and provides stable, user-friendly URLs for status polling.

## What Changes

- **Replace UUID-based signup IDs with instance name as the primary identifier**
- **Remove `ReconstructSignup` function** - no longer needed with stable identifiers
- **BREAKING**: Change status endpoint from `/api/claw/:id/status` to `/api/claw/:instanceName/status`
- Simplify tracking data structure - use instance name directly as the key
- Update handler to use instance name from request body instead of generating UUIDs
- Update all tests to reflect instance-name-based tracking

## Capabilities

### New Capabilities
<!-- No new capabilities being introduced -->

### Modified Capabilities
- `golang-backend`: API endpoints change from UUID-based `:id` to instance-name-based `:instanceName` parameter

## Impact

- **Backend**: `internal/tracking/signup.go` - complete rewrite of tracking logic
- **Backend**: `internal/handlers/configuration.go` - remove ReconstructSignup calls, use instance name
- **Backend**: `internal/handlers/configuration_test.go` - update all tests
- **Backend**: `cmd/main.go` - change route parameter from `:id` to `:instanceName`
- **API Contract**: **BREAKING** - status endpoint URL structure changes
- **Frontend**: Will need to use instance name for status polling (future work)
