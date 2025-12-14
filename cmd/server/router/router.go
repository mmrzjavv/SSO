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
	setupSwagger(app)
	setupHealthCheck(app, dbConn)
	setupAPIRoutes(app, deps)
	app.Static("/", "./frontend")
}

// setupSwagger configures Swagger documentation endpoints
func setupSwagger(app *fiber.App) {
	swaggerPath := findSwaggerFile()

	app.Get("/swagger/doc.json", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "application/json")
		if swaggerPath != "" {
			return c.SendFile(swaggerPath)
		}
		return c.Status(404).JSON(fiber.Map{"error": "Swagger documentation not found"})
	})
	app.Get("/swagger/*", swagger.HandlerDefault)
	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html")
	})
}

// findSwaggerFile finds the path to swagger.json file
func findSwaggerFile() string {
	execPath, _ := os.Executable()
	execDir := filepath.Dir(execPath)

	paths := []string{
		filepath.Join(execDir, "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
		filepath.Join(execDir, "..", "..", "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
		filepath.Join(".", "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
		filepath.Join("..", "..", "internal", "delivery", "http", "swagger", "docs", "swagger.json"),
	}

	for _, path := range paths {
		absPath, _ := filepath.Abs(path)
		if _, err := os.Stat(absPath); err == nil {
			return absPath
		}
	}

	wd, _ := os.Getwd()
	return filepath.Join(wd, "internal", "delivery", "http", "swagger", "docs", "swagger.json")
}

// setupHealthCheck adds health check endpoint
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

// setupAPIRoutes configures API routes
func setupAPIRoutes(app *fiber.App, deps *di.Dependencies) {
	api := app.Group("/api/v1")

	auth := api.Group("/auth")
	auth.Post("/login", deps.AuthHandler.Login)
	auth.Post("/refresh", deps.AuthHandler.RefreshToken)

	protected := api.Group("/auth", deps.JWTMiddleware.RequireAuth(), deps.ActiveUserMiddleware.RequireActiveUser())
	protected.Post("/logout", deps.AuthHandler.Logout)
}
