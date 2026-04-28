package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/xcoulon/claw-console/internal/k8s"
	"github.com/xcoulon/claw-console/internal/models"
	"github.com/xcoulon/claw-console/internal/tracking"
)

// ConfigurationHandler wraps the Kubernetes client for Claw configuration operations
type ConfigurationHandler struct {
	k8sClient *k8s.Client
	namespace string
}

// NewConfigurationHandler creates a new configuration handler with the given Kubernetes client and namespace
func NewConfigurationHandler(k8sClient *k8s.Client, namespace string) *ConfigurationHandler {
	return &ConfigurationHandler{
		k8sClient: k8sClient,
		namespace: namespace,
	}
}

// HandleClaw processes POST requests to the /api/claw endpoint
func (h *ConfigurationHandler) HandleClaw(c *echo.Context) error {
	ctx := context.Background()

	// Parse JSON request body
	var req models.ClawRequest
	if err := c.Bind(&req); err != nil {
		slog.Error("error parsing request", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "Invalid request format",
			Status: "error",
		})
	}

	// Validate API key (non-empty check)
	if req.APIKey == "" {
		slog.Warn("empty API key received")
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "API key cannot be empty",
			Status: "error",
		})
	}

	// Ensure both resources exist (creates them if missing, ignores if they already exist)
	if err := h.k8sClient.EnsureSecret(ctx, h.namespace, req.APIKey); err != nil {
		slog.Error("failed to ensure secret exists", "namespace", h.namespace, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:  "Failed to provision workspace resources. Please try again later.",
			Status: "error",
		})
	}

	if err := h.k8sClient.EnsureClaw(ctx, h.namespace, k8s.ClawInstanceName); err != nil {
		slog.Error("failed to ensure Claw CR exists", "namespace", h.namespace, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:  "Failed to provision workspace resources. Please try again later.",
			Status: "error",
		})
	}

	// Reconstruct or create tracking entry
	signupID := tracking.ReconstructSignup(h.namespace)
	slog.Info("provisioned Claw resources", "namespace", h.namespace, "signup_id", signupID)

	return c.JSON(http.StatusAccepted, models.ClawResponse{
		SignupID: signupID,
		Message:  "Configuration request accepted. Your Claw workspace is being provisioned.",
		Status:   "accepted",
	})
}

// HandleStatus processes GET requests to the /api/claw/:id/status endpoint
func (h *ConfigurationHandler) HandleStatus(c *echo.Context) error {
	ctx := context.Background()

	// Get configuration ID from URL parameter
	signupID := c.Param("id")

	if signupID == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "Configuration ID is required",
			Status: "error",
		})
	}

	// Retrieve configuration from tracking store to get namespace
	signup, exists := tracking.GetSignupStatus(signupID)
	if !exists {
		return c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:  "Configuration request not found",
			Status: "error",
		})
	}

	// Get the Claw instance status and URL from Kubernetes
	status, url, err := h.k8sClient.GetClawStatus(ctx, signup.Namespace)
	if err != nil {
		slog.Error("failed to get Claw status", "signup_id", signupID, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:  "Failed to retrieve provisioning status",
			Status: "error",
		})
	}

	// Determine HTTP status code based on provisioning state
	var httpStatus int
	var message string

	switch status {
	case "pending", "provisioning":
		httpStatus = http.StatusAccepted // 202
		message = "Provisioning in progress"
	case "completed":
		httpStatus = http.StatusOK // 200
		message = "Provisioning completed successfully"
		if url != "" {
			slog.Info("including Claw URL in status response", "signup_id", signupID, "url", url)
		} else {
			slog.Warn("Claw status is completed but URL is missing", "signup_id", signupID)
		}
	case "failed":
		httpStatus = http.StatusInternalServerError // 500
		message = "Provisioning failed"
	default:
		httpStatus = http.StatusInternalServerError
		message = "Unknown status"
	}

	// Build response with URL only when non-empty and status is completed
	response := models.StatusResponse{
		SignupID: signup.ID,
		Status:   status,
		Message:  message,
	}
	if status == "completed" && url != "" {
		response.URL = url
	}

	return c.JSON(httpStatus, response)
}
