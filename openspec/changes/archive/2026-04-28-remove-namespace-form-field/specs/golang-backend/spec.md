## ADDED Requirements

### Requirement: Backend reads namespace from environment variable
The backend SHALL read the Kubernetes namespace from the NAMESPACE environment variable at startup.

#### Scenario: Backend starts successfully with NAMESPACE set
- **WHEN** the backend starts with NAMESPACE environment variable set to a valid value
- **THEN** the backend SHALL use that namespace value for Kubernetes operations

#### Scenario: Backend fails to start when NAMESPACE is not set
- **WHEN** the backend starts without the NAMESPACE environment variable set
- **THEN** the backend SHALL exit with a clear error message indicating NAMESPACE is required

#### Scenario: Backend fails to start when NAMESPACE is empty
- **WHEN** the backend starts with NAMESPACE environment variable set to an empty string
- **THEN** the backend SHALL exit with a clear error message indicating NAMESPACE cannot be empty

### Requirement: Configuration API accepts only API Key
The backend configuration API SHALL accept only the Gemini API Key in the request payload, not the namespace.

#### Scenario: Configuration request without namespace succeeds
- **WHEN** a configuration request is submitted with only the API Key field
- **THEN** the backend SHALL accept and process the request successfully

#### Scenario: Configuration request with namespace is ignored
- **WHEN** a configuration request includes a namespace field in the payload
- **THEN** the backend SHALL ignore the namespace field and use the environment variable value instead
