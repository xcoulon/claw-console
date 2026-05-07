## Context

The configuration form currently displays a success message when Claw deployment completes (200 OK response), but doesn't provide a clear next step for users to proceed to device pairing. The form needs to transform the submit button into an actionable navigation element that directs users to the device pairing flow.

The current implementation:
- Polls the status endpoint after submission
- Updates button states (Processing → Go to OpenClaw UI)
- Opens the workspace URL in a new tab when clicked

This change modifies the button label and URL construction logic to direct users specifically to the device pairing page within the workspace.

## Goals / Non-Goals

**Goals:**
- Transform submit button to "Go to Device Pairing" label when provisioning completes successfully
- Construct device pairing URL by replacing `#token` fragment with `integration/device-pairing/pair-device`
- Maintain existing status polling and error handling behavior
- Keep the change isolated to ConfigurationForm.tsx component

**Non-Goals:**
- Modifying the backend API response format
- Changing the status polling mechanism or frequency
- Adding new validation or error handling beyond what exists
- Implementing device pairing functionality itself (only navigation to it)

## Decisions

### Decision 1: URL Construction Strategy
**Choice**: String replacement of `#token` fragment with `integration/device-pairing/pair-device`

**Rationale**: The workspace URL returned by the server contains a `#token` fragment that needs to be replaced with a specific path to reach the device pairing page. Using simple string replacement is straightforward and matches the predictable URL structure.

**Alternatives Considered**:
- Parse URL and reconstruct: More robust but unnecessary complexity for a known URL structure
- Request separate device pairing URL from backend: Requires API changes and adds server dependency

**Implementation**: Use JavaScript's `String.replace()` method to transform the URL before opening the new tab.

### Decision 2: Button State Management
**Choice**: Reuse existing button state logic, only changing the final label

**Rationale**: The current implementation already handles button state transitions (enabled → processing → navigation). We only need to update the final label from "Go to OpenClaw UI" to "Go to Device Pairing" without changing the state machine.

**Alternatives Considered**:
- Add separate state for device pairing: Unnecessary overhead for a simple label change
- Create new button component: Over-engineering for a one-line change

**Implementation**: Update the conditional button label in the existing render logic.

## Risks / Trade-offs

**[Risk]**: URL format changes breaking the transformation  
**Mitigation**: The `#token` fragment is part of the workspace URL contract. If the format changes, we can add validation or fallback logic. For now, simple replacement is sufficient given the controlled URL structure.

**[Risk]**: Users expecting to go directly to workspace UI  
**Mitigation**: The new label "Go to Device Pairing" clearly indicates the destination. This is intentional UX improvement to guide users through the setup flow.

**[Trade-off]**: String replacement is less robust than URL parsing  
**Acceptance**: The predictable URL structure makes this acceptable. If URL complexity increases in the future, we can refactor to use URL parsing.
