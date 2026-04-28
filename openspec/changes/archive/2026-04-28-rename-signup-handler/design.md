## Context

The current codebase uses "Signup" terminology throughout the backend handler and API endpoints. This naming originated from the initial user signup flow but doesn't align with the domain model where we're actually managing Claw instances. The refactoring aims to make the codebase more maintainable and intuitive by using domain-aligned naming.

Current state:
- Handler: `SignupHandler` in `internal/handlers/signup.go`
- API endpoints: `/api/signup` and `/api/signup/:id/status`
- Models: `SignupRequest`, `SignupResponse`, `StatusResponse`
- Tests: `signup_test.go`

## Goals / Non-Goals

**Goals:**
- Rename handler to `ConfigurationHandler` to reflect its purpose
- Update API endpoints to use `/api/claw` to align with domain
- Rename request/response models to use `Claw` prefix
- Maintain all existing functionality and behavior
- Update all tests to reflect new naming

**Non-Goals:**
- Maintain backward compatibility with old endpoint names (breaking change accepted)
- Change the underlying business logic or behavior
- Add new features or capabilities

## Decisions

### Decision 1: Handler naming - "Configuration" vs "Claw"

**Choice:** Use `ConfigurationHandler` for the handler type, but use "claw" in endpoint paths.

**Rationale:** 
- Handler name describes what it does (handles configuration)
- Endpoint path describes what resource it manages (claw instances)
- This follows RESTful convention where endpoints are resource-oriented

**Alternatives considered:**
- `ClawHandler`: Less descriptive of the handler's purpose
- Keep `/api/signup`: Doesn't align with domain model

### Decision 2: Model naming convention

**Choice:** Rename `SignupRequest` → `ClawRequest` and `SignupResponse` → `ClawResponse`. Keep `StatusResponse` unchanged.

**Rationale:**
- `ClawRequest` clearly indicates this is a request to create/configure a Claw instance
- `StatusResponse` is already generic and domain-agnostic
- Consistent with RESTful resource naming

### Decision 3: File organization

**Choice:** Rename files to match new handler name:
- `signup.go` → `configuration.go`
- `signup_test.go` → `configuration_test.go`

**Rationale:**
- Go convention: file names should match primary type/functionality
- Makes it easier to find related code
- Clear git history via `git mv` preserves file history

### Decision 4: All-at-once migration

**Choice:** Update all references (backend + frontend) in a single change. No gradual migration or dual endpoint support.

**Rationale:**
- Simple refactoring with limited scope
- No production users yet (early stage project)
- Maintaining two endpoints adds complexity without benefit
- Clean break is easier than gradual migration

## Risks / Trade-offs

**Risk:** Breaking change for any existing API consumers
→ **Mitigation:** Update frontend calls in the same change. Document breaking change in commit message and release notes.

**Risk:** Git history shows file as "deleted" and "added" if not using `git mv`
→ **Mitigation:** Use `git mv` to preserve file history during rename.

**Risk:** Missing references during rename could cause runtime errors
→ **Mitigation:** Comprehensive testing after changes. Use IDE refactoring tools where possible. Run full test suite.

**Trade-off:** Breaking API compatibility for cleaner domain alignment
→ **Accepted:** Project is early stage, improved domain alignment is worth the break.
