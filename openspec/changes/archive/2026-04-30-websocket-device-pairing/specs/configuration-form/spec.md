## ADDED Requirements

### Requirement: Perform WebSocket handshake after successful provisioning
The configuration form SHALL perform a WebSocket handshake with the OpenClaw workspace after receiving a 200 OK status response.

#### Scenario: Handshake initiated on 200 OK
- **WHEN** the status endpoint returns HTTP 200 OK with a workspace URL
- **THEN** a WebSocket handshake SHALL be initiated before enabling the navigation button

#### Scenario: Gateway URL derived from workspace URL
- **WHEN** initiating the WebSocket handshake
- **THEN** the gateway URL SHALL be derived by replacing the HTTP(S) protocol with WS(S) and appending `/gateway` path

#### Scenario: Handshake uses device identity
- **WHEN** performing the WebSocket handshake
- **THEN** the client SHALL load or create a device identity for authentication

#### Scenario: Device token stored on successful handshake
- **WHEN** the WebSocket handshake succeeds
- **THEN** the device token SHALL be stored in browser localStorage with key `openclaw-device-token`

#### Scenario: Navigation enabled after successful handshake
- **WHEN** the WebSocket handshake completes successfully
- **THEN** the form button SHALL transition to "Go to OpenClaw UI" state and become clickable

### Requirement: Handle WebSocket handshake errors gracefully
The configuration form SHALL handle WebSocket handshake errors without blocking workspace access.

#### Scenario: Handshake error displays warning
- **WHEN** the WebSocket handshake fails
- **THEN** a warning alert SHALL be displayed indicating device pairing failed

#### Scenario: Navigation still enabled on handshake failure
- **WHEN** the WebSocket handshake fails
- **THEN** the form button SHALL still transition to "Go to OpenClaw UI" state
- **THEN** the user SHALL be able to navigate to the workspace despite pairing failure

#### Scenario: Handshake error logged to console
- **WHEN** the WebSocket handshake fails
- **THEN** the error details SHALL be logged to the browser console for debugging

### Requirement: Display handshake progress to user
The configuration form SHALL indicate handshake progress as part of the provisioning flow.

#### Scenario: Processing state continues during handshake
- **WHEN** the WebSocket handshake is in progress
- **THEN** the form button SHALL remain in "Processing" state with disabled interaction

#### Scenario: Handshake included in provisioning timeline
- **WHEN** the user observes the provisioning flow
- **THEN** the WebSocket handshake SHALL appear as a seamless part of the provisioning process
