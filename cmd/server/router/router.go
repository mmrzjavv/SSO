package router

import (
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"

	"sso/cmd/server/di"
	"sso/internal/infrastructure/persistence/sqlserver"
)

// Setup configures all application routes
func Setup(app *fiber.App, deps *di.Dependencies, dbConn sqlserver.Connection) {
	// Swagger documentation
	setupSwagger(app)

	// Health check endpoint
	setupHealthCheck(app, dbConn)

	// API routes
	setupAPIRoutes(app, deps)

	// Serve frontend static files (after API routes to avoid conflicts)
	app.Static("/", "./frontend")
}

func setupSwagger(app *fiber.App) {
	// Find swagger.json file - get executable path and work from there
	execPath, err := os.Executable()
	if err != nil {
		execPath = "."
	}
	execDir := filepath.Dir(execPath)

	// Try multiple paths to find swagger.json
	possiblePaths := []string{
		filepath.Join(execDir, "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
		filepath.Join(execDir, "..", "..", "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
		filepath.Join(".", "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
		filepath.Join("..", "..", "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
	}

	var swaggerPath string
	for _, path := range possiblePaths {
		absPath, _ := filepath.Abs(path)
		if _, err := os.Stat(absPath); err == nil {
			swaggerPath = absPath
			break
		}
	}

	// If still not found, try relative from current working directory
	if swaggerPath == "" {
		wd, _ := os.Getwd()
		swaggerPath = filepath.Join(wd, "internal", "delivery", "http", "swagger", "docs", "swagger.json")
	}

	app.Get("/swagger/doc.json", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "application/json")
		if swaggerPath != "" {
			return c.SendFile(swaggerPath)
		}
		// Fallback: try to read from embedded docs package
		return c.Status(404).JSON(fiber.Map{"error": "Swagger documentation not found"})
	})
	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html")
	})
}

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

func setupAPIRoutes(app *fiber.App, deps *di.Dependencies) {
	// API routes
	api := app.Group("/api/v1")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/login", deps.AuthHandler.Login)
	auth.Post("/refresh", deps.AuthHandler.RefreshToken)

	// Protected routes
	protected := api.Group("/auth", deps.JWTMiddleware.RequireAuth(), deps.ActiveUserMiddleware.RequireActiveUser())
	protected.Post("/logout", deps.AuthHandler.Logout)
}
