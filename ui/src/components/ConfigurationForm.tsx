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
  const [apiKey, setApiKey] = useState('');

  // Validation error messages
  const [apiKeyError, setApiKeyError] = useState('');

  // Success notification state
  const [showSuccess, setShowSuccess] = useState(false);

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault();

    // Reset errors
    setApiKeyError('');

    // Validate required fields
    let hasError = false;

    if (!apiKey.trim()) {
      setApiKeyError('Gemini API Key is required');
      hasError = true;
    }

    if (hasError) {
      return;
    }

    // Form is valid - log values and show success message
    console.log('Configuration submitted:', {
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
          API Key: {apiKey.replace(/./g, '*')}
        </Alert>
      )}

      <Form onSubmit={handleSubmit}>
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
