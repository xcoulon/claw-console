## Why

The default instance name needs to be updated from "instance" to "claw" to better align with the product branding and provide a more intuitive default value for users. This improves the user experience by pre-filling a meaningful default that reflects the application's identity.

## What Changes

- Update the UI's Instance Name field default value from "instance" to "claw"
- Update the backend to accept and use the instance name from the request payload (instead of hardcoding or deriving it from other fields)

## Capabilities

### New Capabilities

<!-- No new capabilities are being introduced -->

### Modified Capabilities

- `configuration-form`: Change the default value of the Instance Name field from "instance" to "claw"
- `golang-backend`: Update the configuration API to accept and process the instance name from the request payload

## Impact

**Frontend:**
- `ui/src/components/ConfigurationForm.tsx`: Update the default value for the Instance Name field

**Backend:**
- `internal/models/signup.go`: Update `ClawRequest` model to include instance name field
- `internal/handlers/configuration.go`: Update handler to read instance name from request
- `internal/k8s/resources.go`: Update Kubernetes resource creation to use instance name from request
- `internal/tracking/signup.go`: Update tracking to use instance name from request

**API Contract:**
- POST `/api/claw` request payload now includes instance name field
- GET `/api/claw/:instanceName/status` already uses instance name in URL path (no change)
