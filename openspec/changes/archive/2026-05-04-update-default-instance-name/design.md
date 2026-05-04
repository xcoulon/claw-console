## Context

The current implementation uses "instance" as the default value for the Instance Name field in the UI. The backend configuration API currently accepts only the API key in the request payload, though the status endpoint already uses instance name as a URL parameter.

The goal is to change the default instance name to "claw" and ensure the backend properly accepts and processes the instance name from the configuration request.

## Goals / Non-Goals

**Goals:**
- Update the UI default value for Instance Name from "instance" to "claw"
- Ensure the backend accepts instance name from the request payload
- Maintain backward compatibility with the existing status endpoint URL pattern

**Non-Goals:**
- Changing the Instance Name field's disabled/editable state
- Modifying the validation rules for instance names
- Changing the Kubernetes resource naming patterns beyond using the new default

## Decisions

### Decision 1: Simple constant update in UI
**Choice:** Update the default value directly in the `ConfigurationForm.tsx` component's `useState` initialization.

**Rationale:** This is the simplest and most maintainable approach. The default value is currently hardcoded, so changing it requires only updating the constant.

**Alternatives considered:**
- Environment variable configuration: Overkill for a simple default value
- Configuration file: Adds unnecessary complexity for a single value

### Decision 2: Add instance name to backend request model
**Choice:** Add `instanceName` field to the `ClawRequest` model in `internal/models/signup.go`.

**Rationale:** The instance name is already part of the frontend form state and is used in the status endpoint URL. Accepting it in the request payload makes the API more explicit and allows for future flexibility (e.g., allowing users to customize the instance name).

**Alternatives considered:**
- Keep hardcoded default in backend: Would create inconsistency if UI default changes
- Generate instance name server-side: Less flexible and harder to track

### Decision 3: No database migration needed
**Choice:** No changes to data persistence layer since tracking is in-memory only.

**Rationale:** The current tracking implementation uses in-memory storage. The instance name is already used as the identifier, so this change only affects what value is used as the default.

## Risks / Trade-offs

**Risk: Existing instances with name "instance" may cause confusion**
→ Mitigation: This is a default value change only. Existing resources in Kubernetes are not affected. The change only impacts new configurations submitted after deployment.

**Risk: API contract change**
→ Mitigation: The backend should accept the instance name field but maintain backward compatibility by using a sensible default (e.g., "claw") if the field is missing. This ensures old clients continue to work.

**Trade-off: Default value in two places (UI and backend fallback)**
→ Acceptable: The UI is the primary source of the default. Backend fallback is defensive programming for robustness.
