## Context

ConfigurationForm component currently performs only client-side validation. The backend API endpoints (`POST /api/claw` and `GET /api/claw/:instanceName/status`) already exist and are fully implemented. This design adds client-side HTTP integration to complete the provisioning flow.

Current architecture: React SPA with PatternFly components, Go Echo backend serving both API and static files.

## Goals / Non-Goals

**Goals:**
- Integrate form submission with backend API
- Provide visual feedback during provisioning (loading state, progress indication)
- Poll provisioning status until completion
- Navigate user to provisioned workspace when ready
- Handle errors gracefully with user-friendly messages

**Non-Goals:**
- Modify backend API contracts (endpoints already finalized)
- Add authentication/authorization (future enhancement)
- Persist form state across page reloads
- Add retry logic for failed requests (manual retry via page reload is sufficient for MVP)

## Decisions

### HTTP Client: Native fetch API
**Decision**: Use browser's native `fetch` API instead of axios or other third-party libraries.

**Rationale**: 
- No additional dependencies (smaller bundle size)
- Modern browsers fully support fetch
- Sufficient for simple POST/GET requests
- PatternFly components don't prescribe HTTP client choice

**Alternative considered**: axios
- Pro: Simpler error handling, request cancellation
- Con: Additional dependency, unnecessary for this simple use case

### State Management: React useState Hooks
**Decision**: Use local component state with `useState` hooks for:
- `isLoading`: Boolean tracking submission/polling state
- `provisioningUrl`: String storing workspace URL from successful response
- `submissionError`: String storing error messages

**Rationale**:
- Simple state needs (no global state required)
- Follows existing codebase pattern
- Easy to reason about for small component

**Alternative considered**: useReducer for state machine
- Pro: More explicit state transitions
- Con: Overkill for 3 boolean states

### Polling Mechanism: setInterval with Cleanup
**Decision**: Use `setInterval` for 1-second polling, with cleanup in `useEffect` return function and after successful/failed completion.

**Rationale**:
- Simple timing mechanism
- Automatic cleanup prevents memory leaks
- Easy to cancel on component unmount or completion

**Key implementation details**:
- Store interval ID in ref (`useRef`) to enable cleanup from event handlers
- Clear interval on: component unmount, 200 OK response, error response, or 500 status
- Poll only after initial 202 Accepted response (not before)

**Alternative considered**: setTimeout with recursive calls
- Pro: More precise timing (doesn't compound delays)
- Con: More complex to implement, minimal benefit for 1-second interval

### Button State Machine
**Decision**: Manage button through 3 states:
1. **Idle**: Button enabled, label "Submit"
2. **Loading**: Button disabled, label "Processing" with PatternFly Spinner component
3. **Success**: Button enabled, label "Go to OpenClaw UI", click opens new tab

**Rationale**:
- Clear visual feedback for each stage
- Prevents duplicate submissions (disabled during loading)
- Obvious next action after completion (navigation)

**Implementation**: 
- State derived from `isLoading` and `provisioningUrl` values
- PatternFly `Button` component with `isDisabled` and `icon` props
- `window.open(provisioningUrl, '_blank')` for navigation

### Error Handling
**Decision**: Display errors using PatternFly `Alert` component with danger variant, positioned above form.

**Rationale**:
- Consistent with existing validation error pattern in component
- Highly visible (danger color, positioned prominently)
- Dismissible (user can close alert and retry)

**Error scenarios handled**:
- Network errors (fetch rejection)
- HTTP 4xx/5xx responses from POST or status endpoints
- Timeout after 5 minutes of polling (safety fallback)
- Missing URL in 200 OK response (unexpected but defensive)

## Risks / Trade-offs

**[Risk]** Polling continues indefinitely if server never returns 200/500
→ **Mitigation**: Add 5-minute timeout, clear interval and show error if exceeded

**[Risk]** User closes tab during provisioning, loses tracking
→ **Mitigation**: Instance name is stable identifier - user can navigate back to form and resubmit (backend is idempotent)

**[Risk]** Network interruption during polling breaks flow
→ **Mitigation**: Display error alert, user can refresh page and resubmit (backend reconciles partial state)

**[Trade-off]** 1-second polling interval may feel slow for fast provisioning
→ **Accepted**: Backend provisioning typically takes 30+ seconds, 1-second latency is acceptable

**[Trade-off]** No visual progress indicator beyond spinner
→ **Accepted**: Backend doesn't provide granular progress (only pending/provisioning/completed states), so progress bar would be fake

## Migration Plan

No migration required - this is a frontend-only change adding new behavior. Backend API is already deployed and operational.

Deployment: Standard frontend build and deploy process (`npm run build`, static files served by backend).

Rollback: If critical issues discovered, revert `ConfigurationForm.tsx` to previous commit. Backend remains functional.
