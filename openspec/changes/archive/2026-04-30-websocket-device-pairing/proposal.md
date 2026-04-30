## Why

When OpenClaw workspace provisioning completes (200 OK response), the client needs to establish a secure, persistent connection with the OpenClaw instance using WebSocket. This connection requires device identity verification through a cryptographic handshake, enabling trusted device authentication and session management for the workspace.

## What Changes

- Port device identity management from `claw-device-pairing` project (`device-identity.ts`)
- Port WebSocket handshake logic from `claw-device-pairing` project (`handshake.ts`)
- Add `@noble/ed25519` dependency for Ed25519 cryptographic signing
- Integrate WebSocket handshake into Configuration form after receiving 200 OK status
- Store device identity in browser localStorage for persistent device authentication
- Store device token received from OpenClaw handshake for future sessions

## Capabilities

### New Capabilities
- `device-identity`: Device identity generation, storage, and cryptographic signing using Ed25519 key pairs
- `websocket-handshake`: WebSocket connection establishment with challenge-response authentication protocol

### Modified Capabilities
- `configuration-form`: Add WebSocket device pairing after successful provisioning (200 OK status)

## Impact

- `ui/src/` - New files: `device-identity.ts`, `handshake.ts` (ported from claw-device-pairing)
- `ui/src/components/ConfigurationForm.tsx` - Integrate handshake call after provisioning completes
- `ui/package.json` - Add `@noble/ed25519` dependency for cryptographic operations
- Browser localStorage - Stores device identity with key `openclaw-device-identity-v1`
- Browser localStorage - Stores device token from successful handshake
- Network - WebSocket connection to OpenClaw gateway URL (derived from workspace URL)
