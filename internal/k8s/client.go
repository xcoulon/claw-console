package k8s

import (
	"fmt"

	clawv1alpha1 "github.com/codeready-toolchain/claw-operator/api/v1alpha1"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Client wraps a Kubernetes client with schema support for Claw CRDs
type Client struct {
	client.Client
}

// NewClient creates a new Kubernetes client using in-cluster configuration.
// It returns an error if service account credentials are not available.
func NewClient() (*Client, error) {
	// Load in-cluster configuration
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load in-cluster configuration: %w (ensure service account credentials are mounted at /var/run/secrets/kubernetes.io/serviceaccount/)", err)
	}

	// Create scheme with Claw CRD types
	scheme := runtime.NewScheme()

	if err := corev1.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("failed to add corev1 types to scheme: %w", err)
	}
	if err := clawv1alpha1.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("failed to add Claw types to scheme: %w", err)
	}

	// Create controller-runtime client
	k8sClient, err := client.New(config, client.Options{Scheme: scheme})
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes client: %w", err)
	}

	return &Client{Client: k8sClient}, nil
}
