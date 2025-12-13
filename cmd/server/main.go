//go:generate swag init -g main.go -o ../../internal/delivery/http/swagger/docs

package main

// @title           SSO Service API
// @version         1.0
// @description     Production-grade SSO service with Clean Architecture
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"

	_ "sso/internal/delivery/http/swagger"      // Swagger annotations
	_ "sso/internal/delivery/http/swagger/docs" // Swagger docs

	"sso/cmd/server/config"
	"sso/cmd/server/di"
	"sso/cmd/server/jwt"
	"sso/cmd/server/logger"
	"sso/cmd/server/middleware"
	"sso/cmd/server/migration"
	"sso/cmd/server/router"
	"sso/cmd/server/server"

	"sso/internal/delivery/http/dto"
	"sso/internal/shared/response"
)

// Type aliases for Swagger (swag doesn't support generics)
type AuthResponseWrapper = response.Response[dto.AuthResponse]
type ErrorResponseWrapper = response.Response[interface{}]

// @Summary User login
// @Description Authenticate user with email and password
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} AuthResponseWrapper
// @Failure 400 {object} ErrorResponseWrapper
// @Failure 401 {object} ErrorResponseWrapper
// @Failure 403 {object} ErrorResponseWrapper
// @Failure 500 {object} ErrorResponseWrapper
// @Router /api/v1/auth/login [post]
func SwaggerLogin() {}

// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} AuthResponseWrapper
// @Failure 400 {object} ErrorResponseWrapper
// @Failure 401 {object} ErrorResponseWrapper
// @Failure 500 {object} ErrorResponseWrapper
// @Router /api/v1/auth/refresh [post]
func SwaggerRefreshToken() {}

// @Summary User logout
// @Description Revoke user session
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.LogoutRequest true "Logout request"
// @Success 200 {object} ErrorResponseWrapper
// @Failure 400 {object} ErrorResponseWrapper
// @Failure 401 {object} ErrorResponseWrapper
// @Failure 500 {object} ErrorResponseWrapper
// @Router /api/v1/auth/logout [post]
func SwaggerLogout() {}

func main() {
	// Initialize logger
	appLogger := logger.NewSimpleLogger()
	appLogger.Info("Starting SSO service...")

	// Load configuration
	cfg := config.Load()
	if cfg.Database.ConnectionString == "" {
		appLogger.Info("Using default database connection string")
	}

	// Initialize database connection
	appLogger.Info("Connecting to database...")
	dbConn, err := di.NewDatabaseConnection(di.DatabaseConfig{
		ConnectionString: cfg.Database.ConnectionString,
		MaxOpenConns:     cfg.Database.MaxOpenConns,
		MaxIdleConns:     cfg.Database.MaxIdleConns,
		ConnMaxLifetime:  time.Duration(cfg.Database.ConnMaxLifetime) * time.Hour,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	appLogger.Info("Database connection established")

	// Run migrations
	if err := migration.RunMigrations(dbConn, appLogger); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Load JWT keys
	privateKey, publicKey, err := jwt.LoadKeys(cfg.JWT.PrivateKeyPath, cfg.JWT.PublicKeyPath)
	if err != nil {
		log.Fatalf("Failed to load JWT keys: %v", err)
	}

	// Initialize dependencies
	deps := di.Initialize(
		dbConn,
		privateKey,
		publicKey,
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		appLogger,
	)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "SSO Service",
	})

	// Setup middlewares
	middleware.Setup(app, deps)

	// Setup routes
	router.Setup(app, deps, dbConn)

	// Start server
	if err := server.Start(app, cfg.Server.Port, appLogger); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
