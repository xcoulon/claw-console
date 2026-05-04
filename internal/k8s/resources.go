package k8s

import (
	"context"
	"fmt"

	clawv1alpha1 "github.com/codeready-toolchain/claw-operator/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// DefaultNamespace is the namespace where Claw resources are created
	DefaultNamespace = "default"

	// ClawInstanceName is the fixed name for the Claw instance
	ClawInstanceName = "instance"

	// SecretName is the fixed name for the Gemini API key secret
	SecretName = "gemini-api-key"

	// SecretDataKey is the key name in the secret data map
	SecretDataKey = "apiKey"
)

// CreateSecret creates a Kubernetes secret containing the Gemini API key.
// The secret name is based on the instance name: {instanceName}-gemini-api-key
func (c *Client) CreateSecret(ctx context.Context, namespace, instanceName, apiKey string) error {
	secretName := fmt.Sprintf("%s-gemini-api-key", instanceName)

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
		Data: map[string][]byte{
			SecretDataKey: []byte(apiKey),
		},
	}

	if err := c.Create(ctx, secret); err != nil {
		return fmt.Errorf("failed to create secret %s: %w", secretName, err)
	}

	return nil
}

// EnsureSecret creates a Kubernetes secret if it doesn't exist.
// If the secret already exists, this is a no-op and returns nil.
func (c *Client) EnsureSecret(ctx context.Context, namespace, instanceName, apiKey string) error {
	secretName := fmt.Sprintf("%s-gemini-api-key", instanceName)

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
		Data: map[string][]byte{
			SecretDataKey: []byte(apiKey),
		},
	}

	if err := c.Create(ctx, secret); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return nil
		}
		return fmt.Errorf("failed to create secret %s: %w", secretName, err)
	}

	return nil
}

// CreateClaw creates a Claw CRD instance referencing the Gemini API key secret.
func (c *Client) CreateClaw(ctx context.Context, namespace, instanceName string) error {
	secretName := fmt.Sprintf("%s-gemini-api-key", instanceName)

	claw := &clawv1alpha1.Claw{
		ObjectMeta: metav1.ObjectMeta{
			Name:      instanceName,
			Namespace: namespace,
		},
		Spec: clawv1alpha1.ClawSpec{
			Credentials: []clawv1alpha1.CredentialSpec{
				{
					Name: "gemini",
					Type: clawv1alpha1.CredentialTypeAPIKey,
					SecretRef: &clawv1alpha1.SecretRef{
						Name: secretName,
						Key:  SecretDataKey,
					},
					Provider: "google",
				},
			},
		},
	}

	if err := c.Create(ctx, claw); err != nil {
		return fmt.Errorf("failed to create Claw %s: %w", instanceName, err)
	}

	return nil
}

// EnsureClaw creates a Claw CRD instance if it doesn't exist.
// If the Claw instance already exists, this is a no-op and returns nil.
func (c *Client) EnsureClaw(ctx context.Context, namespace, instanceName string) error {
	secretName := fmt.Sprintf("%s-gemini-api-key", instanceName)

	claw := &clawv1alpha1.Claw{
		ObjectMeta: metav1.ObjectMeta{
			Name:      instanceName,
			Namespace: namespace,
		},
		Spec: clawv1alpha1.ClawSpec{
			Credentials: []clawv1alpha1.CredentialSpec{
				{
					Name: "gemini",
					Type: clawv1alpha1.CredentialTypeAPIKey,
					SecretRef: &clawv1alpha1.SecretRef{
						Name: secretName,
						Key:  SecretDataKey,
					},
					Provider: "google",
				},
			},
		},
	}

	if err := c.Create(ctx, claw); err != nil {
		if apierrors.IsAlreadyExists(err) {
			return nil
		}
		return fmt.Errorf("failed to create Claw %s: %w", instanceName, err)
	}

	return nil
}

