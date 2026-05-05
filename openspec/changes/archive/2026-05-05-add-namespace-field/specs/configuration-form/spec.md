## ADDED Requirements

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
