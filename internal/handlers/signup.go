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

// SignupHandler wraps the Kubernetes client for signup operations
type SignupHandler struct {
	k8sClient *k8s.Client
}

// NewSignupHandler creates a new signup handler with the given Kubernetes client
func NewSignupHandler(k8sClient *k8s.Client) *SignupHandler {
	return &SignupHandler{k8sClient: k8sClient}
}

// HandleSignup processes POST requests to the /api/signup endpoint
func (h *SignupHandler) HandleSignup(c *echo.Context) error {
	ctx := context.Background()

	// Parse JSON request body
	var req models.SignupRequest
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

	// Validate namespace (non-empty check)
	if req.Namespace == "" {
		slog.Warn("empty namespace received")
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "Namespace cannot be empty",
			Status: "error",
		})
	}

	// Ensure both resources exist (creates them if missing, ignores if they already exist)
	if err := h.k8sClient.EnsureSecret(ctx, req.Namespace, req.APIKey); err != nil {
		slog.Error("failed to ensure secret exists", "namespace", req.Namespace, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:  "Failed to provision workspace resources. Please try again later.",
			Status: "error",
		})
	}

	if err := h.k8sClient.EnsureClaw(ctx, req.Namespace, k8s.ClawInstanceName); err != nil {
		slog.Error("failed to ensure Claw CR exists", "namespace", req.Namespace, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:  "Failed to provision workspace resources. Please try again later.",
			Status: "error",
		})
	}

	// Reconstruct or create tracking entry
	signupID := tracking.ReconstructSignup(req.Namespace)
	slog.Info("provisioned resources and recorded signup", "namespace", req.Namespace, "signup_id", signupID)

	return c.JSON(http.StatusAccepted, models.SignupResponse{
		SignupID: signupID,
		Message:  "Signup request accepted. Your workspace is being provisioned.",
		Status:   "accepted",
	})
}

// HandleStatus processes GET requests to the /api/signup/:id/status endpoint
func (h *SignupHandler) HandleStatus(c *echo.Context) error {
	ctx := context.Background()

	// Get signup ID from URL parameter
	signupID := c.Param("id")

	if signupID == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "Signup ID is required",
			Status: "error",
		})
	}

	// Retrieve signup from tracking store to get namespace
	signup, exists := tracking.GetSignupStatus(signupID)
	if !exists {
		return c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:  "Signup request not found",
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
