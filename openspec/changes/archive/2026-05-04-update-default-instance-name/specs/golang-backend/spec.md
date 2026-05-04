## MODIFIED Requirements

### Requirement: Configuration API accepts API Key and Instance Name
The backend configuration API SHALL accept the Gemini API Key and Instance Name in the request payload, but not the namespace.

#### Scenario: Configuration request with API Key and Instance Name succeeds
- **WHEN** a configuration request is submitted with the API Key and Instance Name fields
- **THEN** the backend SHALL accept and process the request successfully

#### Scenario: Configuration request without Instance Name uses default value
- **WHEN** a configuration request is submitted with only the API Key field (missing Instance Name)
- **THEN** the backend SHALL use "claw" as the default instance name value

#### Scenario: Configuration request with namespace is ignored
- **WHEN** a configuration request includes a namespace field in the payload
- **THEN** the backend SHALL ignore the namespace field and use the environment variable value instead

#### Scenario: Backend validates Instance Name format
- **WHEN** a configuration request includes an Instance Name with invalid format (e.g., uppercase, spaces, special characters)
- **THEN** the backend SHALL return HTTP 400 with a validation error message

#### Scenario: Backend uses Instance Name for resource creation
- **WHEN** the backend processes a configuration request
- **THEN** the backend SHALL use the instance name from the request payload (or default "claw") when creating Kubernetes resources
