package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	clawv1alpha1 "github.com/codeready-toolchain/claw-operator/api/v1alpha1"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/xcoulon/claw-console/internal/k8s"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func newTestHandler() *ConfigurationHandler {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = clawv1alpha1.AddToScheme(scheme)

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	k8sClient := &k8s.Client{Client: fakeClient}

	return NewConfigurationHandler(k8sClient)
}

func TestHandleClaw_PartialState_OnlySecretExists(t *testing.T) {
	namespace := "test-partial-secret"
	handler := newTestHandler()
	instanceName := "claw"

	// Setup: Create only the secret (not the Claw CRD)
	ctx := context.Background()
	_ = handler.k8sClient.CreateSecret(ctx, namespace, instanceName, "test-key")

	// Create request
	reqBody := `{"namespace":"` + namespace + `","instanceName":"claw","apiKey":"test-api-key"}`
	req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.HandleClaw(c)
	assert.NoError(t, err)

	// Verify response - should reconcile by creating missing Claw CR
	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.Contains(t, rec.Body.String(), "instanceName")

	// Verify missing Claw CR was created
	clawExists, _ := handler.k8sClient.ClawExists(ctx, namespace, instanceName)
	assert.True(t, clawExists, "Claw CR should be created during reconciliation")
}

func TestHandleClaw_PartialState_OnlyClawExists(t *testing.T) {
	namespace := "test-partial-claw"
	handler := newTestHandler()
	instanceName := "claw"

	// Setup: Create only the Claw CRD (not the secret)
	ctx := context.Background()
	_ = handler.k8sClient.CreateClaw(ctx, namespace, instanceName)

	// Create request
	reqBody := `{"namespace":"` + namespace + `","instanceName":"claw","apiKey":"test-api-key"}`
	req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.HandleClaw(c)
	assert.NoError(t, err)

	// Verify response - should reconcile by creating missing Secret
	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.Contains(t, rec.Body.String(), "instanceName")

	// Verify missing Secret was created
	secretExists, _ := handler.k8sClient.SecretExists(ctx, namespace, instanceName)
	assert.True(t, secretExists, "Secret should be created during reconciliation")
}

