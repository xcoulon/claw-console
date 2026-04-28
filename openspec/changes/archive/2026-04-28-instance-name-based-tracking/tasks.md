## 1. Tracking Package Refactor

- [x] 1.1 Rename SignupRequest struct to ConfigurationRequest in internal/tracking/signup.go
- [x] 1.2 Remove ID field from ConfigurationRequest struct
- [x] 1.3 Add InstanceName field to ConfigurationRequest struct
- [x] 1.4 Replace signupStore and namespaceIndex with single map[string]*ConfigurationRequest keyed by instance name
- [x] 1.5 Update RecordSignup to RecordConfiguration and accept instanceName parameter instead of generating UUID
- [x] 1.6 Update GetSignupStatus to GetConfiguration with instanceName parameter
- [x] 1.7 Remove GetSignupByNamespace function (no longer needed)
- [x] 1.8 Remove ReconstructSignup function entirely
- [x] 1.9 Add instance name validation (alphanumeric, hyphens, underscores only)

## 2. Handler Updates

- [x] 2.1 Update HandleClaw to extract instanceName from request body
- [x] 2.2 Replace ReconstructSignup call with RecordConfiguration call using instanceName
- [x] 2.3 Update ClawResponse model to remove signupId field (or repurpose as instanceName)
- [x] 2.4 Update HandleStatus to use instanceName parameter instead of id
- [x] 2.5 Update HandleStatus to call GetConfiguration with instanceName
- [x] 2.6 Update StatusResponse model to use instanceName instead of signupId

## 3. Route Changes

- [x] 3.1 Update route definition in cmd/main.go from /api/claw/:id/status to /api/claw/:instanceName/status
- [x] 3.2 Update c.Param("id") to c.Param("instanceName") in HandleStatus

## 4. Test Updates

- [x] 4.1 Update all handler tests to use instance names instead of signup IDs
- [x] 4.2 Remove tests for ReconstructSignup functionality
- [x] 4.3 Add test for duplicate instance name handling
- [x] 4.4 Add test for invalid instance name characters
- [x] 4.5 Update status polling tests to use instance name in URL
- [x] 4.6 Update concurrent request tests to reflect instance-name-based tracking

## 5. Verification

- [x] 5.1 Run all backend tests to verify changes
- [x] 5.2 Verify API endpoint responds at /api/claw/{instanceName}/status
- [x] 5.3 Verify duplicate instance name returns existing configuration
- [x] 5.4 Verify invalid instance names are rejected with 400 Bad Request
