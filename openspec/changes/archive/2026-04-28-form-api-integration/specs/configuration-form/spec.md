## ADDED Requirements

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
The Submit button SHALL become enabled with a "Go to OpenClaw UI" label when provisioning completes successfully.

#### Scenario: Button enabled after successful provisioning
- **WHEN** the status endpoint returns HTTP 200 OK with a workspace URL
- **THEN** the Submit button becomes enabled
- **THEN** the button label changes to "Go to OpenClaw UI"

#### Scenario: Button is clickable after provisioning
- **WHEN** the button shows "Go to OpenClaw UI"
- **THEN** clicking the button SHALL open the workspace URL in a new browser tab

### Requirement: Form opens workspace URL in new tab
The configuration form SHALL open the provisioned workspace URL in a new browser tab when the "Go to OpenClaw UI" button is clicked.

#### Scenario: Clicking button opens new tab
- **WHEN** the user clicks the "Go to OpenClaw UI" button
- **THEN** a new browser tab is opened

#### Scenario: New tab navigates to workspace URL
- **WHEN** the new tab is opened
- **THEN** it navigates to the URL returned in the status response payload

#### Scenario: Original tab remains on configuration form
- **WHEN** the workspace URL is opened in a new tab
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
