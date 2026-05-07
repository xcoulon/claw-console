## 1. Update Button Label

- [x] 1.1 Update button label from "Go to OpenClaw UI" to "Go to Device Pairing" in ConfigurationForm.tsx
- [x] 1.2 Verify button label changes when status endpoint returns HTTP 200 OK

## 2. Implement URL Transformation

- [x] 2.1 Add URL transformation logic to replace `#token` fragment with `integration/device-pairing/pair-device`
- [x] 2.2 Update button click handler to use transformed URL instead of raw workspace URL
- [x] 2.3 Verify URL transformation preserves base URL structure

## 3. Test Changes

- [x] 3.1 Test successful provisioning flow with device pairing redirect
- [x] 3.2 Test that new tab opens with correct device pairing URL
- [x] 3.3 Verify original tab remains on configuration form
