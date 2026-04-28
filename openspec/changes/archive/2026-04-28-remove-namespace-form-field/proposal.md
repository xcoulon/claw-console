## Why

The backend server should automatically know which Kubernetes namespace it's running in rather than requiring users to manually enter it in the configuration form. This simplifies the user experience, reduces configuration errors, and aligns with Kubernetes best practices where pods know their runtime context.

## What Changes

- Remove the "Namespace" input field from the configuration form UI
- Backend reads the namespace value from the `NAMESPACE` environment variable instead of the form submission
- Update form validation to only require the Gemini API Key field
- Remove namespace from the form state and submission payload

## Capabilities

### New Capabilities
<!-- No new capabilities being introduced -->

### Modified Capabilities

- `configuration-form`: Remove namespace input field and validation requirements
- `golang-backend`: Add environment variable-based namespace configuration

## Impact

- **UI Component**: `ui/src/components/ConfigurationForm.tsx` - remove namespace field, update validation
- **Backend Configuration**: Backend code that processes form submissions - read namespace from environment instead
- **Deployment**: Kubernetes manifests or deployment configs need to set the `NAMESPACE` environment variable
