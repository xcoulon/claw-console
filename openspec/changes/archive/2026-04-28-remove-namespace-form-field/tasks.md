## 1. Frontend - Remove Namespace Field from ConfigurationForm

- [x] 1.1 Remove namespace state variable and setter from ConfigurationForm.tsx
- [x] 1.2 Remove namespaceError state variable and setter from ConfigurationForm.tsx
- [x] 1.3 Remove namespace FormGroup and TextInput from the form JSX
- [x] 1.4 Update handleSubmit to remove namespace validation logic (keep only API Key validation)
- [x] 1.5 Update console.log in handleSubmit to only log API Key (remove namespace from output)
- [x] 1.6 Update success Alert message to only display API Key (remove namespace display)

## 2. Backend - Add Environment Variable Configuration

- [x] 2.1 Add NAMESPACE environment variable reading at backend startup
- [x] 2.2 Implement validation to ensure NAMESPACE is set (non-empty, non-nil)
- [x] 2.3 Add error handling to exit with clear message if NAMESPACE is missing or empty
- [x] 2.4 Update configuration API handler to accept only apiKey field in request payload
- [x] 2.5 Ensure backend uses environment variable value for Kubernetes operations (not request payload)

## 3. Deployment and Documentation

- [ ] 3.1 ~~Update Kubernetes deployment manifests to include NAMESPACE environment variable~~ (dropped - no deployment manifests needed yet)
- [x] 3.2 Update local development documentation with NAMESPACE setup instructions
- [x] 3.3 Add example .env file or update existing one with NAMESPACE variable
- [ ] 3.4 ~~Update docker-compose.yml (if exists) to include NAMESPACE environment variable~~ (dropped - no docker-compose needed yet)

## 4. Testing and Validation

- [x] 4.1 Test frontend form submission with only API Key field
- [x] 4.2 Test backend startup with NAMESPACE environment variable set
- [x] 4.3 Test backend startup failure when NAMESPACE is not set (verify error message)
- [x] 4.4 Test backend startup failure when NAMESPACE is empty string (verify error message)
- [x] 4.5 Verify configuration API accepts requests with only API Key field
