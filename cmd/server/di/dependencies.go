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
	"sso/internal/shared/logger"
	"sso/internal/usecase/ports"
	"sso/internal/usecase/service"
)

// Dependencies holds all application dependencies
type Dependencies struct {
	AuthHandler          *handler.AuthHandler
	JWTMiddleware        *middleware.JWTMiddleware
	ActiveUserMiddleware *middleware.ActiveUserMiddleware
	RequestIDMiddleware  *middleware.RequestIDMiddleware
	RedisService         ports.RedisService // Redis utility service
	HTTPClientService    *http.Client       // HTTP client utility service
}

// Setup initializes and wires all application dependencies
// This creates the single core AuthService and wires everything together
func Setup(
	dbConn sqlserver.Connection,
	privateKey *rsa.PrivateKey,
	publicKey *rsa.PublicKey,
	jwtIssuer string,
	jwtAudience string,
	encryptionService *security.AESEncryptionService,
	redisService ports.RedisService,
	httpClientService *http.Client,
	smsAPIKey, smsUsername, smsLineNumber string,
	smsTemplateID int,
	smsAPIBaseURL string,
	appLogger logger.Logger,
) *Dependencies {
	appLogger.Info("Initializing repositories...")
	userRepo := sqlserver.NewUserRepository(dbConn)
	sessionRepo := sqlserver.NewSessionRepository(dbConn)
	auditLogger := sqlserver.NewAuditLogger(dbConn)
	appLogger.Info("Repositories initialized")

	appLogger.Info("Initializing security helpers...")
	passwordHasher := security.NewArgon2idHasher()
	jwtService := security.NewJWTServiceRS256(privateKey, publicKey, jwtIssuer, jwtAudience, encryptionService)
	appLogger.Info("Security helpers initialized")

	appLogger.Info("Initializing core AuthService...")
	// THE core SSO service - all authentication logic lives here
	authService := service.NewAuthService(
		userRepo,
		sessionRepo,
		auditLogger,
		jwtService,
		passwordHasher,
		redisService,
		httpClientService,
		jwtIssuer,
		jwtAudience,
		smsAPIKey,
		smsUsername,
		smsLineNumber,
		smsTemplateID,
		smsAPIBaseURL,
	)
	appLogger.Info("Core AuthService initialized")

	appLogger.Info("Initializing handlers...")
	// Auth handler - just HTTP, all logic is in AuthService
	authHandler := handler.NewAuthHandler(authService, appLogger)
	appLogger.Info("Handlers initialized")

	appLogger.Info("Initializing middleware...")
	jwtMiddleware := middleware.NewJWTMiddleware(authService, appLogger)
	activeUserMiddleware := middleware.NewActiveUserMiddleware(appLogger)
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
func ConnectHTTPClient(cfg HTTPClientConfig) *http.Client {
	httpConfig := http.Config{
		BaseURL: cfg.BaseURL,
		Timeout: cfg.Timeout,
		Logger:  cfg.Logger,
	}

	return http.NewHTTPClient(httpConfig)
}
