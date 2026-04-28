package k8s

import (
	"context"
	"testing"

	clawv1alpha1 "github.com/codeready-toolchain/claw-operator/api/v1alpha1"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func newFakeClient() *Client {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = clawv1alpha1.AddToScheme(scheme)

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	return &Client{Client: fakeClient}
}

func TestClient_EnsureSecret(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*Client, context.Context, string)
		apiKey  string
		wantErr bool
	}{
		{
			name:    "create secret when it doesn't exist",
			setup:   nil,
			apiKey:  "test-api-key-123",
			wantErr: false,
		},
		{
			name: "succeed when secret already exists",
			setup: func(c *Client, ctx context.Context, ns string) {
				_ = c.CreateSecret(ctx, ns, "existing-key")
			},
			apiKey:  "test-api-key-123",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()
			namespace := "test-ensure-secret"

			if tt.setup != nil {
				tt.setup(c, ctx, namespace)
			}

			err := c.EnsureSecret(ctx, namespace, tt.apiKey)
			if (err != nil) != tt.wantErr {
				t.Errorf("EnsureSecret() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Verify secret exists
			exists, _ := c.SecretExists(ctx, namespace)
			if !exists {
				t.Errorf("Secret should exist after EnsureSecret()")
			}
		})
	}
}

func TestClient_EnsureClaw(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(*Client, context.Context, string)
		clawName string
		wantErr  bool
	}{
		{
			name:     "create claw when it doesn't exist",
			setup:    nil,
			clawName: "instance",
			wantErr:  false,
		},
		{
			name: "succeed when claw already exists",
			setup: func(c *Client, ctx context.Context, ns string) {
				_ = c.CreateClaw(ctx, ns, ClawInstanceName)
			},
			clawName: "instance",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()
			namespace := "test-ensure-claw"

			if tt.setup != nil {
				tt.setup(c, ctx, namespace)
			}

			err := c.EnsureClaw(ctx, namespace, tt.clawName)
			if (err != nil) != tt.wantErr {
				t.Errorf("EnsureClaw() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Verify Claw exists
			exists, _ := c.ClawExists(ctx, namespace)
			if !exists {
				t.Errorf("Claw should exist after EnsureClaw()")
			}
		})
	}
}

func TestClient_CreateSecret(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		wantErr bool
	}{
		{
			name:    "create secret successfully",
			apiKey:  "test-api-key-123",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()

			err := c.CreateSecret(ctx, DefaultNamespace, tt.apiKey)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateSecret() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Verify secret was created
				secret := &corev1.Secret{}
				err := c.Get(ctx, client.ObjectKey{
					Namespace: DefaultNamespace,
					Name:      SecretName,
				}, secret)
				if err != nil {
					t.Errorf("Failed to get created secret: %v", err)
				}

				// Verify secret data
				if secret.Data[SecretDataKey] == nil {
					t.Errorf("Secret missing %s key", SecretDataKey)
				}
				if string(secret.Data[SecretDataKey]) != tt.apiKey {
					t.Errorf("Secret data = %v, want %v", string(secret.Data[SecretDataKey]), tt.apiKey)
				}
			}
		})
	}
}

func TestClient_CreateClaw(t *testing.T) {
	tests := []struct {
		name     string
		clawName string
		wantErr  bool
	}{
		{
			name:     "create claw successfully",
			clawName: "instance",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()

			err := c.CreateClaw(ctx, DefaultNamespace, tt.clawName)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateClaw() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Verify Claw was created
				claw := &clawv1alpha1.Claw{}
				err := c.Get(ctx, client.ObjectKey{
					Namespace: DefaultNamespace,
					Name:      tt.clawName,
				}, claw)
				if err != nil {
					t.Errorf("Failed to get created Claw: %v", err)
				}

				// Verify Claw spec
				require.NotEmpty(t, claw.Spec.Credentials)
				assert.Equal(t, "gemini", claw.Spec.Credentials[0].Name)
				assert.Equal(t, clawv1alpha1.CredentialTypeAPIKey, claw.Spec.Credentials[0].Type)
				assert.Equal(t, SecretName, claw.Spec.Credentials[0].SecretRef.Name)
				assert.Equal(t, SecretDataKey, claw.Spec.Credentials[0].SecretRef.Key)
			}
		})
	}
}

