// @title           SSO Service API
// @version         1.0
// @description     Authentication and user management API - login, register, OTP verification, password management
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"

	"sso/cmd/server/config"
	"sso/cmd/server/di"
	"sso/cmd/server/jwt"
	"sso/cmd/server/logger"
	"sso/cmd/server/middleware"
	"sso/cmd/server/router"
	"sso/cmd/server/server"

	"sso/internal/infrastructure/security"
	sharedlogger "sso/internal/shared/logger"
)

// main is the entry point of the SSO service
// It initializes all components in this order:
// 1. Load configuration from environment variables
// 2. Connect to database
// 3. Load JWT keys (RSA public/private keys)
// 4. Initialize encryption service (for JWT claims)
// 5. Setup all dependencies (services, handlers, middleware)
// 6. Setup HTTP server and routes
// 7. Start the server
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

	// Step 2.5: Connect to Redis (optional - uses no-op client if unavailable)
	redisService := di.ConnectRedis(di.RedisConfig{
		Address:  cfg.Redis.Address,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		Logger:   logger,
	})
	defer redisService.Close()

	// Test if Redis is actually connected
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := redisService.Ping(ctx); err == nil {
		logger.Info("Redis connected")
	}

	// Step 2.6: Initialize HTTP client service
	httpClientService := di.ConnectHTTPClient(di.HTTPClientConfig{
		BaseURL: "", // Can be configured via environment variable if needed
		Timeout: 30 * time.Second,
		Logger:  logger,
	})
	logger.Info("HTTP client service initialized")

	// Step 3: Load RSA keys for JWT signing/verification
	privateKey, publicKey, err := jwt.LoadKeys(cfg.JWT.PrivateKeyPath, cfg.JWT.PublicKeyPath)
	if err != nil {
		log.Fatalf("Failed to load JWT keys: %v", err)
	}
	logger.Info("JWT keys loaded")

	// Step 4: Initialize encryption service for JWT claims encryption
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

	// Step 5: Setup all dependencies (repositories, services, handlers, middleware)
	// This wires everything together using dependency injection
	deps := di.Setup(
		dbConn,
		privateKey,
		publicKey,
		cfg.JWT.Issuer,
		cfg.JWT.Audience,
		encryptionService,
		redisService,
		httpClientService,
		cfg.SMS.APIKey,
		cfg.SMS.Username,
		cfg.SMS.LineNumber,
		cfg.SMS.TemplateID,
		cfg.SMS.APIBaseURL,
		logger,
	)
	logger.Info("Dependencies initialized")

	// Step 6: Create HTTP server and setup routes
	app := fiber.New(fiber.Config{
		AppName: "SSO Service",
	})
	middleware.Setup(app, deps)     // Add middleware (JWT auth, request ID, etc.)
	router.Setup(app, deps, dbConn) // Add routes (login, refresh, logout, health)
	logger.Info("Server configured")

	// Step 7: Start the HTTP server
	logger.Info("Starting server", sharedlogger.NewField("port", cfg.Server.Port))
	if err := server.Start(app, cfg.Server.Port, logger); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
