package router

import (
	"github.com/gofiber/fiber/v2"

	"sso/cmd/server/di"
	"sso/internal/infrastructure/persistence/sqlserver"
)

// Setup configures all HTTP routes for the application
// It sets up:
// - Health check endpoint
// - Authentication API routes (login, refresh, logout)
// - Static frontend files
func Setup(app *fiber.App, deps *di.Dependencies, dbConn sqlserver.Connection) {
	setupHealthCheck(app, dbConn) // Health check at /health
	setupAPIRoutes(app, deps)     // Auth routes at /api/v1/auth/*
	app.Static("/", "./frontend") // Serve frontend files
}

// setupHealthCheck adds a health check endpoint at /health
// Returns 200 if database is connected, 503 if not
func setupHealthCheck(app *fiber.App, dbConn sqlserver.Connection) {
	app.Get("/health", func(c *fiber.Ctx) error {
		if err := dbConn.Ping(); err != nil {
			return c.Status(503).JSON(fiber.Map{
				"status": "unhealthy",
				"error":  "database connection failed",
			})
		}
		return c.JSON(fiber.Map{
			"status": "healthy",
		})
	})
}

// setupAPIRoutes configures authentication API routes
// Public routes (no authentication required):
//
//	POST /api/v1/auth/login    - User login
//	POST /api/v1/auth/refresh  - Refresh access token
//
// Protected routes (requires valid JWT token):
//
//	GET  /api/v1/auth/me       - Get current user profile
//	POST /api/v1/auth/logout   - User logout
func setupAPIRoutes(app *fiber.App, deps *di.Dependencies) {
	api := app.Group("/api/v1")

	// Public authentication routes
	auth := api.Group("/auth")
	auth.Post("/login", deps.AuthHandler.Login)          // Login with email/password
	auth.Post("/refresh", deps.AuthHandler.RefreshToken) // Get new tokens

	// Protected routes (require JWT authentication and active user)
	protected := api.Group("/auth",
		deps.JWTMiddleware.RequireAuth(),              // Validates JWT token
		deps.ActiveUserMiddleware.RequireActiveUser()) // Checks user is active
	protected.Get("/me", deps.AuthHandler.GetProfile)  // Get current user profile
	protected.Post("/logout", deps.AuthHandler.Logout) // Logout (revokes session)
}
