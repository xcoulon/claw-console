## Why

The configuration form currently does not expose the target namespace where Claw resources will be created. The backend currently reads the namespace from an environment variable, which requires deployment-level configuration and limits flexibility. Moving namespace selection to the request payload simplifies deployment and enables future multi-namespace support. For now, the field will be pre-filled with a fixed value ("xavier-claw") and disabled.

## What Changes

- Add a "Namespace" field to the configuration form (frontend)
- Update the `ClawRequest` model to include a `namespace` field
- Update the backend handler to use the namespace field from the request payload for resource creation
- Remove the `NAMESPACE` environment variable requirement from the backend
- The namespace field will be disabled (read-only) and pre-filled with "xavier-claw"

## Capabilities

### New Capabilities
<!-- None -->

### Modified Capabilities

- `configuration-form`: Add read-only Namespace field pre-populated with "xavier-claw" to display target namespace
- `golang-backend`: Update ClawRequest model to accept namespace field in request payload

## Impact

**Frontend:**
- `ui/src/components/ConfigurationForm.tsx` - Add namespace field to form

**Backend:**
- `internal/models/signup.go` - Add namespace field to ClawRequest struct
- `internal/handlers/configuration.go` - Use request namespace for resource creation, remove environment variable logic
- `cmd/main.go` - Remove NAMESPACE environment variable validation at startup

**Deployment:**
- Remove `NAMESPACE` environment variable from deployment manifests
- Backend no longer requires namespace to be set at deployment time

**API Contract:**
- POST `/api/claw` request payload now includes `namespace` field alongside `apiKey` and `instanceName`
