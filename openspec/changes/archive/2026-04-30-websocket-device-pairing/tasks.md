## 1. Dependencies

- [x] 1.1 Add `@noble/ed25519` dependency to `ui/package.json`
- [x] 1.2 Run `npm install` to install the new dependency
- [x] 1.3 Verify `@noble/ed25519` is installed and available for import

## 2. Port Device Identity Module

- [x] 2.1 Create `ui/src/device-identity.ts` file
- [x] 2.2 Copy `StoredIdentity` and `DeviceIdentity` type definitions from claw-device-pairing
- [x] 2.3 Copy `STORAGE_KEY` constant (`openclaw-device-identity-v1`)
- [x] 2.4 Copy `base64UrlEncode` function for encoding bytes to base64url
- [x] 2.5 Copy `base64UrlDecode` function for decoding base64url to bytes
- [x] 2.6 Copy `bytesToHex` function for converting bytes to hexadecimal string
- [x] 2.7 Copy `fingerprintPublicKey` function for SHA-256 hashing of public key
- [x] 2.8 Copy `generateIdentity` function for Ed25519 key pair generation
- [x] 2.9 Copy `loadOrCreateDeviceIdentity` function with localStorage integration
- [x] 2.10 Copy `signDevicePayload` function for Ed25519 signature generation
- [x] 2.11 Update `loadOrCreateDeviceIdentity` to remove force regeneration flag (set `forceRegenerate = false`)
- [x] 2.12 Verify TypeScript compilation succeeds

## 3. Port WebSocket Handshake Module

- [x] 3.1 Create `ui/src/handshake.ts` file
- [x] 3.2 Import `DeviceIdentity`, `loadOrCreateDeviceIdentity`, and `signDevicePayload` from `./device-identity`
- [x] 3.3 Copy `ChallengeEvent` type definition
- [x] 3.4 Copy `ConnectRequest` type definition
- [x] 3.5 Copy `ConnectResponse` type definition
- [x] 3.6 Copy `SignaturePayloadParams` type definition
- [x] 3.7 Copy `ConnectParams` type definition
- [x] 3.8 Copy `HandshakeResult` type definition (export it)
- [x] 3.9 Copy `buildDeviceAuthPayload` function for signature payload construction
- [x] 3.10 Copy `buildConnectRequest` function for building signed connect request
- [x] 3.11 Copy `waitForChallenge` function with 10-second timeout
- [x] 3.12 Copy `waitForConnectResponse` function with 30-second timeout
- [x] 3.13 Copy `performHandshake` function (export it) for complete handshake flow
- [x] 3.14 Verify TypeScript compilation succeeds

## 4. Integrate Handshake into Configuration Form

- [x] 4.1 Import `performHandshake` and `HandshakeResult` from `../handshake` in `ConfigurationForm.tsx`
- [x] 4.2 Add state variable `deviceToken` (string) to store received device token
- [x] 4.3 Add state variable `handshakeWarning` (string) to store handshake error messages
- [x] 4.4 Create `deriveGatewayUrl` function to convert workspace URL to WebSocket gateway URL
- [x] 4.5 Update `pollStatus` to call handshake after receiving 200 OK response
- [x] 4.6 Extract workspace URL from 200 OK response data
- [x] 4.7 Derive gateway URL by replacing http(s) with ws(s) and appending `/gateway` path
- [x] 4.8 Call `performHandshake` with gateway URL and connection parameters
- [x] 4.9 Set connection parameters: `clientId: "claw-console"`, `clientVersion: "1.0.0"`, `mode: "web"`, `role: "user"`, `scopes: []`
- [x] 4.10 Handle successful handshake by storing `deviceToken` in localStorage with key `openclaw-device-token`
- [x] 4.11 Handle successful handshake by setting `provisioningUrl` state (enables navigation)
- [x] 4.12 Handle handshake errors by logging to console and setting `handshakeWarning` state
- [x] 4.13 Ensure `provisioningUrl` is set even on handshake failure (non-blocking error)
- [x] 4.14 Reset `isLoading` to false after handshake completes (success or failure)

## 5. Display Handshake Warnings

- [x] 5.1 Add PatternFly Alert component for handshake warnings (variant: "warning")
- [x] 5.2 Display warning alert when `handshakeWarning` is set
- [x] 5.3 Include warning message text in alert body
- [x] 5.4 Add informational text: "You can still access the workspace, but device pairing failed."
- [x] 5.5 Add AlertActionCloseButton to allow user to dismiss warning
- [x] 5.6 Clear `handshakeWarning` when alert is dismissed

## 6. Error Handling and Edge Cases

- [x] 6.1 Handle WebSocket connection errors in handshake (already in `performHandshake`)
- [x] 6.2 Handle challenge timeout (10 seconds) in handshake (already in `waitForChallenge`)
- [x] 6.3 Handle connect response timeout (30 seconds) in handshake (already in `waitForConnectResponse`)
- [x] 6.4 Handle malformed challenge or response messages (already in `performHandshake`)
- [x] 6.5 Verify handshake errors are caught and logged without blocking navigation
- [x] 6.6 Verify missing URL in 200 OK response is handled (existing error handling)

## 7. Build and Type Checking

- [x] 7.1 Run `npm run build` in `ui/` directory to verify TypeScript compilation
- [x] 7.2 Fix any TypeScript errors related to new imports or types
- [x] 7.3 Verify no ESLint warnings for unused imports or variables
- [x] 7.4 Verify build produces valid JavaScript output in `ui/dist/`

## 8. Manual Testing

- [ ] 8.1 Test complete flow: Submit form → Poll status → 200 OK → Handshake → Navigate
- [ ] 8.2 Verify device identity is created and stored in localStorage on first run
- [ ] 8.3 Verify device identity is reused from localStorage on subsequent runs
- [ ] 8.4 Verify device token is stored in localStorage after successful handshake
- [ ] 8.5 Verify gateway URL is correctly derived from workspace URL (HTTPS → WSS)
- [ ] 8.6 Verify "Processing" button state continues during handshake
- [ ] 8.7 Verify "Go to OpenClaw UI" button appears after successful handshake
- [ ] 8.8 Test error case: Simulate handshake failure (invalid gateway URL)
- [ ] 8.9 Verify warning alert is displayed on handshake failure
- [ ] 8.10 Verify navigation button still works despite handshake failure
- [ ] 8.11 Verify no console errors during successful handshake
- [ ] 8.12 Check browser localStorage for `openclaw-device-identity-v1` and `openclaw-device-token` keys
