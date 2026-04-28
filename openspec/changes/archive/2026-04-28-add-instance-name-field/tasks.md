## 1. Backend Model Changes

- [x] 1.1 Add `InstanceName string` field to ClawRequest struct in internal/models/signup.go with json tag
- [x] 1.2 Add validation in HandleClaw to check instanceName is non-empty
- [x] 1.3 Update handler tests to include instanceName in request payloads

## 2. Frontend Form Changes

- [x] 2.1 Add instanceName state variable to ConfigurationForm component
- [x] 2.2 Add Instance Name FormGroup with TextInput to the form (place before API Key field)
- [x] 2.3 Set instanceName field as disabled and default value to "instance"
- [x] 2.4 Add validation logic for instanceName field in handleSubmit

## 3. Verification

- [x] 3.1 Run backend tests to verify model and handler changes
- [x] 3.2 Build and test frontend form to verify field is visible, disabled, and has default value
- [x] 3.3 Submit form and verify instanceName is included in the request payload
