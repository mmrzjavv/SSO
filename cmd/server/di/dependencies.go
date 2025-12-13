package di

import (
	"time"

	"crypto/rsa"

	"sso/internal/delivery/http/handler"
	"sso/internal/delivery/http/middleware"
	"sso/internal/domain/repository"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
	"sso/internal/shared/clock"
	"sso/internal/shared/logger"
	"sso/internal/shared/uuid"
	"sso/internal/usecase/auth"
	"sso/internal/usecase/ports"
	"sso/internal/usecase/service"
)

// Dependencies holds all application dependencies
type Dependencies struct {
	// Repositories
	UserRepo    repository.UserRepository
	SessionRepo repository.SessionRepository

	// Services
	UserService    ports.UserService
	TokenService   ports.TokenService
	SessionService ports.SessionService
	AuditService   ports.AuditService
	AuthService    ports.AuthService

	// Use Cases
	LoginUseCase   *auth.LoginUseCase
	RefreshUseCase *auth.RefreshTokenUseCase
	LogoutUseCase  *auth.LogoutUseCase

	// Handlers
	AuthHandler *handler.AuthHandler

	// Middlewares
	JWTMiddleware        *middleware.JWTMiddleware
	ActiveUserMiddleware *middleware.ActiveUserMiddleware
	RequestIDMiddleware  *middleware.RequestIDMiddleware
}

// Initialize creates and wires all dependencies
func Initialize(
	dbConn sqlserver.Connection,
	privateKey *rsa.PrivateKey,
	publicKey *rsa.PublicKey,
	jwtIssuer string,
	jwtAudience string,
	appLogger logger.Logger,
) *Dependencies {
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

	return &Dependencies{
		UserRepo:             userRepo,
		SessionRepo:          sessionRepo,
		UserService:          userService,
		TokenService:         tokenService,
		SessionService:       sessionService,
		AuditService:         auditService,
		AuthService:          authService,
		LoginUseCase:         loginUseCase,
		RefreshUseCase:       refreshUseCase,
		LogoutUseCase:        logoutUseCase,
		AuthHandler:          authHandler,
		JWTMiddleware:        jwtMiddleware,
		ActiveUserMiddleware: activeUserMiddleware,
		RequestIDMiddleware:  requestIDMiddleware,
	}
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	ConnectionString string
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  time.Duration
}

// NewDatabaseConnection creates a new database connection
func NewDatabaseConnection(cfg DatabaseConfig) (sqlserver.Connection, error) {
	dbConfig := sqlserver.Config{
		ConnectionString: cfg.ConnectionString,
		MaxOpenConns:     cfg.MaxOpenConns,
		MaxIdleConns:     cfg.MaxIdleConns,
		ConnMaxLifetime:  cfg.ConnMaxLifetime,
	}

	return sqlserver.NewConnection(dbConfig)
}
