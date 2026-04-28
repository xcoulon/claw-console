## ADDED Requirements

### Requirement: Tracking uses instance name as identifier
The system SHALL use the instance name from the Claw configuration request as the primary identifier for tracking provisioning status, replacing UUID-based identifiers.

#### Scenario: Configuration request records instance name
- **WHEN** a Claw configuration request is submitted with an instance name
- **THEN** the system SHALL store the provisioning metadata using the instance name as the key

#### Scenario: Duplicate instance name returns existing configuration
- **WHEN** a configuration request is submitted with an instance name that already exists
- **THEN** the system SHALL return the existing configuration status without creating duplicates

#### Scenario: Instance name is used for status queries
- **WHEN** a client queries provisioning status
- **THEN** the client SHALL use the instance name in the URL path parameter

### Requirement: Status endpoint uses instance name parameter
The backend SHALL expose the status endpoint at `/api/claw/:instanceName/status` where `:instanceName` is the Claw instance name from the configuration request.

#### Scenario: Status query with valid instance name succeeds
- **WHEN** a GET request is made to `/api/claw/{instanceName}/status` with a valid instance name
- **THEN** the system SHALL return the provisioning status for that instance

#### Scenario: Status query with non-existent instance name returns 404
- **WHEN** a GET request is made to `/api/claw/{instanceName}/status` with an instance name that does not exist
- **THEN** the system SHALL return HTTP 404 with an error message

#### Scenario: Status response does not include signup ID
- **WHEN** a status query succeeds
- **THEN** the response SHALL NOT include a separate signup ID field
- **THEN** the instance name is the stable identifier

## REMOVED Requirements

### Requirement: ReconstructSignup for post-restart recovery
**Reason**: Instance name is now the stable identifier, making reconstruction unnecessary

**Migration**: Remove all calls to `ReconstructSignup()`. The tracking system now uses instance names directly, which remain stable across server restarts.
