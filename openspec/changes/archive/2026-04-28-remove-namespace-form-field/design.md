## Context

Currently, the ConfigurationForm component requires users to manually enter a Kubernetes namespace along with their Gemini API Key. The form submits both values together. This approach has several issues:
- Users may not know the correct namespace or could enter it incorrectly
- The namespace is a deployment concern, not a user configuration
- In Kubernetes environments, pods should know their runtime namespace automatically

The backend is expected to operate within a specific Kubernetes namespace and should have this information from the deployment environment rather than from user input.

## Goals / Non-Goals

**Goals:**
- Remove namespace field from ConfigurationForm UI component
- Backend reads namespace from `NAMESPACE` environment variable at startup
- Update form validation to only require API Key
- Simplify user experience by reducing required inputs

**Non-Goals:**
- Not changing how the backend uses the namespace internally
- Not changing the form submission API endpoint (only payload structure changes)
- Not adding any dynamic namespace detection or service account token reading

## Decisions

### Decision 1: Use NAMESPACE environment variable

**Chosen**: Read namespace from `NAMESPACE` environment variable at backend startup

**Rationale**: 
- Standard Kubernetes practice - downward API or pod spec can populate this
- Clear, explicit configuration rather than automatic detection
- Aligns with 12-factor app principles (config via environment)
- Simple to set in Kubernetes manifests, Docker Compose, or local development

**Alternatives considered**:
- Reading from `/var/run/secrets/kubernetes.io/serviceaccount/namespace`: More automatic but ties us to in-cluster deployments, harder to test locally
- Hard-coding namespace: Inflexible, requires rebuilds to change
- Keeping user input: Current approach, but error-prone and poor UX

### Decision 2: Fail fast on missing NAMESPACE

**Chosen**: Backend should refuse to start if `NAMESPACE` environment variable is not set

**Rationale**:
- Clear error at startup rather than runtime failure when namespace is needed
- Forces proper deployment configuration
- Easier to debug than silent fallback behavior

**Alternatives considered**:
- Default to "default" namespace: Could cause unexpected behavior, hides misconfiguration
- Warn but continue: Delays the error until namespace is actually needed

### Decision 3: Remove namespace from form state and submission payload

**Chosen**: Remove namespace state variable, validation, UI field, and exclude from submitted data

**Rationale**:
- Clean separation of concerns - namespace is backend config, not user input
- Simplifies form to single required field (API Key)
- Reduces form validation complexity

**Alternatives considered**:
- Keep field as read-only display: Adds clutter without value, users shouldn't need to see this
- Hide field but keep in payload: Confusing, why hide a required field?

## Risks / Trade-offs

**[Risk] Environment variable not set in deployment** → **Mitigation**: Backend should fail fast with a clear error message at startup. Add validation to deployment manifests or use required env var declarations in Kubernetes YAML.

**[Trade-off] Less flexible - can't change namespace without redeployment** → This is actually desirable. Namespace is infrastructure config, not user config. Requiring redeployment for namespace changes is appropriate and safer than runtime changes.

**[Trade-off] Local development requires setting NAMESPACE** → Developers need to set this environment variable when running locally. Document in README and provide example .env file or docker-compose configuration.

**[Risk] Existing deployments or tests may break** → **Mitigation**: This is a breaking change. Update deployment manifests, local dev instructions, and any integration tests that rely on the namespace field before deploying this change.
