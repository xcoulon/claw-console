package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"

	"github.com/labstack/echo/v5"
	"github.com/xcoulon/claw-console/internal/k8s"
	"github.com/xcoulon/claw-console/internal/models"
)

var (
	// instanceNamePattern validates instance names (lowercase alphanumeric and hyphens only, valid DNS label)
	// Must start and end with alphanumeric, can contain hyphens in the middle
	instanceNamePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
)

// validateInstanceName checks if an instance name is a valid DNS label
func validateInstanceName(instanceName string) error {
	if instanceName == "" {
		return fmt.Errorf("instance name cannot be empty")
	}
	if !instanceNamePattern.MatchString(instanceName) {
		return fmt.Errorf("instance name must be lowercase alphanumeric characters or hyphens, start and end with alphanumeric")
	}
	if len(instanceName) > 63 {
		return fmt.Errorf("instance name must be 63 characters or less")
	}
	return nil
}

// ConfigurationHandler wraps the Kubernetes client for Claw configuration operations
type ConfigurationHandler struct {
	k8sClient *k8s.Client
}

// NewConfigurationHandler creates a new configuration handler with the given Kubernetes client
func NewConfigurationHandler(k8sClient *k8s.Client) *ConfigurationHandler {
	return &ConfigurationHandler{
		k8sClient: k8sClient,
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

	// Apply default instance name if empty or missing
	if req.InstanceName == "" {
		req.InstanceName = "claw"
	}

	// Validate instance name format
	if err := validateInstanceName(req.InstanceName); err != nil {
		slog.Warn("invalid instance name received", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  err.Error(),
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
	if err := h.k8sClient.EnsureSecret(ctx, req.Namespace, req.InstanceName, req.APIKey); err != nil {
		slog.Error("failed to ensure secret exists", "namespace", req.Namespace, "instance_name", req.InstanceName, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:  "Failed to provision workspace resources. Please try again later.",
			Status: "error",
		})
	}

	if err := h.k8sClient.EnsureClaw(ctx, req.Namespace, req.InstanceName); err != nil {
		slog.Error("failed to ensure Claw CR exists", "namespace", req.Namespace, "instance_name", req.InstanceName, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:  "Failed to provision workspace resources. Please try again later.",
			Status: "error",
		})
	}

	slog.Info("provisioned Claw resources", "namespace", req.Namespace, "instance_name", req.InstanceName)

	return c.JSON(http.StatusAccepted, models.ClawResponse{
		InstanceName: req.InstanceName,
		Message:      "Configuration request accepted. Your Claw workspace is being provisioned.",
		Status:       "accepted",
	})
}

// HandleStatus processes GET requests to the /api/namespace/:namespace/claw/:instanceName/status endpoint
func (h *ConfigurationHandler) HandleStatus(c *echo.Context) error {
	ctx := context.Background()

	// Get namespace and instance name from URL parameters
	namespace := c.Param("namespace")
	instanceName := c.Param("instanceName")

	if namespace == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "Namespace is required",
			Status: "error",
		})
	}

	if instanceName == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  "Instance name is required",
			Status: "error",
		})
	}

	// Validate instance name format
	if err := validateInstanceName(instanceName); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:  err.Error(),
			Status: "error",
		})
	}

	// Get the Claw instance status and URL from Kubernetes
	status, url, err := h.k8sClient.GetClawStatus(ctx, namespace, instanceName)
	if err != nil {
		slog.Error("failed to get Claw status", "instance_name", instanceName, "error", err)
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
			slog.Info("including Claw URL in status response", "instance_name", instanceName, "url", url)
		} else {
			slog.Warn("Claw status is completed but URL is missing", "instance_name", instanceName)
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
		InstanceName: instanceName,
		Status:       status,
		Message:      message,
	}
	if status == "completed" && url != "" {
		response.URL = url
	}

	return c.JSON(httpStatus, response)
}
