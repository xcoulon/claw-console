## REMOVED Requirements

### Requirement: Form displays Namespace input field
**Reason**: The backend now reads the namespace from the NAMESPACE environment variable instead of requiring user input. Removing this field simplifies the user experience and eliminates a common source of configuration errors.
**Migration**: Remove the namespace state variable, FormGroup, TextInput, and validation logic from ConfigurationForm.tsx. Update the form submission payload to exclude namespace.

## MODIFIED Requirements

### Requirement: Form validates required fields
The form SHALL validate that the Gemini API Key is provided before submission.

#### Scenario: Submit with empty API Key shows validation error
- **WHEN** the user clicks Submit with an empty API Key field
- **THEN** a validation error message is displayed indicating the API Key is required

#### Scenario: Submit with valid API Key proceeds
- **WHEN** the user clicks Submit with the API Key filled
- **THEN** the form data is accepted and processed without validation errors

### Requirement: Form displays Submit button
The configuration form SHALL display a button labeled "Submit".

#### Scenario: Submit button is visible
- **WHEN** the Configuration page is displayed
- **THEN** a button labeled "Submit" is rendered

#### Scenario: Submit button triggers form submission
- **WHEN** the user clicks the Submit button
- **THEN** the form data (Gemini API Key only) is processed
