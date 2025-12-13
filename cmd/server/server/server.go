package server

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"

	"sso/cmd/server/logger"
)

// Start starts the server with graceful shutdown
func Start(app *fiber.App, port string, appLogger *logger.SimpleLogger) error {
	appLogger.Info(fmt.Sprintf("SSO service started on port %s", port))
	appLogger.Info("Swagger UI available at: http://localhost:" + port + "/swagger")

	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := app.Listen(":" + port); err != nil {
			errChan <- err
		}
	}()

	// Wait for interrupt signal or error
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return fmt.Errorf("server error: %w", err)
	case <-quit:
		appLogger.Info("Shutting down SSO service...")
		return shutdown(app, appLogger)
	}
}

func shutdown(app *fiber.App, appLogger *logger.SimpleLogger) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("Error shutting down server: %v", err)
		return err
	}

	appLogger.Info("SSO service stopped")
	return nil
}