// DeleteSecret deletes a Kubernetes secret.
// This is used for cleanup when Claw creation fails after secret creation.
func (c *Client) DeleteSecret(ctx context.Context, namespace, instanceName string) error {
	secretName := fmt.Sprintf("%s-gemini-api-key", instanceName)

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      secretName,
			Namespace: namespace,
		},
	}

	if err := c.Delete(ctx, secret); err != nil {
		return fmt.Errorf("failed to delete secret %s: %w", secretName, err)
	}

	return nil
}

// ProvisionClawResources creates both the secret and Claw CRD instance.
// If secret creation succeeds but Claw creation fails, the secret is cleaned up.
// Returns the Claw instance name on success.
func (c *Client) ProvisionClawResources(ctx context.Context, namespace, instanceName, apiKey string) (string, error) {
	// Create secret first
	if err := c.CreateSecret(ctx, namespace, instanceName, apiKey); err != nil {
		return "", err
	}

	// Create Claw CRD
	if err := c.CreateClaw(ctx, namespace, instanceName); err != nil {
		// Cleanup: delete the secret if Claw creation fails
		if deleteErr := c.DeleteSecret(ctx, namespace, instanceName); deleteErr != nil {
			// Log the cleanup error but return the original error
			return "", fmt.Errorf("failed to create Claw (cleanup also failed: %v): %w", deleteErr, err)
		}
		return "", err
	}

	return instanceName, nil
}

// SecretExists checks if the gemini-api-key secret exists in the given namespace.
// Returns true if the secret exists, false if it doesn't (404 error).
// Returns error for other API failures (permissions, server unavailable, etc.)
func (c *Client) SecretExists(ctx context.Context, namespace, instanceName string) (bool, error) {
	secretName := fmt.Sprintf("%s-gemini-api-key", instanceName)

	secret := &corev1.Secret{}
	err := c.Get(ctx, client.ObjectKey{
		Name:      secretName,
		Namespace: namespace,
	}, secret)

	if err != nil {
		// Check if error is NotFound (resource doesn't exist)
		if client.IgnoreNotFound(err) == nil {
			return false, nil
		}
		// Other errors (API unavailable, permissions, etc.)
		return false, fmt.Errorf("failed to check secret existence: %w", err)
	}

	return true, nil
}

// ClawExists checks if the Claw CRD instance exists in the given namespace.
// Returns true if the Claw instance exists, false if it doesn't (404 error).
// Returns error for other API failures (permissions, server unavailable, etc.)
func (c *Client) ClawExists(ctx context.Context, namespace, instanceName string) (bool, error) {
	claw := &clawv1alpha1.Claw{}
	err := c.Get(ctx, client.ObjectKey{
		Name:      instanceName,
		Namespace: namespace,
	}, claw)

	if err != nil {
		// Check if error is NotFound (resource doesn't exist)
		if client.IgnoreNotFound(err) == nil {
			return false, nil
		}
		// Other errors (API unavailable, permissions, etc.)
		return false, fmt.Errorf("failed to check Claw existence: %w", err)
	}

	return true, nil
}

// GetClawStatus retrieves the Claw instance and checks if it's ready.
// Returns the status ("pending", "provisioning", "completed", or "failed") and URL when available.
func (c *Client) GetClawStatus(ctx context.Context, namespace, instanceName string) (status string, url string, err error) {
	claw := &clawv1alpha1.Claw{}
	if err := c.Get(ctx, client.ObjectKey{
		Name:      instanceName,
		Namespace: namespace,
	}, claw); err != nil {
		return "", "", fmt.Errorf("failed to get Claw instance: %w", err)
	}

	// Check status conditions for type=Ready with status=True
	for _, condition := range claw.Status.Conditions {
		if condition.Type == "Ready" {
			switch condition.Status {
			case metav1.ConditionTrue:
				return "completed", claw.Status.URL, nil
			case metav1.ConditionFalse:
				if condition.Reason == "Failed" {
					return "failed", "", nil
				}
				return "provisioning", "", nil
			}
		}
	}

	// If no Ready condition found, it's still pending/provisioning
	return "pending", "", nil
}
