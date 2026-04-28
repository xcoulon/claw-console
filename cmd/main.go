package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/spf13/cobra"
	"github.com/xcoulon/claw-console/internal/handlers"
	"github.com/xcoulon/claw-console/internal/k8s"
	"github.com/xcoulon/claw-console/internal/logger"
)

var (
	port int

	rootCmd = &cobra.Command{
		Use:   "claw-console",
		Short: "Claw Console server",
		Long:  "Claw Console server with API endpoint for Gemini API key submission",
	}

	serveCmd = &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP server",
		Long:  "Start the HTTP server to accept signup requests",
		Run:   runServer,
	}
)

func init() {
	// Add --port flag to serve command
	serveCmd.Flags().IntVarP(&port, "port", "p", 8080, "Port to run the server on")

	// Add serve command to root
	rootCmd.AddCommand(serveCmd)
}

func runServer(cmd *cobra.Command, args []string) {
	// Initialize logger with JSON output
	logger.Init()

	// Read and validate NAMESPACE environment variable
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		slog.Error("NAMESPACE environment variable is required but not set")
		os.Exit(1)
	}
	slog.Info("using namespace from environment", "namespace", namespace)

	// Validate port range
	if port < 1 || port > 65535 {
		slog.Error("invalid port number", "port", port, "valid_range", "1-65535")
		os.Exit(1)
	}

	// Initialize Kubernetes client
	k8sClient, err := k8s.NewClient()
	if err != nil {
		slog.Error("failed to initialize Kubernetes client", "error", err)
		os.Exit(1)
	}
	slog.Info("kubernetes client initialized successfully")

	// Initialize handlers with Kubernetes client and namespace
	configurationHandler := handlers.NewConfigurationHandler(k8sClient, namespace)

	// Initialize Echo instance
	e := echo.New()

	// Configure CORS middleware (only needed in development)
	if os.Getenv("ENV") == "development" {
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: []string{"http://localhost:5173", "http://localhost:5174"},
			AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
			AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		}))
	}

	// Add request logging middleware
	e.Use(middleware.RequestLogger())

	// Register POST /api/claw route
	e.POST("/api/claw", configurationHandler.HandleClaw)

	// Register GET /api/claw/:instanceName/status route
	e.GET("/api/claw/:instanceName/status", configurationHandler.HandleStatus)

	// Health check endpoint
	e.GET("/health", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Serve static files from ui/dist directory
	e.Static("/assets", "ui/dist/assets")

	// Serve static files from ui/dist root (favicon.svg, icons.svg, etc.)
	e.GET("/favicon.svg", func(c *echo.Context) error {
		return c.File("ui/dist/favicon.svg")
	})
	e.GET("/icons.svg", func(c *echo.Context) error {
		return c.File("ui/dist/icons.svg")
	})
	e.GET("/red-hat-logo.svg", func(c *echo.Context) error {
		return c.File("ui/dist/red-hat-logo.svg")
	})

	// Serve index.html for root path
	e.File("/", "ui/dist/index.html")

	// Catch-all route for SPA client-side routing
	e.File("/*", "ui/dist/index.html")

	// Create http.Server for graceful shutdown support
	addr := fmt.Sprintf(":%d", port)
	server := &http.Server{
		Addr:    addr,
		Handler: e,
	}

	// Start server in a goroutine
	go func() {
		slog.Info("server started", "port", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("error starting server", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("error during shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("command execution failed", "error", err)
		os.Exit(1)
	}
}
