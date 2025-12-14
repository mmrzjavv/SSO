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
	"crypto/rand"
	"encoding/base64"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"

	_ "sso/internal/delivery/http/swagger"
	_ "sso/internal/delivery/http/swagger/docs"

	"sso/cmd/server/config"
	"sso/cmd/server/di"
	"sso/cmd/server/jwt"
	"sso/cmd/server/logger"
	"sso/cmd/server/middleware"
	"sso/cmd/server/migration"
	"sso/cmd/server/router"
	"sso/cmd/server/server"

	"sso/internal/delivery/http/dto"
	"sso/internal/infrastructure/security"
	sharedlogger "sso/internal/shared/logger"
	"sso/internal/shared/response"
)

type AuthResponseWrapper = response.Response[dto.AuthResponse]
type UserResponseWrapper = response.Response[dto.UserResponse]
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

// @Summary Get current user profile
// @Description Get current user data based on JWT token. No user ID needed - extracted from JWT token.
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} UserResponseWrapper "User profile data"
// @Failure 401 {object} ErrorResponseWrapper "Unauthorized - invalid or missing token"
// @Failure 404 {object} ErrorResponseWrapper "User not found"
// @Failure 500 {object} ErrorResponseWrapper "Internal server error"
// @Router /api/v1/auth/me [get]
func SwaggerGetProfile() {}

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

// main is the entry point of the SSO service
// It initializes all components in this order:
// 1. Load configuration from environment variables
// 2. Connect to database
// 3. Run database migrations
// 4. Load JWT keys (RSA public/private keys)
// 5. Initialize encryption service (for JWT claims)
// 6. Setup all dependencies (services, handlers, middleware)
// 7. Setup HTTP server and routes
// 8. Start the server
func main() {
	logger := logger.NewSimpleLogger()
	logger.Info("Starting SSO service...")

	// Step 1: Load configuration from .env file
	cfg := config.Load()
	logger.Info("Configuration loaded",
		sharedlogger.NewField("port", cfg.Server.Port),
		sharedlogger.NewField("jwt_issuer", cfg.JWT.Issuer),
	)

	// Step 2: Connect to SQL Server database
	dbConn, err := di.ConnectDatabase(di.DatabaseConfig{
		ConnectionString: cfg.Database.ConnectionString,
		MaxOpenConns:     cfg.Database.MaxOpenConns,
		MaxIdleConns:     cfg.Database.MaxIdleConns,
		ConnMaxLifetime:  time.Duration(cfg.Database.ConnMaxLifetime) * time.Hour,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()
	logger.Info("Database connected")

	// Step 3: Run database migrations (create tables if needed)
	if err := migration.RunMigrations(dbConn, logger); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	logger.Info("Migrations completed")

	// Step 4: Load RSA keys for JWT signing/verification
	privateKey, publicKey, err := jwt.LoadKeys(cfg.JWT.PrivateKeyPath, cfg.JWT.PublicKeyPath)
	if err != nil {
		log.Fatalf("Failed to load JWT keys: %v", err)
	}
	logger.Info("JWT keys loaded")

	// Step 5: Initialize encryption service for JWT claims encryption
	// This encrypts sensitive data inside JWT tokens (like user ID)
	var encryptionService *security.AESEncryptionService
	if cfg.JWT.EncryptionKey != "" {
		// Use provided encryption key from environment
		encryptionKey, err := base64.RawURLEncoding.DecodeString(cfg.JWT.EncryptionKey)
		if err != nil {
			log.Fatalf("Failed to decode encryption key: %v", err)
		}
		encryptionService, err = security.NewAESEncryptionService(encryptionKey)
		if err != nil {
			log.Fatalf("Failed to create encryption service: %v", err)
		}
		logger.Info("Encryption service initialized")
	} else {
		// Development mode: generate temporary key (NOT for production!)
		// WARNING: This key changes on every restart, making old tokens invalid
		logger.Warn("No JWT_ENCRYPTION_KEY provided - using temporary key (development only)")
		tempKey := make([]byte, 32) // AES-256 requires 32 bytes
		if _, err := rand.Read(tempKey); err != nil {
			log.Fatalf("Failed to generate temporary key: %v", err)
		}
		encryptionService, err = security.NewAESEncryptionService(tempKey)
		if err != nil {
			log.Fatalf("Failed to create encryption service: %v", err)
		}
	}

	// Step 6: Setup all dependencies (repositories, services, handlers, middleware)
	// This wires everything together using dependency injection
	deps := di.Setup(
		dbConn,
		privateKey,
		publicKey,
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		encryptionService,
		logger,
	)
	logger.Info("Dependencies initialized")

	// Step 7: Create HTTP server and setup routes
	app := fiber.New(fiber.Config{
		AppName: "SSO Service",
	})
	middleware.Setup(app, deps)     // Add middleware (JWT auth, request ID, etc.)
	router.Setup(app, deps, dbConn) // Add routes (login, refresh, logout, health, swagger)
	logger.Info("Server configured")

	// Step 8: Start the HTTP server
	logger.Info("Starting server", sharedlogger.NewField("port", cfg.Server.Port))
	if err := server.Start(app, cfg.Server.Port, logger); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
