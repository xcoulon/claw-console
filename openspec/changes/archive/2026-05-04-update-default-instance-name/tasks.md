## 1. Frontend Changes

- [x] 1.1 Update default value in ConfigurationForm.tsx from "instance" to "claw"
- [ ] 1.2 Verify form displays "claw" as default value in browser
- [ ] 1.3 Verify form submission includes instanceName in request payload

## 2. Backend Model Updates

- [x] 2.1 Add InstanceName field to ClawRequest model in internal/models/signup.go
- [x] 2.2 Add InstanceName field to ClawResponse model in internal/models/signup.go (if needed for tracking)
- [x] 2.3 Update StatusResponse model if needed to reflect instance name usage

## 3. Backend Handler Updates

- [x] 3.1 Update HandleClaw in internal/handlers/configuration.go to read instanceName from request
- [x] 3.2 Add default value "claw" if instanceName is empty or missing in request
- [x] 3.3 Add validation for instanceName format (lowercase, no spaces, valid DNS label)
- [x] 3.4 Return validation error (HTTP 400) if instanceName format is invalid
- [x] 3.5 Pass instanceName to Kubernetes resource creation functions

## 4. Backend Kubernetes Integration

- [x] 4.1 Update EnsureSecret in internal/k8s/resources.go to use instanceName parameter
- [x] 4.2 Update EnsureClaw in internal/k8s/resources.go to use instanceName parameter
- [x] 4.3 Update GetClawStatus in internal/k8s/resources.go to use instanceName parameter
- [x] 4.4 Verify Secret and Claw CR names use instanceName correctly

## 5. Backend Tracking Updates

- [x] 5.1 Update tracking in internal/tracking/signup.go to use instanceName instead of namespace
- [x] 5.2 Verify status endpoint uses instanceName for lookups

## 6. Testing

- [x] 6.1 Add unit tests for instanceName validation in handlers
- [x] 6.2 Add unit tests for default value handling (when instanceName is missing)
- [x] 6.3 Add unit tests for Kubernetes resource creation with instanceName
- [x] 6.4 Run full test suite (go test ./...)
- [ ] 6.5 Manual end-to-end test: submit form and verify resources created with correct name

## 7. Verification

- [x] 7.1 Start backend server and verify it starts without errors
- [x] 7.2 Start frontend dev server and verify form shows "claw" as default
- [ ] 7.3 Submit form with default "claw" value and verify successful provisioning
- [ ] 7.4 Check Kubernetes for Secret and Claw CR with name "claw"
- [ ] 7.5 Verify status endpoint returns correct status for instance name "claw"
