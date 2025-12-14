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

// main initializes and starts the SSO service
func main() {
	logger := logger.NewSimpleLogger()
	logger.Info("Starting SSO service initialization...")

	logger.Info("Loading application configuration...")
	cfg := config.Load()
	logger.Info("Configuration loaded successfully",
		sharedlogger.NewField("port", cfg.Server.Port),
		sharedlogger.NewField("jwt_issuer", cfg.JWT.Issuer),
		sharedlogger.NewField("jwt_audience", cfg.JWT.Audience),
	)

	logger.Info("Connecting to database...",
		sharedlogger.NewField("max_open_conns", cfg.Database.MaxOpenConns),
		sharedlogger.NewField("max_idle_conns", cfg.Database.MaxIdleConns),
		sharedlogger.NewField("conn_max_lifetime_hours", cfg.Database.ConnMaxLifetime),
	)
	dbConn, err := di.ConnectDatabase(di.DatabaseConfig{
		ConnectionString: cfg.Database.ConnectionString,
		MaxOpenConns:     cfg.Database.MaxOpenConns,
		MaxIdleConns:     cfg.Database.MaxIdleConns,
		ConnMaxLifetime:  time.Duration(cfg.Database.ConnMaxLifetime) * time.Hour,
	})
	if err != nil {
		logger.Error("Failed to connect to database",
			sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
		)
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		logger.Info("Closing database connection...")
		if err := dbConn.Close(); err != nil {
			logger.Error("Error closing database connection",
				sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
			)
		} else {
			logger.Info("Database connection closed successfully")
		}
	}()
	logger.Info("Database connection established successfully")

	logger.Info("Starting database migrations...")
	if err := migration.RunMigrations(dbConn, logger); err != nil {
		logger.Error("Database migrations failed",
			sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
		)
		log.Fatalf("Failed to run database migrations: %v", err)
	}
	logger.Info("Database migrations completed successfully")

	logger.Info("Loading JWT keys...",
		sharedlogger.NewField("private_key_path", cfg.JWT.PrivateKeyPath),
		sharedlogger.NewField("public_key_path", cfg.JWT.PublicKeyPath),
	)
	privateKey, publicKey, err := jwt.LoadKeys(cfg.JWT.PrivateKeyPath, cfg.JWT.PublicKeyPath)
	if err != nil {
		logger.Error("Failed to load JWT keys",
			sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
		)
		log.Fatalf("Failed to load JWT keys: %v", err)
	}
	logger.Info("JWT keys loaded successfully")

	// Initialize encryption service
	var encryptionService *security.AESEncryptionService
	if cfg.JWT.EncryptionKey != "" {
		logger.Info("Initializing encryption service...")
		encryptionKey, err := base64.RawURLEncoding.DecodeString(cfg.JWT.EncryptionKey)
		if err != nil {
			logger.Error("Failed to decode encryption key",
				sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
			)
			log.Fatalf("Failed to decode encryption key: %v", err)
		}

		encryptionService, err = security.NewAESEncryptionService(encryptionKey)
		if err != nil {
			logger.Error("Failed to create encryption service",
				sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
			)
			log.Fatalf("Failed to create encryption service: %v", err)
		}
		logger.Info("Encryption service initialized successfully with provided key")
	} else {
		logger.Warn("JWT_ENCRYPTION_KEY not provided, generating temporary encryption key (NOT suitable for production)")
		// Generate a temporary encryption key for development
		// WARNING: This key will change on every restart, making old tokens invalid
		tempKey := make([]byte, 32) // AES-256
		if _, err := rand.Read(tempKey); err != nil {
			logger.Error("Failed to generate temporary encryption key",
				sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
			)
			log.Fatalf("Failed to generate temporary encryption key: %v", err)
		}

		var err error
		encryptionService, err = security.NewAESEncryptionService(tempKey)
		if err != nil {
			logger.Error("Failed to create encryption service",
				sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
			)
			log.Fatalf("Failed to create encryption service: %v", err)
		}
		logger.Warn("Temporary encryption service initialized - set JWT_ENCRYPTION_KEY in .env for production")
	}

	logger.Info("Setting up dependencies and services...")
	deps := di.Setup(
		dbConn,
		privateKey,
		publicKey,
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		encryptionService,
		logger,
	)
	logger.Info("Dependencies and services initialized successfully")

	logger.Info("Initializing Fiber application...")
	app := fiber.New(fiber.Config{
		AppName: "SSO Service",
	})
	logger.Info("Fiber application created successfully")

	logger.Info("Setting up middleware...")
	middleware.Setup(app, deps)
	logger.Info("Middleware setup completed successfully")

	logger.Info("Setting up routes...")
	router.Setup(app, deps, dbConn)
	logger.Info("Routes setup completed successfully")

	logger.Info("Starting HTTP server...",
		sharedlogger.NewField("port", cfg.Server.Port),
	)
	if err := server.Start(app, cfg.Server.Port, logger); err != nil {
		logger.Error("Server startup failed",
			sharedlogger.NewField(sharedlogger.FieldError, err.Error()),
		)
		log.Fatalf("Failed to start server: %v", err)
	}
}
