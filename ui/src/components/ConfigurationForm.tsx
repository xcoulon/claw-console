import { useState, type FormEvent } from 'react';
import {
  Form,
  FormGroup,
  TextInput,
  Button,
  Alert,
  AlertActionCloseButton,
} from '@patternfly/react-core';

// Configuration form using PatternFly Form components
// Handles client-side validation and displays success feedback
export const ConfigurationForm = () => {
  // Form field values
  const [namespace, setNamespace] = useState('');
  const [apiKey, setApiKey] = useState('');

  // Validation error messages
  const [namespaceError, setNamespaceError] = useState('');
  const [apiKeyError, setApiKeyError] = useState('');

  // Success notification state
  const [showSuccess, setShowSuccess] = useState(false);

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault();

    // Reset errors
    setNamespaceError('');
    setApiKeyError('');

    // Validate required fields
    let hasError = false;

    if (!namespace.trim()) {
      setNamespaceError('Namespace is required');
      hasError = true;
    }

    if (!apiKey.trim()) {
      setApiKeyError('Gemini API Key is required');
      hasError = true;
    }

    if (hasError) {
      return;
    }

    // Form is valid - log values and show success message
    console.log('Configuration submitted:', {
      namespace: namespace.trim(),
      apiKey: apiKey.trim(),
    });

    setShowSuccess(true);
  };

  return (
    <div style={{ maxWidth: '600px' }}>
      {/* PatternFly Alert for success feedback with dismiss action */}
      {showSuccess && (
        <Alert
          variant="success"
          title="Configuration saved successfully"
          actionClose={<AlertActionCloseButton onClose={() => setShowSuccess(false)} />}
          style={{ marginBottom: '1rem' }}
        >
          Namespace: {namespace}, API Key: {apiKey.replace(/./g, '*')}
        </Alert>
      )}

      <Form onSubmit={handleSubmit}>
        {/* PatternFly FormGroup provides label and layout */}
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
            validated={namespaceError ? 'error' : 'default'}
          />
          {namespaceError && (
            <div style={{ color: 'var(--pf-v6-global--danger-color--100)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
              {namespaceError}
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

        <Button type="submit" variant="primary">
          Submit
        </Button>
      </Form>
    </div>
  );
};
