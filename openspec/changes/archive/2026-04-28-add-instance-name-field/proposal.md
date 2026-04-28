## Why

The configuration form currently collects only the API key, but workspace provisioning requires an instance name to properly identify and configure each workspace. Adding this field enables proper resource naming and tracking.

## What Changes

- Add a mandatory "Instance Name" field to the Configuration form UI
- Include `instanceName` field in the backend `ClawRequest` model
- For the initial implementation, the field will be disabled and pre-populated with the value "instance"

## Capabilities

### New Capabilities
<!-- No new capabilities being introduced -->

### Modified Capabilities
- `configuration-form`: Add mandatory instance name field that is disabled and set to "instance" by default

## Impact

- **Frontend**: `ConfigurationForm.tsx` component gains new form field
- **Backend**: `internal/models/signup.go` `ClawRequest` struct adds `instanceName` field
- **Backend**: `internal/handlers/configuration.go` handler reads and validates instance name from request
- **API Contract**: POST `/api/claw` request body changes (non-breaking, but clients must provide field)
