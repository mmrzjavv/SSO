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
	"context"
	"crypto/rsa"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
	"github.com/joho/godotenv"

	_ "sso/internal/delivery/http/swagger"      // Swagger annotations
	_ "sso/internal/delivery/http/swagger/docs" // Swagger docs

	"sso/internal/delivery/http/handler"
	"sso/internal/delivery/http/middleware"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
	"sso/internal/shared/clock"
	"sso/internal/shared/logger"
	"sso/internal/shared/uuid"
	"sso/internal/usecase/auth"
	"sso/internal/usecase/service"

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
	// Initialize logger (simple implementation for startup)
	appLogger := &SimpleLogger{}

	appLogger.Info("Starting SSO service...")

	// Load .env file (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// Load environment variables with defaults
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		// Default connection string for local development
		dbConnStr = "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
		appLogger.Info("Using default database connection string")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtIssuer := os.Getenv("JWT_ISSUER")
	if jwtIssuer == "" {
		jwtIssuer = "sso-service"
	}

	jwtAudience := os.Getenv("JWT_AUDIENCE")
	if jwtAudience == "" {
		jwtAudience = "sso-clients"
	}

	// Initialize database connection
	appLogger.Info("Connecting to database...")
	dbConfig := sqlserver.Config{
		ConnectionString: dbConnStr,
		MaxOpenConns:     25,
		MaxIdleConns:     5,
		ConnMaxLifetime:  time.Hour,
	}

	dbConn, err := sqlserver.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	appLogger.Info("Database connection established")

	// Run migrations
	appLogger.Info("Running database migrations...")
	migrator := sqlserver.NewMigrator(dbConn)

	// Try multiple migration paths
	migrationPaths := []string{
		"/app/migrations",
		"./internal/infrastructure/persistence/sqlserver/migrations",
		"./migrations",
	}

	var migrationsPath string
	for _, path := range migrationPaths {
		if _, err := os.Stat(path); err == nil {
			migrationsPath = path
			break
		}
	}

	if migrationsPath != "" {
		if err := migrator.RunMigrations(migrationsPath); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}
		appLogger.Info("Database migrations completed")
	} else {
		appLogger.Warn("Migrations directory not found, skipping migrations")
	}

	// Initialize shared services
	clockService := clock.NewRealClock()
	uuidGen := uuid.NewUUIDGenerator()

	// Initialize repositories
	userRepo := sqlserver.NewUserRepository(dbConn)
	sessionRepo := sqlserver.NewSessionRepository(dbConn)
	auditLogger := sqlserver.NewAuditLogger(dbConn)

	// Initialize security services
	passwordHasher := security.NewArgon2idHasher()
	tokenHasher := security.NewSHA256TokenHasher()

	// Load JWT keys (simplified - in production, load from files/env)
	privateKey, publicKey, err := loadJWTKeys()
	if err != nil {
		log.Fatalf("Failed to load JWT keys: %v", err)
	}
	jwtService := security.NewJWTServiceRS256(privateKey, publicKey, jwtIssuer, jwtAudience)

	// Initialize use case services
	userService := service.NewUserService(userRepo, passwordHasher)
	tokenService := service.NewTokenService(jwtService, clockService, jwtIssuer, jwtAudience)
	sessionService := service.NewSessionService(sessionRepo, tokenHasher)
	auditService := service.NewAuditService(auditLogger, uuidGen, clockService)
	authService := service.NewAuthService(userService, tokenService, sessionService, clockService)

	// Initialize use cases
	loginUseCase := auth.NewLoginUseCase(authService, auditService)
	refreshUseCase := auth.NewRefreshTokenUseCase(authService, auditService)
	logoutUseCase := auth.NewLogoutUseCase(authService, auditService)

	// Initialize handlers
	errorMapper := handler.NewErrorMapper(clockService, appLogger)
	authHandler := handler.NewAuthHandler(loginUseCase, refreshUseCase, logoutUseCase, clockService, errorMapper)

	// Initialize middlewares
	jwtMiddleware := middleware.NewJWTMiddleware(tokenService, clockService, appLogger)
	activeUserMiddleware := middleware.NewActiveUserMiddleware(clockService, appLogger)
	requestIDMiddleware := middleware.NewRequestIDMiddleware()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "SSO Service",
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Request-ID",
	}))
	app.Use(requestIDMiddleware.Handle())

	// Swagger documentation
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

	// Health check endpoint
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

	// API routes
	// @title SSO Service API
	// @version 1.0
	// @description Production-grade SSO service with Clean Architecture
	// @host localhost:8080
	// @BasePath /api/v1
	api := app.Group("/api/v1")

	// Auth routes (public)
	auth := api.Group("/auth")
	// @Summary User login
	// @Description Authenticate user with email and password
	// @Tags authentication
	// @Accept json
	// @Produce json
	// @Param request body dto.LoginRequest true "Login credentials"
	// @Success 200 {object} response.Response
	// @Router /auth/login [post]
	auth.Post("/login", authHandler.Login)
	// @Summary Refresh access token
	// @Description Refresh access token using refresh token
	// @Tags authentication
	// @Accept json
	// @Produce json
	// @Param request body dto.RefreshTokenRequest true "Refresh token"
	// @Success 200 {object} response.Response
	// @Router /auth/refresh [post]
	auth.Post("/refresh", authHandler.RefreshToken)

	// Protected routes
	protected := api.Group("/auth", jwtMiddleware.RequireAuth(), activeUserMiddleware.RequireActiveUser())
	// @Summary User logout
	// @Description Revoke user session
	// @Tags authentication
	// @Accept json
	// @Produce json
	// @Security BearerAuth
	// @Param request body dto.LogoutRequest true "Logout request"
	// @Success 200 {object} response.Response
	// @Router /auth/logout [post]
	protected.Post("/logout", authHandler.Logout)

	// Serve frontend static files (after API routes to avoid conflicts)
	app.Static("/", "./frontend")

	appLogger.Info(fmt.Sprintf("SSO service started on port %s", port))
	appLogger.Info("Swagger UI available at: http://localhost:" + port + "/swagger")

	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down SSO service...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("Error shutting down server: %v", err)
	}

	appLogger.Info("SSO service stopped")
}

