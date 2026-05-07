import { useState, useRef, useEffect, type FormEvent } from 'react';
import {
  Form,
  FormGroup,
  TextInput,
  Button,
  Alert,
  AlertActionCloseButton,
  Spinner,
} from '@patternfly/react-core';

// Configuration form using PatternFly Form components
// Handles client-side validation and displays success feedback
export const ConfigurationForm = () => {
  // Form field values
  const [namespace, setNamespace] = useState('xavier-claw');
  const [instanceName, setInstanceName] = useState('claw');
  const [apiKey, setApiKey] = useState('');

  // Validation error messages
  const [instanceNameError, setInstanceNameError] = useState('');
  const [apiKeyError, setApiKeyError] = useState('');

  // Success notification state
  const [showSuccess, setShowSuccess] = useState(false);

  // API integration state
  const [isLoading, setIsLoading] = useState(false);
  const [provisioningUrl, setProvisioningUrl] = useState('');
  const [submissionError, setSubmissionError] = useState('');

  // Polling interval reference for cleanup
  const pollingIntervalRef = useRef<number | null>(null);
  const pollCountRef = useRef(0);

  // Cleanup polling interval on component unmount
  useEffect(() => {
    return () => {
      if (pollingIntervalRef.current !== null) {
        clearInterval(pollingIntervalRef.current);
        pollingIntervalRef.current = null;
      }
    };
  }, []);

  // Poll status endpoint and handle response
  const pollStatus = async () => {
    pollCountRef.current += 1;

    // Safety timeout: 5 minutes = 300 polls
    if (pollCountRef.current > 300) {
      if (pollingIntervalRef.current !== null) {
        clearInterval(pollingIntervalRef.current);
        pollingIntervalRef.current = null;
      }
      setIsLoading(false);
      setSubmissionError('Provisioning timeout exceeded (5 minutes). Please check status manually.');
      return;
    }

    try {
      const response = await fetch(`/api/namespace/${namespace}/claw/${instanceName}/status`);

      if (response.status === 200) {
        // Provisioning complete
        const data = await response.json();

        if (pollingIntervalRef.current !== null) {
          clearInterval(pollingIntervalRef.current);
          pollingIntervalRef.current = null;
        }

        if (data.url) {
          setProvisioningUrl(data.url);
          setIsLoading(false);
        } else {
          // Missing URL in response - treat as error
          setIsLoading(false);
          setSubmissionError('Provisioning completed but workspace URL is missing. Please contact support.');
        }
      } else if (response.status === 202) {
        // Still provisioning - continue polling (no action needed)
      } else {
        // Error status (4xx, 5xx)
        if (pollingIntervalRef.current !== null) {
          clearInterval(pollingIntervalRef.current);
          pollingIntervalRef.current = null;
        }
        setIsLoading(false);
        setSubmissionError(`Provisioning failed with status ${response.status}. Please try again.`);
      }
    } catch (error) {
      // Network error
      if (pollingIntervalRef.current !== null) {
        clearInterval(pollingIntervalRef.current);
        pollingIntervalRef.current = null;
      }
      setIsLoading(false);
      setSubmissionError('Network error while checking provisioning status. Please try again.');
    }
  };

  // Start polling the status endpoint every 1 second
  const startPolling = () => {
    pollCountRef.current = 0;
    pollingIntervalRef.current = window.setInterval(pollStatus, 1000);
  };

  // Navigate to device pairing URL
  const handleNavigation = () => {
    if (provisioningUrl) {
      // Transform workspace URL to device pairing URL
      // Extract base URL and token fragment, then construct device pairing URL with token
      const hashIndex = provisioningUrl.indexOf('#');
      if (hashIndex !== -1) {
        const baseUrl = provisioningUrl.substring(0, hashIndex);
        const tokenFragment = provisioningUrl.substring(hashIndex); // includes #
        const devicePairingUrl = `${baseUrl}/integration/device-pairing/${tokenFragment}`;
        window.location.href = devicePairingUrl;
      }
    }
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();

    // Reset errors
    setInstanceNameError('');
    setApiKeyError('');
    setSubmissionError('');

    // Validate required fields
    let hasError = false;

    if (!instanceName.trim()) {
      setInstanceNameError('Instance Name is required');
      hasError = true;
    }

    if (!apiKey.trim()) {
      setApiKeyError('Gemini API Key is required');
      hasError = true;
    }

    if (hasError) {
      return;
    }

    // Set loading state
    setIsLoading(true);

    try {
      // Send POST request to backend API
      const response = await fetch('/api/claw', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          namespace: namespace.trim(),
          instanceName: instanceName.trim(),
          apiKey: apiKey.trim(),
        }),
      });

      if (response.status === 202) {
        // Accepted - start polling for status
        startPolling();
      } else {
        // Non-202 response - treat as error
        const errorData = await response.json().catch(() => ({ error: 'Unknown error' }));
        setIsLoading(false);
        setSubmissionError(errorData.error || `Request failed with status ${response.status}`);
      }
    } catch (error) {
      // Network error
      setIsLoading(false);
      setSubmissionError('Network error. Please check your connection and try again.');
    }
  };

  return (
    <div style={{ maxWidth: '600px' }}>
      {/* PatternFly Alert for submission errors with dismiss action */}
      {submissionError && (
        <Alert
          variant="danger"
          title="Error"
          actionClose={<AlertActionCloseButton onClose={() => setSubmissionError('')} />}
          style={{ marginBottom: '1rem' }}
        >
          {submissionError}
        </Alert>
      )}

      {/* PatternFly Alert for success feedback with dismiss action */}
      {showSuccess && (
        <Alert
          variant="success"
          title="Configuration saved successfully"
          actionClose={<AlertActionCloseButton onClose={() => setShowSuccess(false)} />}
          style={{ marginBottom: '1rem' }}
        >
          API Key: {apiKey.replace(/./g, '*')}
        </Alert>
      )}

      <Form onSubmit={handleSubmit}>
        <FormGroup
          label="Namespace"
          isRequired
          fieldId="namespace"
        >
          <TextInput
            isRequired
            type="text"
            id="namespace"
            name="namespace"
            value={namespace}
            onChange={(_event, value) => setNamespace(value)}
            validated="default"
            isDisabled
          />
        </FormGroup>
        
        <FormGroup
          label="Instance Name"
          isRequired
          fieldId="instanceName"
        >
          <TextInput
            isRequired
            type="text"
            id="instanceName"
            name="instanceName"
            value={instanceName}
            onChange={(_event, value) => setInstanceName(value)}
            validated={instanceNameError ? 'error' : 'default'}
            isDisabled
          />
          {instanceNameError && (
            <div style={{ color: 'var(--pf-v6-global--danger-color--100)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
              {instanceNameError}
            </div>
          )}
        </FormGroup>

        <FormGroup
          label="Gemini API Key"
          isRequired
          fieldId="apiKey"
        >
          <TextInput
            isRequired
            type="password"
            id="apiKey"
            name="apiKey"
            value={apiKey}
            onChange={(_event, value) => setApiKey(value)}
            validated={apiKeyError ? 'error' : 'default'}
          />
          {apiKeyError && (
            <div style={{ color: 'var(--pf-v6-global--danger-color--100)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
              {apiKeyError}
            </div>
          )}
        </FormGroup>

        <Button
          type={provisioningUrl ? 'button' : 'submit'}
          variant="primary"
          isDisabled={isLoading}
          onClick={provisioningUrl ? handleNavigation : undefined}
          icon={isLoading ? <Spinner size="md" /> : undefined}
        >
          {isLoading ? 'Processing' : provisioningUrl ? 'Go to Device Pairing' : 'Submit'}
        </Button>
      </Form>
    </div>
  );
};
