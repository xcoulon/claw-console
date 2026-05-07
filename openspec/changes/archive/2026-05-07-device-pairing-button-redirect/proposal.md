## Why

When Claw deployment completes successfully (200 OK response), users need a clear path to proceed to device pairing. Currently, the configuration form shows a success message but doesn't provide an actionable next step, leaving users uncertain about how to continue the setup flow.

## What Changes

- Update the configuration form to transform the submit button into a "Go to Device Pairing" action button when a 200 OK response is received
- Construct the device pairing URL by taking the server-provided URL and replacing the `#token` path fragment with `integration/device-pairing/pair-device`
- Maintain the current success messaging while adding this new navigation capability

## Capabilities

### New Capabilities
<!-- No new capabilities being introduced -->

### Modified Capabilities
- `configuration-form`: Add button transformation and URL construction logic for successful deployment completion

## Impact

- **Frontend**: ConfigurationForm.tsx component will need state management for button transformation and URL construction logic
- **User Experience**: Streamlines the user journey from configuration submission to device pairing
- **No Breaking Changes**: Extends existing behavior without removing current functionality
