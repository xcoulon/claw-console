## Context

The Claw Console currently collects only the API key in the configuration form. The backend needs an instance name to properly identify and configure each workspace during provisioning. This change adds the instance name field to both the frontend form and backend API model.

Current state:
- Frontend: ConfigurationForm.tsx has one field (Gemini API Key)
- Backend: ClawRequest model has one field (apiKey)
- API: POST /api/claw accepts `{ "apiKey": "..." }`

## Goals / Non-Goals

**Goals:**
- Add Instance Name field to the configuration form UI
- Extend ClawRequest model to include instanceName
- Maintain API compatibility by making the field required
- Prepare for future user-editable instance names by implementing as a disabled field

**Non-Goals:**
- User editing of instance name (field will be disabled)
- Validation of instance name format beyond non-empty check
- Using instance name in Kubernetes resource creation (future work)

## Decisions

### Decision 1: Field is disabled with default value

**Choice:** Instance Name field is rendered as disabled (non-editable) with default value "instance"

**Rationale:** 
- Requirement is to prepare the data model without enabling user customization yet
- Disabled field makes it visible to users but clear it's not currently editable
- Default value ensures the field always has a valid value for backend validation

**Alternatives considered:**
- Hidden field: Rejected because users wouldn't know the field exists
- Read-only text: Rejected because disabled input is the standard HTML pattern

### Decision 2: Field is marked as required

**Choice:** Instance Name is a required field in both frontend and backend validation

**Rationale:**
- Backend will eventually use this for resource naming
- Making it required now avoids migration issues when enabling user input
- Validation is consistent with other form fields (API Key)

**Alternatives considered:**
- Optional field: Rejected because backend will need this value for workspace provisioning

### Decision 3: Add field to ClawRequest model

**Choice:** Add `InstanceName string` field to `internal/models/signup.go` ClawRequest struct

**Rationale:**
- Extends existing API contract cleanly
- Go struct tags will handle JSON serialization
- Backend handler can access the value for future Kubernetes operations

**Alternatives considered:**
- Separate API endpoint: Rejected because instance name is part of the same configuration context as API key

## Risks / Trade-offs

**Risk:** API contract change may break existing clients
→ **Mitigation:** This is an internal API with no external clients yet. Frontend and backend are deployed together.

**Risk:** Disabled field might confuse users
→ **Mitigation:** Field label and position make purpose clear. Documentation can explain future enablement.

**Trade-off:** Adding validation for a disabled field
→ Validation code is present but won't fail in practice since default value satisfies it. Keeps validation logic consistent and future-ready.

## Migration Plan

No migration needed - this is a green-field addition to an internal API with no existing clients beyond the bundled frontend.

Deployment:
1. Build frontend with new form field
2. Deploy backend with updated model
3. Both changes bundled in single deployment

Rollback:
- Revert to previous version if issues arise
- No data migration concerns (in-memory tracking only)

## Open Questions

None - implementation is straightforward.
