package di

import (
	"time"

	"crypto/rsa"

	"sso/internal/delivery/http/handler"
	"sso/internal/delivery/http/middleware"
	"sso/internal/infrastructure/http"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/redis"
	"sso/internal/infrastructure/security"
	"sso/internal/shared/clock"
	"sso/internal/shared/logger"
	"sso/internal/shared/uuid"
	"sso/internal/usecase/ports"
	"sso/internal/usecase/service"
)

// Dependencies holds all application dependencies
type Dependencies struct {
	AuthHandler          *handler.AuthHandler
	JWTMiddleware        *middleware.JWTMiddleware
	ActiveUserMiddleware *middleware.ActiveUserMiddleware
	RequestIDMiddleware  *middleware.RequestIDMiddleware
	RedisService         ports.RedisService      // Redis utility service
	HTTPClientService    ports.HTTPClientService // HTTP client utility service
}

// Setup initializes and wires all application dependencies
// This function creates all services, repositories, handlers, and middleware
// and connects them together following dependency injection principles
func Setup(
	dbConn sqlserver.Connection,
	privateKey *rsa.PrivateKey,
	publicKey *rsa.PublicKey,
	jwtIssuer string,
	jwtAudience string,
	encryptionService *security.AESEncryptionService,
	redisService ports.RedisService,
	httpClientService ports.HTTPClientService,
	smsAPIKey, smsUsername, smsLineNumber string,
	smsTemplateID int,
	smsAPIBaseURL string,
	appLogger logger.Logger,
) *Dependencies {
	appLogger.Info("Initializing base services...")
	clockService := clock.NewRealClock()
	uuidGen := uuid.NewUUIDGenerator()
	appLogger.Info("Base services initialized")

	appLogger.Info("Initializing repositories...")
	userRepo := sqlserver.NewUserRepository(dbConn)
	sessionRepo := sqlserver.NewSessionRepository(dbConn)
	auditLogger := sqlserver.NewAuditLogger(dbConn)
	appLogger.Info("Repositories initialized")

	appLogger.Info("Initializing security services...")
	passwordHasher := security.NewArgon2idHasher()
	tokenHasher := security.NewSHA256TokenHasher()
	jwtService := security.NewJWTServiceRS256(privateKey, publicKey, jwtIssuer, jwtAudience, encryptionService)
	appLogger.Info("Security services initialized")

	appLogger.Info("Initializing core services...")
	// User service handles user operations (get, verify password)
	userService := service.NewUserService(userRepo, passwordHasher)
	// Token service handles JWT token generation and validation
	tokenService := service.NewTokenService(jwtService, clockService, jwtIssuer, jwtAudience)
	// Session service manages user sessions in the database
	sessionService := service.NewSessionService(sessionRepo, tokenHasher)
	// Audit service logs all authentication events
	auditService := service.NewAuditService(auditLogger, uuidGen, clockService)
	// Auth service coordinates login, logout, and token refresh (includes audit logging)
	authService := service.NewAuthService(userService, tokenService, sessionService, auditService, clockService, redisService, httpClientService, smsAPIKey, smsUsername, smsLineNumber, smsTemplateID, smsAPIBaseURL)
	appLogger.Info("Core services initialized")

	appLogger.Info("Initializing handlers...")
	// Error mapper converts domain errors to HTTP responses
	errorMapper := handler.NewErrorMapper(clockService, appLogger)
	// Auth handler handles HTTP requests for authentication endpoints
	authHandler := handler.NewAuthHandler(authService, userService, clockService, errorMapper, appLogger)
	appLogger.Info("Handlers initialized")

	appLogger.Info("Initializing middleware...")
	jwtMiddleware := middleware.NewJWTMiddleware(tokenService, clockService, appLogger)
	activeUserMiddleware := middleware.NewActiveUserMiddleware(clockService, appLogger)
	requestIDMiddleware := middleware.NewRequestIDMiddleware()
	appLogger.Info("Middleware initialized")

	appLogger.Info("All dependencies initialized successfully")
	return &Dependencies{
		AuthHandler:          authHandler,
		JWTMiddleware:        jwtMiddleware,
		ActiveUserMiddleware: activeUserMiddleware,
		RequestIDMiddleware:  requestIDMiddleware,
		RedisService:         redisService,
		HTTPClientService:    httpClientService,
	}
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	ConnectionString string
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  time.Duration
}

// ConnectDatabase establishes a connection to the database
func ConnectDatabase(cfg DatabaseConfig) (sqlserver.Connection, error) {
	dbConfig := sqlserver.Config{
		ConnectionString: cfg.ConnectionString,
		MaxOpenConns:     cfg.MaxOpenConns,
		MaxIdleConns:     cfg.MaxIdleConns,
		ConnMaxLifetime:  cfg.ConnMaxLifetime,
	}

	return sqlserver.NewConnection(dbConfig)
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Address  string
	Password string
	DB       int
	Logger   logger.Logger
}

// ConnectRedis establishes a connection to Redis
// If connection fails, it returns a no-op Redis client and logs a warning
// This allows the application to start even when Redis is not available
func ConnectRedis(cfg RedisConfig) ports.RedisService {
	redisConfig := redis.Config{
		Address:  cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	}

	redisService, err := redis.NewRedisClient(redisConfig)
	if err != nil {
		if cfg.Logger != nil {
			cfg.Logger.Warn("Failed to connect to Redis, using no-op client",
				logger.NewField("address", cfg.Address),
				logger.NewField("error", err.Error()),
			)
		}
		return redis.NewNoOpRedisClient()
	}

	return redisService
}

// HTTPClientConfig holds HTTP client configuration
type HTTPClientConfig struct {
	BaseURL string
	Timeout time.Duration
	Logger  logger.Logger
}

// ConnectHTTPClient creates a new HTTP client service
func ConnectHTTPClient(cfg HTTPClientConfig) ports.HTTPClientService {
	httpConfig := http.Config{
		BaseURL: cfg.BaseURL,
		Timeout: cfg.Timeout,
		Logger:  cfg.Logger,
	}

	return http.NewHTTPClient(httpConfig)
}
