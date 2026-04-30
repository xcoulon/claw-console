# websocket-handshake Specification

## Purpose
WebSocket connection establishment and challenge-response authentication protocol for OpenClaw workspace access.

## Requirements

### Requirement: Establish WebSocket connection to gateway
The system SHALL establish a WebSocket connection to the OpenClaw gateway URL.

#### Scenario: WebSocket connection opened
- **WHEN** handshake is initiated with a gateway URL
- **THEN** a WebSocket connection SHALL be opened to the specified URL

#### Scenario: Gateway URL derived from workspace URL
- **WHEN** workspace URL uses HTTPS protocol
- **THEN** gateway WebSocket URL SHALL use WSS protocol with `/gateway` path appended

#### Scenario: HTTP workspace URL uses WS protocol
- **WHEN** workspace URL uses HTTP protocol
- **THEN** gateway WebSocket URL SHALL use WS protocol with `/gateway` path appended

#### Scenario: Connection error handling
- **WHEN** WebSocket connection fails to open
- **THEN** the handshake SHALL reject with a connection error

### Requirement: Wait for server challenge event
The system SHALL wait for a `connect.challenge` event from the server after WebSocket connection opens.

#### Scenario: Challenge event received
- **WHEN** WebSocket connection opens successfully
- **THEN** the client SHALL wait for a message with type `event` and event name `connect.challenge`

#### Scenario: Challenge includes nonce
- **WHEN** challenge event is received
- **THEN** the payload SHALL include a `nonce` string and `ts` timestamp

#### Scenario: Challenge timeout
- **WHEN** no challenge event is received within 10 seconds
- **THEN** the handshake SHALL reject with a timeout error

#### Scenario: Malformed challenge rejected
- **WHEN** an invalid or malformed challenge event is received
- **THEN** the handshake SHALL reject with a parse error

### Requirement: Build signed connect request
The system SHALL build a connect request with device authentication signature using the challenge nonce.

#### Scenario: Connect request includes device identity
- **WHEN** challenge nonce is received
- **THEN** a connect request SHALL be built including device ID, public key, and signature

#### Scenario: Signature payload format
- **WHEN** building the signature payload
- **THEN** the payload SHALL be a pipe-delimited string: `v2|deviceId|clientId|clientMode|role|scopes|signedAtMs|token|nonce`

#### Scenario: Payload signed with device private key
- **WHEN** signature payload is constructed
- **THEN** it SHALL be signed using the device private key with Ed25519 algorithm

#### Scenario: Connect request includes protocol negotiation
- **WHEN** building connect request
- **THEN** it SHALL include `minProtocol: 3` and `maxProtocol: 3` fields

#### Scenario: Connect request includes client metadata
- **WHEN** building connect request
- **THEN** it SHALL include client id, version, platform, and mode fields

#### Scenario: Connect request includes role and scopes
- **WHEN** building connect request
- **THEN** it SHALL include role set to "user" and scopes array

#### Scenario: Connect request includes locale and userAgent
- **WHEN** building connect request
- **THEN** it SHALL include browser locale and constructed userAgent string

### Requirement: Send connect request and wait for response
The system SHALL send the signed connect request to the server and wait for the response.

#### Scenario: Connect request sent after challenge
- **WHEN** connect request is built
- **THEN** it SHALL be serialized to JSON and sent via WebSocket

#### Scenario: Response matched by request ID
- **WHEN** waiting for connect response
- **THEN** only messages with type `res` and matching request ID SHALL be considered

#### Scenario: Response timeout
- **WHEN** no response is received within 30 seconds
- **THEN** the handshake SHALL reject with a timeout error

#### Scenario: Malformed response rejected
- **WHEN** an invalid or malformed response is received
- **THEN** the handshake SHALL reject with a parse error

### Requirement: Handle connect response
The system SHALL process the connect response and extract authentication details or error information.

#### Scenario: Successful response includes device token
- **WHEN** connect response has `ok: true`
- **THEN** the response payload SHALL include an `auth.deviceToken` field

#### Scenario: Successful response includes protocol version
- **WHEN** connect response is successful
- **THEN** the payload SHALL include the negotiated `protocol` version

#### Scenario: Successful response includes server metadata
- **WHEN** connect response is successful
- **THEN** the payload SHALL include `server.version` and `server.connId` fields

#### Scenario: Successful response includes role and scopes
- **WHEN** connect response is successful
- **THEN** the payload SHALL include `auth.role` and `auth.scopes` confirming granted permissions

#### Scenario: Error response includes error code
- **WHEN** connect response has `ok: false`
- **THEN** the response SHALL include an `error.code` field

#### Scenario: Error response includes error message
- **WHEN** connect response is an error
- **THEN** the response SHALL include an `error.message` describing the failure

#### Scenario: Error response with details
- **WHEN** connect response includes error details
- **THEN** the `error.details` field MAY include additional `code` and `reason` fields

### Requirement: Return handshake result
The system SHALL return the handshake result including device token and connection details.

#### Scenario: Result includes device token
- **WHEN** handshake succeeds
- **THEN** the result SHALL include the `deviceToken` from the response

#### Scenario: Result includes protocol version
- **WHEN** handshake succeeds
- **THEN** the result SHALL include the negotiated `protocol` version

#### Scenario: Result includes server details
- **WHEN** handshake succeeds
- **THEN** the result SHALL include `server.version` and `server.connId`

#### Scenario: Result includes granted permissions
- **WHEN** handshake succeeds
- **THEN** the result SHALL include the granted `role` and `scopes` arrays

#### Scenario: Handshake failure rejects promise
- **WHEN** handshake fails at any step
- **THEN** the handshake promise SHALL reject with a descriptive error
