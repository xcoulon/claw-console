# device-identity Specification

## Purpose
Device identity management for cryptographic authentication of browser clients with OpenClaw workspaces.

## Requirements

### Requirement: Generate Ed25519 key pair for device identity
The system SHALL generate a unique Ed25519 cryptographic key pair for device authentication when no existing identity is found.

#### Scenario: First-time identity generation
- **WHEN** no device identity exists in localStorage
- **THEN** a new Ed25519 key pair SHALL be generated using `@noble/ed25519`

#### Scenario: Key pair includes public and private keys
- **WHEN** a new key pair is generated
- **THEN** the identity SHALL include both a 32-byte public key and a 32-byte private key

#### Scenario: Device ID derived from public key fingerprint
- **WHEN** a new key pair is generated
- **THEN** the device ID SHALL be the SHA-256 hash of the public key encoded as hexadecimal

### Requirement: Store device identity in browser localStorage
The system SHALL persist device identity in browser localStorage to enable reuse across sessions.

#### Scenario: Identity stored with version metadata
- **WHEN** a device identity is generated
- **THEN** it SHALL be stored in localStorage with key `openclaw-device-identity-v1`
- **THEN** the stored data SHALL include version number, deviceId, publicKey, privateKey, and createdAtMs fields

#### Scenario: Keys encoded as base64url
- **WHEN** device identity is stored
- **THEN** public and private keys SHALL be encoded in base64url format (URL-safe, no padding)

#### Scenario: Identity persists across browser sessions
- **WHEN** the browser is closed and reopened
- **THEN** the stored device identity SHALL remain accessible from localStorage

### Requirement: Load existing device identity from storage
The system SHALL load and validate device identity from localStorage when it exists.

#### Scenario: Existing identity loaded successfully
- **WHEN** localStorage contains a valid device identity
- **THEN** the system SHALL load and return the existing identity without generating a new one

#### Scenario: Device ID validation on load
- **WHEN** an existing identity is loaded from storage
- **THEN** the system SHALL verify that the stored deviceId matches the SHA-256 fingerprint of the publicKey

#### Scenario: Device ID updated if fingerprint mismatch
- **WHEN** the stored deviceId does not match the public key fingerprint
- **THEN** the deviceId SHALL be recalculated from the publicKey and updated in storage

#### Scenario: Invalid identity regenerated
- **WHEN** localStorage contains malformed or incomplete identity data
- **THEN** a new device identity SHALL be generated and stored

### Requirement: Sign authentication payloads with device private key
The system SHALL provide cryptographic signing of authentication payloads using the device private key.

#### Scenario: Payload signed with Ed25519
- **WHEN** a payload string is provided for signing
- **THEN** the system SHALL sign it using Ed25519 signature algorithm with the device private key

#### Scenario: Signature encoded as base64url
- **WHEN** a payload is signed
- **THEN** the signature SHALL be returned as a base64url-encoded string

#### Scenario: Signature verifiable with public key
- **WHEN** a payload is signed with the private key
- **THEN** the signature SHALL be verifiable using the corresponding public key

### Requirement: Provide device identity export function
The system SHALL provide a function to retrieve the current device identity for use in authentication flows.

#### Scenario: Identity export includes all required fields
- **WHEN** device identity is requested
- **THEN** the returned identity SHALL include deviceId, publicKey, and privateKey fields

#### Scenario: Identity export creates new identity if none exists
- **WHEN** device identity is requested and no identity exists in storage
- **THEN** a new identity SHALL be generated, stored, and returned
