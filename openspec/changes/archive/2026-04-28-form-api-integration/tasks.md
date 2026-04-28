## 1. State Management Setup

- [x] 1.1 Add `isLoading` state variable (boolean) to track submission and polling state
- [x] 1.2 Add `provisioningUrl` state variable (string) to store workspace URL from successful response
- [x] 1.3 Add `submissionError` state variable (string) to store error messages
- [x] 1.4 Add `useRef` hook to store polling interval ID for cleanup

## 2. Form Submission Implementation

- [x] 2.1 Update `handleSubmit` to send POST request to `/api/claw` using fetch API
- [x] 2.2 Include `instanceName` and `apiKey` in JSON request payload
- [x] 2.3 Set `isLoading` to true when submission starts
- [x] 2.4 Handle 202 Accepted response by initiating status polling
- [x] 2.5 Handle non-202 responses as errors (set `submissionError`, reset `isLoading`)

## 3. Status Polling Implementation

- [x] 3.1 Create `startPolling` function that sets up 1-second interval using `setInterval`
- [x] 3.2 Store interval ID in ref for cleanup access
- [x] 3.3 Create `pollStatus` function that fetches from `/api/claw/:instanceName/status`
- [x] 3.4 Handle 202 Accepted response by continuing to poll (no action needed)
- [x] 3.5 Handle 200 OK response by extracting URL, setting `provisioningUrl`, clearing interval, and resetting `isLoading`
- [x] 3.6 Handle error responses (4xx/5xx) by setting `submissionError`, clearing interval, and resetting `isLoading`

## 4. Button State Transitions

- [x] 4.1 Update button `isDisabled` prop to be true when `isLoading` is true
- [x] 4.2 Update button label to show "Submit" when idle (`!isLoading && !provisioningUrl`)
- [x] 4.3 Update button label to show "Processing" when loading (`isLoading`)
- [x] 4.4 Add PatternFly Spinner icon to button when `isLoading` is true
- [x] 4.5 Update button label to show "Go to OpenClaw UI" when provisioning completes (`provisioningUrl` is set)

## 5. Navigation Implementation

- [x] 5.1 Add `handleNavigation` function that calls `window.open(provisioningUrl, '_blank')`
- [x] 5.2 Update button `onClick` handler to call `handleNavigation` when `provisioningUrl` is set
- [x] 5.3 Update button `onClick` handler to call `handleSubmit` when `provisioningUrl` is not set

## 6. Error Handling

- [x] 6.1 Add PatternFly Alert component above form to display `submissionError` when present
- [x] 6.2 Set Alert variant to "danger" for error visibility
- [x] 6.3 Add AlertActionCloseButton to allow user to dismiss error
- [x] 6.4 Clear `submissionError` when alert is dismissed
- [x] 6.5 Handle fetch network errors by catching promise rejection and setting `submissionError`
- [x] 6.6 Handle missing URL in 200 OK response defensively (treat as error)

## 7. Cleanup and Safety Features

- [x] 7.1 Add `useEffect` hook with cleanup function that clears polling interval on component unmount
- [x] 7.2 Add 5-minute timeout safety check in polling function (300 seconds = 300 polls)
- [x] 7.3 Clear interval and show timeout error if 5-minute limit exceeded
- [x] 7.4 Ensure interval is cleared in all exit paths (success, error, unmount)

## 8. Manual Testing

- [ ] 8.1 Test successful submission and polling flow with valid API key
- [ ] 8.2 Verify button transitions: Submit → Processing (with spinner) → Go to OpenClaw UI
- [ ] 8.3 Verify clicking "Go to OpenClaw UI" opens new tab with workspace URL
- [ ] 8.4 Test error handling with invalid API key (should show error alert)
- [ ] 8.5 Test error dismissal and retry flow
- [ ] 8.6 Verify polling stops on successful completion
- [ ] 8.7 Verify no console errors or memory leaks
