# configuration-form Specification

## Purpose
TBD - created by archiving change claw-console-ui. Update Purpose after archive.
## Requirements
### Requirement: Form displays Gemini API Key input field
The configuration form SHALL display an input field labeled "Gemini API Key".

#### Scenario: API Key field is visible
- **WHEN** the Configuration page is displayed
- **THEN** a text input field labeled "Gemini API Key" is rendered

#### Scenario: API Key field masks input
- **WHEN** the user types into the Gemini API Key field
- **THEN** the entered text is displayed as masked characters (password input)

#### Scenario: User can enter API Key value
- **WHEN** the user types into the Gemini API Key field
- **THEN** the entered text is captured in the form state

### Requirement: Form displays Submit button
The configuration form SHALL display a button labeled "Submit".

#### Scenario: Submit button is visible
- **WHEN** the Configuration page is displayed
- **THEN** a button labeled "Submit" is rendered

#### Scenario: Submit button triggers form submission
- **WHEN** the user clicks the Submit button
- **THEN** the form data (Gemini API Key only) is processed

### Requirement: Form displays Instance Name input field
The configuration form SHALL display an input field labeled "Instance Name" that is mandatory and initially disabled with a default value.

#### Scenario: Instance Name field is visible
- **WHEN** the Configuration page is displayed
- **THEN** a text input field labeled "Instance Name" is rendered

#### Scenario: Instance Name field is disabled by default
- **WHEN** the Configuration page is displayed
- **THEN** the Instance Name field is disabled (non-editable)

#### Scenario: Instance Name field has default value
- **WHEN** the Configuration page is displayed
- **THEN** the Instance Name field is pre-populated with the value "claw"

#### Scenario: Instance Name field is required
- **WHEN** the form validation is performed
- **THEN** the Instance Name field MUST contain a non-empty value

### Requirement: Form validates required fields
The form SHALL validate that the Gemini API Key is provided before submission.

#### Scenario: Submit with empty API Key shows validation error
- **WHEN** the user clicks Submit with an empty API Key field
- **THEN** a validation error message is displayed indicating the API Key is required

#### Scenario: Submit with valid API Key proceeds
- **WHEN** the user clicks Submit with the API Key filled
- **THEN** the form data is accepted and processed without validation errors

### Requirement: Form submits configuration to backend API
The configuration form SHALL send a POST request to the backend API with the Gemini API Key and Instance Name when the Submit button is clicked.

#### Scenario: Successful submission request
- **WHEN** the user clicks the Submit button with valid form data
- **THEN** a POST request is sent to `/api/claw` with JSON payload containing `apiKey` and `instanceName` fields

#### Scenario: Submission includes instance name from form
- **WHEN** the form is submitted
- **THEN** the request payload includes the instance name value from the Instance Name field

### Requirement: Submit button displays loading state during provisioning
The Submit button SHALL be disabled with a "Processing" label and progress animation while waiting for provisioning to complete.

#### Scenario: Button disabled after submission
- **WHEN** the Submit button is clicked
- **THEN** the button becomes disabled immediately
- **THEN** the button label changes to "Processing"

#### Scenario: Button shows progress animation
- **WHEN** the button is in loading state
- **THEN** a spinner/progress indicator is displayed on the button

#### Scenario: Button remains disabled during status polling
- **WHEN** the client is polling the status endpoint
- **THEN** the Submit button remains disabled

### Requirement: Client polls provisioning status after submission
The configuration form SHALL poll the status endpoint every 1 second after receiving a 202 Accepted response from the submission request.

#### Scenario: Polling starts after 202 Accepted response
- **WHEN** the POST request to `/api/claw` returns HTTP 202 Accepted
- **THEN** the client SHALL begin polling GET `/api/claw/:instanceName/status` every 1 second

#### Scenario: Polling continues while status is pending
- **WHEN** the status endpoint returns HTTP 202 Accepted
- **THEN** the client SHALL continue polling after 1 second

#### Scenario: Polling stops on completion
- **WHEN** the status endpoint returns HTTP 200 OK
- **THEN** the client SHALL stop polling

#### Scenario: Polling stops on failure
- **WHEN** the status endpoint returns HTTP 500 or other error status
- **THEN** the client SHALL stop polling

#### Scenario: Polling uses instance name from form
- **WHEN** the client polls the status endpoint
- **THEN** the request URL includes the instance name from the form as the `:instanceName` parameter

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

### Requirement: Form displays errors for failed requests
The configuration form SHALL display error messages when API requests fail.

#### Scenario: Error displayed for failed submission
- **WHEN** the POST request to `/api/claw` fails with HTTP 4xx or 5xx status
- **THEN** an error message is displayed to the user
- **THEN** the Submit button is re-enabled

#### Scenario: Error displayed for failed status polling
- **WHEN** the GET request to `/api/claw/:instanceName/status` fails with HTTP 500 or network error
- **THEN** an error message is displayed to the user
- **THEN** the Submit button is re-enabled

#### Scenario: Error message is dismissible
- **WHEN** an error message is displayed
- **THEN** the user can dismiss the error message

#### Scenario: User can retry after error
- **WHEN** an error is displayed and dismissed
- **THEN** the Submit button is enabled and can be clicked again to retry

### Requirement: Form displays Namespace input field
The configuration form SHALL display a disabled input field labeled "Namespace" that is pre-populated with the value "xavier-claw".

#### Scenario: Namespace field is visible
- **WHEN** the Configuration page is displayed
- **THEN** a text input field labeled "Namespace" is rendered

#### Scenario: Namespace field is disabled
- **WHEN** the Configuration page is displayed
- **THEN** the Namespace field is disabled (non-editable)

#### Scenario: Namespace field has pre-filled value
- **WHEN** the Configuration page is displayed
- **THEN** the Namespace field is pre-populated with the value "xavier-claw"

#### Scenario: Namespace field value cannot be changed
- **WHEN** the user attempts to interact with the Namespace field
- **THEN** the field remains disabled and the value cannot be modified

### Requirement: Form submits namespace to backend API
The configuration form SHALL include the namespace field value in the POST request to the backend API when the Submit button is clicked.

#### Scenario: Submission includes namespace from form
- **WHEN** the form is submitted
- **THEN** the request payload includes the namespace value from the Namespace field

#### Scenario: Namespace sent with API Key and Instance Name
- **WHEN** the user clicks the Submit button with valid form data
- **THEN** the POST request includes `namespace`, `apiKey`, and `instanceName` fields in the JSON payload