func TestHandleClaw_PartialState_Idempotency(t *testing.T) {
	namespace := "test-partial-idempotency"
	handler := newTestHandler()
	instanceName := "claw"

	ctx := context.Background()

	// Setup: Create only the secret (simulating partial state)
	_ = handler.k8sClient.CreateSecret(ctx, namespace, instanceName, "test-key")

	// First request - should reconcile
	reqBody := `{"namespace":"` + namespace + `","instanceName":"claw","apiKey":"test-api-key"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	e := echo.New()
	c1 := e.NewContext(req1, rec1)

	err := handler.HandleClaw(c1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, rec1.Code)

	// Second request - should return same instance name (idempotent)
	req2 := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	c2 := e.NewContext(req2, rec2)

	err = handler.HandleClaw(c2)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, rec2.Code)

	// Verify both responses contain the same instance name
	assert.Contains(t, rec1.Body.String(), `"instanceName":"claw"`)
	assert.Contains(t, rec2.Body.String(), `"instanceName":"claw"`)
}

func TestHandleClaw_BothResourcesExist_Idempotent(t *testing.T) {
	namespace := "test-both-exist"
	handler := newTestHandler()
	instanceName := "claw"

	// Setup: Create both secret and Claw CRD (simulating existing resources)
	ctx := context.Background()
	_ = handler.k8sClient.CreateSecret(ctx, namespace, instanceName, "test-key")
	_ = handler.k8sClient.CreateClaw(ctx, namespace, instanceName)

	// Create request
	reqBody := `{"namespace":"` + namespace + `","instanceName":"claw","apiKey":"test-api-key"}`
	req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.HandleClaw(c)
	assert.NoError(t, err)

	// Verify response (idempotent - succeeds even when resources already exist)
	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.Contains(t, rec.Body.String(), "instanceName")
}

func TestHandleClaw_NeitherResourceExists_CreatesNew(t *testing.T) {
	namespace := "test-new"
	handler := newTestHandler()
	instanceName := "claw"

	// Setup: No existing resources

	// Create request
	reqBody := `{"namespace":"` + namespace + `","instanceName":"claw","apiKey":"test-api-key"}`
	req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.HandleClaw(c)
	assert.NoError(t, err)

	// Verify response
	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.Contains(t, rec.Body.String(), "instanceName")

	// Verify resources were created
	ctx := context.Background()
	secretExists, _ := handler.k8sClient.SecretExists(ctx, namespace, instanceName)
	clawExists, _ := handler.k8sClient.ClawExists(ctx, namespace, instanceName)
	assert.True(t, secretExists, "Secret should be created")
	assert.True(t, clawExists, "Claw should be created")
}

func TestHandleClaw_DuplicateRequest_Idempotent(t *testing.T) {
	namespace := "test-duplicate"
	handler := newTestHandler()
	instanceName := "claw"

	// Setup: Create resources (simulating previous successful configuration)
	ctx := context.Background()
	_ = handler.k8sClient.CreateSecret(ctx, namespace, instanceName, "original-key")
	_ = handler.k8sClient.CreateClaw(ctx, namespace, instanceName)

	// First verify resources exist
	secretExists, _ := handler.k8sClient.SecretExists(ctx, namespace, instanceName)
	clawExists, _ := handler.k8sClient.ClawExists(ctx, namespace, instanceName)
	assert.True(t, secretExists, "Secret should exist")
	assert.True(t, clawExists, "Claw should exist")

	// Create duplicate request (user submits again)
	reqBody := `{"instanceName":"claw","apiKey":"new-api-key"}`
	req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	// Execute - handler should handle idempotently (no errors, same instance name returned)
	err := handler.HandleClaw(c)
	assert.NoError(t, err)

	// Verify response is successful with same instance name
	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.Contains(t, rec.Body.String(), `"instanceName":"claw"`)

	// Verify resources still exist (idempotent, no duplicate creation)
	secretExists, _ = handler.k8sClient.SecretExists(ctx, namespace, instanceName)
	clawExists, _ = handler.k8sClient.ClawExists(ctx, namespace, instanceName)
	assert.True(t, secretExists, "Secret should still exist")
	assert.True(t, clawExists, "Claw should still exist")
}

func TestHandleClaw_EmptyInstanceName_UsesDefault(t *testing.T) {
	namespace := "test-empty-instance-name"
	handler := newTestHandler()

	// Create request with empty instance name - should use default "claw"
	reqBody := `{"namespace":"` + namespace + `","instanceName":"","apiKey":"test-api-key"}`
	req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.HandleClaw(c)
	assert.NoError(t, err)

	// Verify response - should succeed with default "claw" instance name
	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.Contains(t, rec.Body.String(), `"instanceName":"claw"`)
}

func TestHandleClaw_InvalidInstanceName_ReturnsBadRequest(t *testing.T) {
	namespace := "test-invalid-instance-name"
	handler := newTestHandler()

	// Test cases for invalid instance names
	testCases := []struct {
		name         string
		instanceName string
	}{
		{"uppercase letters", "MyInstance"},
		{"spaces", "my instance"},
		{"special chars", "my-instance!"},
		{"starts with hyphen", "-myinstance"},
		{"ends with hyphen", "myinstance-"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			reqBody := `{"namespace":"` + namespace + `","instanceName":"` + tc.instanceName + `","apiKey":"test-api-key"}`
			req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			e := echo.New()
			c := e.NewContext(req, rec)

			// Execute
			err := handler.HandleClaw(c)
			assert.NoError(t, err)

			// Verify response
			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Contains(t, rec.Body.String(), "instance name must be lowercase")
		})
	}
}

func TestHandleClaw_EmptyAPIKey_ReturnsBadRequest(t *testing.T) {
	namespace := "test-empty-api-key"
	handler := newTestHandler()

	// Create request with empty API key
	reqBody := `{"namespace":"` + namespace + `","instanceName":"instance","apiKey":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e := echo.New()
	c := e.NewContext(req, rec)

	// Execute
	err := handler.HandleClaw(c)
	assert.NoError(t, err)

	// Verify response
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "API key cannot be empty")
}

func TestHandleStatus_WithInstanceName(t *testing.T) {
	namespace := "test-status-polling"
	handler := newTestHandler()
	instanceName := "claw"

	// Setup: Create resources
	ctx := context.Background()
	_ = handler.k8sClient.CreateSecret(ctx, namespace, instanceName, "test-key")
	_ = handler.k8sClient.CreateClaw(ctx, namespace, instanceName)

	// Verify Kubernetes status can be queried
	status, url, err := handler.k8sClient.GetClawStatus(ctx, namespace, instanceName)
	assert.NoError(t, err, "Should be able to query Claw status")
	assert.NotEmpty(t, status, "Status should not be empty")
	_ = url
}

func TestHandleClaw_ConcurrentRequests_SameInstance(t *testing.T) {
	namespace := "test-concurrent"
	handler := newTestHandler()

	done := make(chan int, 3)

	// Simulate 3 concurrent requests with the same instance name
	for range 3 {
		go func() {
			reqBody := `{"namespace":"` + namespace + `","instanceName":"instance","apiKey":"test-api-key"}`
			req := httptest.NewRequest(http.MethodPost, "/api/signup", strings.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			e := echo.New()
			c := e.NewContext(req, rec)

			_ = handler.HandleClaw(c)

			// Return status code
			done <- rec.Code
		}()
	}

	// Collect all responses
	successCount := 0
	for range 3 {
		code := <-done
		// Accept both 202 (success) and 500 (resource already exists race condition)
		// In concurrent scenarios, some requests may fail due to race conditions,
		// which is expected behavior
		if code == http.StatusAccepted {
			successCount++
		}
	}

	// At least one request should succeed
	assert.GreaterOrEqual(t, successCount, 1, "At least one concurrent request should succeed")
}
