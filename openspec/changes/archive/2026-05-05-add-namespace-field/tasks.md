## 1. Backend Model Updates

- [x] 1.1 Add `Namespace` field to `ClawRequest` struct in `internal/models/signup.go`
- [x] 1.2 Add JSON tag for `namespace` field in `ClawRequest` struct

## 2. Remove Environment Variable Logic

- [x] 2.1 Remove NAMESPACE environment variable validation from `cmd/main.go`
- [x] 2.2 Remove namespace variable read from environment in `cmd/main.go`
- [x] 2.3 Update handler initialization to not require namespace parameter

## 3. Update Handler to Use Request Namespace

- [x] 3.1 Update `HandleClaw` in `internal/handlers/configuration.go` to use `req.Namespace` for resource creation
- [x] 3.2 Pass `req.Namespace` to `EnsureSecret` call
- [x] 3.3 Pass `req.Namespace` to `EnsureClaw` call
- [x] 3.4 Update tracking to use `req.Namespace` instead of handler's namespace field

## 4. Frontend Form Updates

- [x] 4.1 Add `namespace` state variable to `ConfigurationForm.tsx` with initial value "xavier-claw"
- [x] 4.2 Add Namespace FormGroup with disabled TextInput field after Instance Name field
- [x] 4.3 Update form submission to include namespace in request payload alongside apiKey and instanceName

## 5. Verification

- [x] 5.1 Test that Namespace field displays correctly with value "xavier-claw" and is disabled
- [x] 5.2 Test that form submission includes namespace field in POST request to `/api/claw`
- [x] 5.3 Verify backend starts successfully without NAMESPACE environment variable
- [x] 5.4 Verify backend creates Kubernetes resources in the namespace from the request (xavier-claw)
- [x] 5.5 Verify end-to-end flow: form submission creates Secret and Claw CR in xavier-claw namespace
