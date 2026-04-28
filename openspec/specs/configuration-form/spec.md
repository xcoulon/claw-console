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
- **THEN** the Instance Name field is pre-populated with the value "instance"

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