func TestClient_DeleteSecret(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*Client, context.Context)
		wantErr bool
	}{
		{
			name: "delete existing secret",
			setup: func(c *Client, ctx context.Context) {
				_ = c.CreateSecret(ctx, DefaultNamespace, "test-key")
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()

			if tt.setup != nil {
				tt.setup(c, ctx)
			}

			err := c.DeleteSecret(ctx, DefaultNamespace)
			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteSecret() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				// Verify secret was deleted
				secret := &corev1.Secret{}
				err := c.Get(ctx, client.ObjectKey{
					Namespace: DefaultNamespace,
					Name:      SecretName,
				}, secret)
				if err == nil {
					t.Error("Secret still exists after deletion")
				}
			}
		})
	}
}

func TestClient_ProvisionClawResources(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		wantErr bool
	}{
		{
			name:    "provision successfully",
			apiKey:  "test-api-key-123",
			wantErr: false,
		},
		{
			name:    "provision with empty api key",
			apiKey:  "",
			wantErr: false, // Empty string is technically valid for secret data
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()

			clawName, err := c.ProvisionClawResources(ctx, DefaultNamespace, tt.apiKey)
			if (err != nil) != tt.wantErr {
				t.Errorf("ProvisionClawResources() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Verify both secret and Claw were created
				secret := &corev1.Secret{}
				err := c.Get(ctx, client.ObjectKey{
					Namespace: DefaultNamespace,
					Name:      SecretName,
				}, secret)
				if err != nil {
					t.Errorf("Failed to get created secret: %v", err)
				}

				claw := &clawv1alpha1.Claw{}
				err = c.Get(ctx, client.ObjectKey{
					Namespace: DefaultNamespace,
					Name:      clawName,
				}, claw)
				if err != nil {
					t.Errorf("Failed to get created Claw: %v", err)
				}

				// Verify name is the fixed instance name
				if clawName != ClawInstanceName {
					t.Errorf("Provisioned Claw name = %v, want %v", clawName, ClawInstanceName)
				}
			}
		})
	}
}

func TestClient_ProvisionClawResources_CleanupOnFailure(t *testing.T) {
	// This test verifies that if Claw creation fails, the secret is cleaned up
	// Note: This is difficult to test with a fake client that always succeeds
	// In a real integration test, we would test this with a failing Kubernetes API
	t.Skip("Cleanup on failure requires integration testing with a real Kubernetes API")
}

func TestClient_SecretExists(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*Client, context.Context)
		namespace string
		want      bool
		wantErr   bool
	}{
		{
			name: "secret exists",
			setup: func(c *Client, ctx context.Context) {
				_ = c.CreateSecret(ctx, "test-ns", "test-key")
			},
			namespace: "test-ns",
			want:      true,
			wantErr:   false,
		},
		{
			name:      "secret does not exist",
			setup:     nil,
			namespace: "test-ns",
			want:      false,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()

			if tt.setup != nil {
				tt.setup(c, ctx)
			}

			exists, err := c.SecretExists(ctx, tt.namespace)
			if (err != nil) != tt.wantErr {
				t.Errorf("SecretExists() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if exists != tt.want {
				t.Errorf("SecretExists() = %v, want %v", exists, tt.want)
			}
		})
	}
}

func TestClient_ClawExists(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*Client, context.Context)
		namespace string
		want      bool
		wantErr   bool
	}{
		{
			name: "claw exists",
			setup: func(c *Client, ctx context.Context) {
				_ = c.CreateClaw(ctx, "test-ns", ClawInstanceName)
			},
			namespace: "test-ns",
			want:      true,
			wantErr:   false,
		},
		{
			name:      "claw does not exist",
			setup:     nil,
			namespace: "test-ns",
			want:      false,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFakeClient()
			ctx := context.Background()

			if tt.setup != nil {
				tt.setup(c, ctx)
			}

			exists, err := c.ClawExists(ctx, tt.namespace)
			if (err != nil) != tt.wantErr {
				t.Errorf("ClawExists() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if exists != tt.want {
				t.Errorf("ClawExists() = %v, want %v", exists, tt.want)
			}
		})
	}
}
