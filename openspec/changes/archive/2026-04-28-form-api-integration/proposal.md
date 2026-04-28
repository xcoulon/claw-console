## Why

The Configuration form currently lacks backend integration. Users can fill out the form, but submission does nothing beyond client-side validation. To enable actual Claw workspace provisioning, the form must send configuration requests to the backend API, track provisioning progress via status polling, and navigate users to their provisioned workspace once ready.

## What Changes

- Form submission sends POST request to `/api/claw` endpoint with instance name and API key
- Submit button transitions through states: enabled → disabled with "Processing" label and progress animation → enabled with "Go to OpenClaw UI" label
- Client polls `/api/claw/:instanceName/status` endpoint every 1 second after receiving 202 Accepted response
- Polling continues while server responds with 202 Accepted status
- Polling stops when server responds with 200 OK status
- URL extracted from 200 OK response payload
- Final button click opens new browser tab navigating to the OpenClaw workspace URL

## Capabilities

### New Capabilities
<!-- No new capabilities - this modifies existing configuration-form behavior -->

### Modified Capabilities
- `configuration-form`: Add backend API integration with form submission handling, loading states, status polling, and navigation to provisioned workspace URL

## Impact

- `ui/src/components/ConfigurationForm.tsx`: Add HTTP client calls, state management for loading/success states, polling logic with setInterval, button state transitions, and window.open navigation
- API contracts: Relies on existing `/api/claw` POST endpoint and `/api/claw/:instanceName/status` GET endpoint
