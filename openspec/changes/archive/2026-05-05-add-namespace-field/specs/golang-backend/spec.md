## ADDED Requirements

### Requirement: Configuration API accepts namespace field
The backend configuration API SHALL accept the namespace field in the request payload alongside the API Key and Instance Name.

#### Scenario: Configuration request with namespace field succeeds
- **WHEN** a configuration request is submitted with the namespace, API Key, and Instance Name fields
- **THEN** the backend SHALL accept and process the request successfully

#### Scenario: Configuration request includes namespace in JSON payload
- **WHEN** a POST request is sent to `/api/claw` with a JSON payload
- **THEN** the payload SHALL include a `namespace` field in addition to `apiKey` and `instanceName`

#### Scenario: Backend uses request namespace for resource creation
- **WHEN** the backend processes a configuration request with a namespace field
- **THEN** the backend SHALL use the namespace field value for creating Kubernetes resources (Secret and Claw CR)
- **THEN** the backend SHALL NOT read the NAMESPACE environment variable

#### Scenario: Backend accepts namespace without pre-validation
- **WHEN** a configuration request includes a namespace field
- **THEN** the backend SHALL accept the field without validating namespace existence
- **THEN** the backend SHALL pass the namespace to Kubernetes client operations

### Requirement: Backend does not require NAMESPACE environment variable
The backend SHALL NOT require the NAMESPACE environment variable at startup and SHALL NOT validate or read this environment variable.

#### Scenario: Backend starts without NAMESPACE environment variable
- **WHEN** the backend starts without the NAMESPACE environment variable set
- **THEN** the backend SHALL start successfully without errors

#### Scenario: Backend ignores NAMESPACE environment variable if present
- **WHEN** the backend starts with NAMESPACE environment variable set
- **THEN** the backend SHALL ignore the environment variable value
- **THEN** the backend SHALL use the namespace from request payloads instead
