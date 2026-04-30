## Context

ConfigurationForm successfully provisions OpenClaw workspaces and receives a workspace URL when provisioning completes (200 OK response). However, the client does not establish a WebSocket connection to the workspace or perform device authentication.

The `claw-device-pairing` project contains proven implementations of device identity management and WebSocket handshake protocols that can be ported directly. These implementations use Ed25519 cryptographic signatures for secure device authentication.

Current flow: Form submission → API call → Status polling → 200 OK with URL → Navigate to workspace

Desired flow: Form submission → API call → Status polling → 200 OK with URL → WebSocket handshake → Store device token → Navigate to workspace

## Goals / Non-Goals

**Goals:**
- Port existing device identity and handshake implementations from `claw-device-pairing` project
- Perform WebSocket handshake after receiving 200 OK status response
- Generate and persist device identity in browser localStorage for future sessions
- Store device token from successful handshake for authenticated workspace access
- Integrate seamlessly into existing provisioning flow without disrupting UX

**Non-Goals:**
- Modify WebSocket handshake protocol (use existing implementation as-is)
- Add manual device pairing UI (automatic pairing only)
- Support multiple device identities (single identity per browser)
- Implement device revocation or management features
- Add authentication token acquisition (uses existing auth from backend)

## Decisions

### Cryptographic Library: @noble/ed25519
**Decision**: Use `@noble/ed25519` v3.x for Ed25519 key pair generation and signing.

**Rationale**:
- Already used in `claw-device-pairing` project (proven implementation)
- Pure JavaScript, no native dependencies (works in all modern browsers)
- Small bundle size (~10KB minified)
- Modern async API with TypeScript support
- Industry-standard Ed25519 signature scheme

**Alternative considered**: Web Crypto API
- Pro: Native browser support, no dependency
- Con: Limited Ed25519 support (not widely available in browsers), more complex API

### Device Identity Storage: localStorage
**Decision**: Store device identity (device ID, public key, private key) in browser localStorage with key `openclaw-device-identity-v1`.

**Rationale**:
- Persists across browser sessions
- Synchronous API for simple read/write
- Widely supported in all modern browsers
- Same approach as `claw-device-pairing` (consistency)

**Storage format**:
```json
{
  "version": 1,
  "deviceId": "sha256-fingerprint-of-public-key",
  "publicKey": "base64url-encoded",
  "privateKey": "base64url-encoded",
  "createdAtMs": 1234567890
}
```

**Alternative considered**: IndexedDB
- Pro: More storage space, supports structured data
- Con: Async API adds complexity, overkill for single key-value pair

### WebSocket Gateway URL Derivation
**Decision**: Derive WebSocket gateway URL from workspace URL returned in 200 OK response.

**Approach**: Replace HTTP(S) protocol with WS(S).
- `https://workspace.example.com` → `wss://workspace.example.com`
- `http://localhost:8080` → `ws://localhost:8080`

**Rationale**:
- Simple transformation, no additional backend endpoint needed
- Consistent with OpenClaw architecture
- Handles both HTTP/HTTPS environments (development/production)

**Alternative considered**: Include gateway URL in 200 OK response
- Pro: More explicit, flexible routing
- Con: Requires backend changes, adds API complexity

### Handshake Integration Point
**Decision**: Perform handshake in `pollStatus` function after receiving 200 OK response, before setting `provisioningUrl` state.

**Flow**:
1. Receive 200 OK status with workspace URL
2. Derive WebSocket gateway URL from workspace URL
3. Call `performHandshake()` to establish connection and authenticate device
4. Store device token in localStorage
5. Set `provisioningUrl` state (enables navigation button)

**Rationale**:
- User sees "Processing" button during handshake (seamless UX)
- Handshake errors handled like provisioning errors (consistent error handling)
- Device is authenticated before user navigates to workspace
- No additional loading states needed

**Alternative considered**: Perform handshake after user clicks "Go to OpenClaw UI"
- Pro: Faster perceived provisioning completion
- Con: User might navigate before device is authenticated, awkward error handling

### Error Handling Strategy
**Decision**: Treat handshake failures as non-blocking warnings, allow navigation to workspace even if handshake fails.

**Behavior**:
- Handshake success: Store device token, log success, enable navigation
- Handshake failure: Log error to console, show warning alert (non-dismissive), still enable navigation

**Rationale**:
- Workspace may still be accessible without device token (degraded mode)
- User can manually retry pairing from workspace UI
- Avoids blocking user from accessing their provisioned workspace
- Provides better UX than hard failure

**Alternative considered**: Block navigation on handshake failure
- Pro: Ensures device is always paired before access
- Con: Frustrating UX if handshake fails due to network issues, user cannot proceed

### Device Token Storage
**Decision**: Store device token in localStorage with key `openclaw-device-token`.

**Rationale**:
- Persists across sessions for seamless re-authentication
- Separate from device identity (token can be revoked/refreshed without regenerating keys)
- Easily accessible for future workspace connections

## Risks / Trade-offs

**[Risk]** Private key stored in localStorage is accessible to XSS attacks
→ **Mitigation**: Accept risk for MVP (same as claw-device-pairing). Consider secure key storage (Web Crypto API non-extractable keys) in future. Note: Device pairing is not user authentication - stolen device identity requires physical access to browser.

**[Risk]** Handshake adds latency to provisioning flow (WebSocket connect + challenge + response)
→ **Mitigation**: Typical handshake takes <500ms. User sees "Processing" button during handshake, perceived as part of provisioning. Acceptable for MVP.

**[Risk]** WebSocket handshake failure prevents device pairing
→ **Mitigation**: Non-blocking error handling allows user to proceed. User can retry pairing from workspace UI.

**[Risk]** Gateway URL derivation may not work for all deployment environments
→ **Mitigation**: Works for standard deployments (same origin). If custom routing needed, backend can include gateway URL in status response (future enhancement).

**[Trade-off]** Porting code from `claw-device-pairing` means duplicating logic across projects
→ **Accepted**: Short-term duplication acceptable. Long-term: extract to shared npm package.

**[Trade-off]** Handshake happens before navigation, adding perceived latency
→ **Accepted**: Better UX than post-navigation pairing (no modal interruption in workspace). Typical <500ms latency is acceptable.

## Migration Plan

**Deployment**:
1. Add `@noble/ed25519` dependency to `ui/package.json`
2. Port `device-identity.ts` and `handshake.ts` to `ui/src/`
3. Integrate handshake into `ConfigurationForm` component
4. Build and deploy frontend (standard process)
5. No backend changes required (uses existing OpenClaw gateway)

**Rollback**:
- Revert `ConfigurationForm.tsx` changes
- Remove handshake integration (form returns to previous navigation-only behavior)
- Device identities in localStorage are harmless (no cleanup needed)

**Compatibility**:
- New frontend works with all OpenClaw instances (backward compatible)
- Old frontend without handshake continues to work (forward compatible)
- No breaking changes to API contracts

## Open Questions

None - implementation is straightforward port of existing, proven code.