// SimpleLogger is a basic logger implementation for startup
type SimpleLogger struct{}

func (l *SimpleLogger) Info(msg string, fields ...logger.Field) {
	log.Printf("[INFO] %s", msg)
}

func (l *SimpleLogger) Warn(msg string, fields ...logger.Field) {
	log.Printf("[WARN] %s", msg)
}

func (l *SimpleLogger) Error(msg string, fields ...logger.Field) {
	log.Printf("[ERROR] %s", msg)
}

func (l *SimpleLogger) WithFields(fields ...logger.Field) logger.Logger {
	return l
}

func (l *SimpleLogger) WithRequestID(requestID string) logger.Logger {
	return l
}

func (l *SimpleLogger) WithError(err error) logger.Logger {
	return l
}

// loadJWTKeys loads RSA keys (simplified - generate keys in production)
func loadJWTKeys() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	// For development, generate keys on the fly
	// In production, load from files or environment variables
	privateKeyPath := os.Getenv("JWT_PRIVATE_KEY_PATH")
	publicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")

	if privateKeyPath != "" && publicKeyPath != "" {
		return loadKeysFromFiles(privateKeyPath, publicKeyPath)
	}

	// Generate temporary keys for development
	return generateTempKeys()
}

func loadKeysFromFiles(privatePath, publicPath string) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKeyData, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, nil, err
	}

	publicKeyData, err := os.ReadFile(publicPath)
	if err != nil {
		return nil, nil, err
	}

	privateBlock, _ := pem.Decode(privateKeyData)
	if privateBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode private key")
	}

	privateKey, err := security.ParseRSAPrivateKeyFromPEM(privateKeyData)
	if err != nil {
		return nil, nil, err
	}

	publicBlock, _ := pem.Decode(publicKeyData)
	if publicBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode public key")
	}

	publicKey, err := security.ParseRSAPublicKeyFromPEM(publicKeyData)
	if err != nil {
		return nil, nil, err
	}

	return privateKey, publicKey, nil
}

func generateTempKeys() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	// This is a placeholder - in production, always use proper key files
	log.Println("[WARN] Using temporary JWT keys - not suitable for production")
	return security.GenerateRSAKeyPair(2048)
}
