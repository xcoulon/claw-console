# golang-backend Specification

## Purpose
Backend implementation with Golang API server and Kubernetes integration.
## Requirements
### Requirement: Backend directory structure
The system SHALL include a complete Golang backend directory structure copied from claw-console, consisting of `cmd/` for application entry points and `internal/` for backend packages.

#### Scenario: cmd directory exists with entry points
- **WHEN** the backend is imported
- **THEN** the `cmd/` directory SHALL exist at the project root
- **THEN** the `cmd/` directory SHALL contain application entry point subdirectories

#### Scenario: internal directory exists with backend packages
- **WHEN** the backend is imported
- **THEN** the `internal/` directory SHALL exist at the project root
- **THEN** the `internal/` directory SHALL contain backend packages and business logic

### Requirement: Go module configuration
The system SHALL include Go module files (`go.mod` and `go.sum`) with the correct module path for claw-console.

#### Scenario: go.mod exists with correct module path
- **WHEN** the Go module configuration is imported
- **THEN** `go.mod` SHALL exist at the project root
- **THEN** the module path in `go.mod` SHALL be `github.com/xcoulon/claw-console`

#### Scenario: go.sum exists with dependency checksums
- **WHEN** the Go module configuration is imported
- **THEN** `go.sum` SHALL exist at the project root
- **THEN** `go.sum` SHALL contain dependency checksums from claw-console

### Requirement: Build configuration files
The system SHALL include build configuration files (`Makefile` and `Containerfile`) for local development and containerized builds.

#### Scenario: Makefile exists for build automation
- **WHEN** build configuration is imported
- **THEN** `Makefile` SHALL exist at the project root
- **THEN** `Makefile` SHALL contain targets for building the backend

#### Scenario: Containerfile exists for container builds
- **WHEN** build configuration is imported
- **THEN** `Containerfile` SHALL exist at the project root
- **THEN** `Containerfile` SHALL contain instructions for building a container image

### Requirement: Import path updates
The system SHALL update all import statements in Go source files to reference the claw-console module path instead of claw-console.

#### Scenario: Go imports reference claw-console
- **WHEN** Go source files are copied
- **THEN** all internal package imports SHALL use `github.com/xcoulon/claw-console/internal/...` paths
- **THEN** no imports SHALL reference the claw-console module path

### Requirement: Build verification
The system SHALL verify that the Golang backend builds successfully after import.

#### Scenario: Go build succeeds
- **WHEN** the backend import is complete
- **THEN** running `go build ./cmd/...` SHALL complete without errors
- **THEN** all Go modules SHALL be properly resolved

#### Scenario: Container build succeeds
- **WHEN** the backend import is complete
- **THEN** building the container image SHALL complete without errors
- **THEN** the container image SHALL include the built backend binary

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

### Requirement: Status endpoint uses instance name parameter
The backend SHALL expose the status endpoint at `/api/claw/:instanceName/status` where `:instanceName` is the Claw instance name from the configuration request.

#### Scenario: Status query with valid instance name succeeds
- **WHEN** a GET request is made to `/api/claw/{instanceName}/status` with a valid instance name
- **THEN** the system SHALL return the provisioning status for that instance

#### Scenario: Status query validates instance name format
- **WHEN** a GET request is made to `/api/claw/{instanceName}/status` with an invalid instance name
- **THEN** the system SHALL return HTTP 400 with a validation error message

#### Scenario: Status response uses instance name identifier
- **WHEN** a status query succeeds
- **THEN** the response SHALL include the instance name as the identifier
- **THEN** the instance name is the stable identifier across server restarts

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

