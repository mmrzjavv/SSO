package server

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"

	"sso/cmd/server/logger"
	sharedlogger "sso/internal/shared/logger"
)

// Start starts the server with graceful shutdown
func Start(app *fiber.App, port string, appLogger *logger.SimpleLogger) error {
	appLogger.Info("SSO service starting...",
		sharedlogger.NewField("port", port),
	)
	appLogger.Info("Swagger UI available",
		sharedlogger.NewField("url", fmt.Sprintf("http://localhost:%s/swagger", port)),
	)

	errChan := make(chan error, 1)
	go func() {
		appLogger.Info("HTTP server listening for requests...",
			sharedlogger.NewField("port", port),
		)
		if err := app.Listen(":" + port); err != nil {
			appLogger.Error("HTTP server encountered an error",
				sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
			)
			errChan <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		appLogger.Error("Server error occurred",
			sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
		)
		return fmt.Errorf("server error: %w", err)
	case <-quit:
		appLogger.Info("Shutdown signal received, initiating graceful shutdown...")
		return shutdown(app, appLogger)
	}
}

// shutdown performs graceful shutdown of the server
func shutdown(app *fiber.App, appLogger *logger.SimpleLogger) error {
	appLogger.Info("Starting graceful shutdown...",
		sharedlogger.NewField("timeout_seconds", 10),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		appLogger.Error("Error during server shutdown",
			sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
		)
		return err
	}

	appLogger.Info("SSO service stopped successfully")
	return nil
}
