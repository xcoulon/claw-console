## Context

The Claw Console currently manages Kubernetes resources in a namespace determined by the `NAMESPACE` environment variable at backend startup. This approach requires deployment-level configuration and couples the namespace selection to the deployment manifest rather than the request. Users submitting configuration requests have no visibility into which namespace their resources will be created in.

This change moves namespace selection from deployment-time configuration to request-time parameter, simplifying deployment and enabling future multi-namespace support. The namespace field will be added to the configuration form (disabled, pre-filled with "xavier-claw") and the backend will use the request payload value instead of the environment variable.

## Goals / Non-Goals

**Goals:**
- Display the target namespace to users in the configuration form
- Use the namespace from the request payload for Kubernetes resource creation
- Remove the `NAMESPACE` environment variable requirement from the backend
- Simplify deployment by moving namespace configuration to the request level
- Prevent user modification of namespace field (disabled/read-only) for now

**Non-Goals:**
- Dynamic namespace selection by users (field remains disabled)
- Namespace validation or existence checking
- Multi-namespace RBAC or permission management
- Backward compatibility with the environment variable approach

## Decisions

### Decision 1: Disabled field with hard-coded value

**Choice**: Use a disabled TextInput field pre-filled with "xavier-claw"

**Rationale**: 
- Read-only state clearly indicates to users they cannot modify this value
- Hard-coded value ensures consistency with expected backend namespace
- PatternFly's `isDisabled` prop provides standard UX for read-only fields
- Simpler than custom read-only styling or display-only text

**Alternatives considered**:
- Plain text display: Less consistent with form field pattern, not as clear that it's a configuration parameter
- Enabled but validated field: Could confuse users into thinking they can change it
- Omit from form entirely: Loses transparency benefit

### Decision 2: Use request namespace and remove environment variable

**Choice**: Use the `namespace` field from the request payload for Kubernetes resource creation and remove the `NAMESPACE` environment variable requirement

**Rationale**:
- Simplifies deployment - no need to configure namespace at deployment time
- Enables future multi-namespace support without API changes
- Aligns namespace selection with other request parameters (instance name, API key)
- Reduces coupling between deployment configuration and runtime behavior
- Makes the system more flexible for different deployment scenarios

**Alternatives considered**:
- Keep environment variable as fallback: Adds complexity and ambiguity about which source takes precedence
- Add namespace to request but continue using environment variable: Creates technical debt and doesn't simplify deployment
- Validate namespace exists before use: Adds complexity; if namespace doesn't exist, Kubernetes will return a clear error anyway

### Decision 3: Field placement in form

**Choice**: Place namespace field between Instance Name and API Key

**Rationale**:
- Namespace logically groups with instance identity (namespace + instance name = full resource identifier)
- Placing before API Key keeps secret input at the end of the form
- Matches common Kubernetes resource creation patterns (namespace → name → config)

## Risks / Trade-offs

**Risk**: Users might be confused why they can't edit the namespace field

→ **Mitigation**: Field is clearly disabled with pre-filled value. Future enhancement can add help text or tooltip explaining the read-only state.

**Risk**: No namespace validation means invalid namespace will fail during Kubernetes resource creation

→ **Mitigation**: Kubernetes client will return a clear error if namespace doesn't exist. Error handling in the backend will propagate this to the user. Since the field is disabled with a known-good value, this won't happen in normal operation.

**Risk**: Removing environment variable is a breaking change for existing deployments

→ **Mitigation**: This is acceptable as the project is in early development. Update deployment manifests to remove the NAMESPACE environment variable.

**Trade-off**: Hard-coded namespace value requires code change to update

→ **Accepted**: This is intentional for the MVP. When dynamic namespace support is added, the hard-coded value will be replaced with user selection or profile-based logic.
