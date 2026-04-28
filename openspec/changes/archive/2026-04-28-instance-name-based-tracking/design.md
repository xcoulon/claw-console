## Context

The current tracking system uses UUIDs as signup identifiers:
- `RecordSignup(namespace)` generates a UUID and maps it to a namespace
- `ReconstructSignup(namespace)` regenerates tracking after server restart (with new UUIDs)
- Status endpoint: `/api/claw/:id/status` where `:id` is the UUID
- Clients must remember the UUID to poll for status

With instance name now available in the request, we can simplify by using it as the stable identifier.

## Goals / Non-Goals

**Goals:**
- Use instance name as the primary tracking identifier
- Remove UUID generation and reconstruction logic
- Provide stable, user-friendly status URLs
- Simplify tracking data structure

**Non-Goals:**
- Changing the namespace-based resource naming in Kubernetes
- Frontend integration (tracked separately)
- Multi-instance support (still one instance per namespace)

## Decisions

### Decision 1: Instance name as map key

**Choice:** Use instance name directly as the key in the tracking map: `map[string]*ConfigurationRequest`

**Rationale:**
- Instance name is user-provided and stable across restarts
- Eliminates need for UUID→namespace→resources lookup chain
- Simpler data model with one map instead of two (signupStore + namespaceIndex)
- RESTful URL: `/api/claw/instance/status` is more intuitive than `/api/claw/uuid-here/status`

**Alternatives considered:**
- Keep UUID but derive it deterministically from instance name: Rejected - adds complexity without benefit
- Use namespace as key: Rejected - instance name is more user-facing and meaningful

### Decision 2: Remove ReconstructSignup function

**Choice:** Delete `ReconstructSignup()` entirely from tracking package

**Rationale:**
- With instance name as the key, reconstruction is unnecessary
- Instance name in the request is always available
- Simplifies the handler code path
- Reduces complexity in the tracking package

**Alternatives considered:**
- Keep it for backward compatibility: Rejected - this is a greenfield change, no existing clients to support

### Decision 3: Change route parameter from :id to :instanceName

**Choice:** Update route definition to `/api/claw/:instanceName/status`

**Rationale:**
- Makes the API self-documenting
- Instance name is the actual identifier being used
- Clear intent for API consumers

**Alternatives considered:**
- Keep `:id` but use instance name value: Rejected - misleading parameter name

### Decision 4: Rename SignupRequest to ConfigurationRequest

**Choice:** Rename the struct to better reflect its purpose

**Rationale:**
- "Signup" was a holdover from the original concept
- "Configuration" aligns with the actual API endpoint name (`/api/claw`)
- More accurately describes what's being tracked

**Alternatives considered:**
- Keep SignupRequest name: Rejected - inaccurate naming leads to confusion

## Risks / Trade-offs

**Risk:** Instance name collisions if multiple users choose the same name  
→ **Mitigation:** Current namespace model already enforces one instance per namespace. Instance name collisions map to the same namespace, which is expected behavior.

**Risk:** URL-unsafe characters in instance names  
→ **Mitigation:** Validate instance name format to ensure it's URL-safe (alphanumeric, hyphens, underscores). Return 400 Bad Request for invalid names.

**Trade-off:** Losing UUID anonymity  
→ Instance names may be more guessable than UUIDs. However, this is an internal API with no authentication yet, so security through obscurity is not the current model.

**Risk:** Breaking change for any existing clients  
→ **Mitigation:** This is an internal API with only the bundled frontend as a client. Both can be updated together in a single deployment.

## Migration Plan

This is a breaking change but deployment is straightforward since backend and frontend are bundled:

**Deployment Steps:**
1. Update backend code (tracking, handler, routes)
2. Update frontend to use instance name for status polling
3. Build and deploy together (single binary with embedded UI)

**Rollback:**
- Revert to previous version if issues arise
- No data migration concerns (in-memory tracking only, no persistence)

**Backward Compatibility:**
- Not required - this is a greenfield internal API with no external clients

## Open Questions

None - implementation is straightforward with clear decisions.
