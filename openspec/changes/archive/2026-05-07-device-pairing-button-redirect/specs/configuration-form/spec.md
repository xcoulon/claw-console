## MODIFIED Requirements

### Requirement: Button transitions to navigation state when provisioning completes
The Submit button SHALL become enabled with a "Go to Device Pairing" label when provisioning completes successfully.

#### Scenario: Button enabled after successful provisioning
- **WHEN** the status endpoint returns HTTP 200 OK with a workspace URL
- **THEN** the Submit button becomes enabled
- **THEN** the button label changes to "Go to Device Pairing"

#### Scenario: Button is clickable after provisioning
- **WHEN** the button shows "Go to Device Pairing"
- **THEN** clicking the button SHALL open the device pairing URL in a new browser tab

### Requirement: Form opens workspace URL in new tab
The configuration form SHALL construct the device pairing URL by replacing the `#token` fragment with `integration/device-pairing/pair-device` and open it in a new browser tab when the "Go to Device Pairing" button is clicked.

#### Scenario: Clicking button opens new tab
- **WHEN** the user clicks the "Go to Device Pairing" button
- **THEN** a new browser tab is opened

#### Scenario: New tab navigates to device pairing URL
- **WHEN** the new tab is opened
- **THEN** it navigates to the workspace URL with the `#token` fragment replaced by `integration/device-pairing/pair-device`

#### Scenario: URL transformation preserves base URL
- **WHEN** the server returns a workspace URL like `https://example.com/#token`
- **THEN** the device pairing URL SHALL be `https://example.com/integration/device-pairing/pair-device`

#### Scenario: Original tab remains on configuration form
- **WHEN** the device pairing URL is opened in a new tab
- **THEN** the original tab with the configuration form remains open
