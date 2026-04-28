## ADDED Requirements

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
