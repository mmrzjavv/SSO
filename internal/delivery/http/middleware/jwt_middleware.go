package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"sso/internal/shared/logger"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
	"sso/internal/usecase/service"
)

// JWTMiddleware provides JWT verification middleware
type JWTMiddleware struct {
	authService *service.AuthService
	logger      logger.Logger
}

// NewJWTMiddleware creates a new JWT middleware
func NewJWTMiddleware(
	authService *service.AuthService,
	logger logger.Logger,
) *JWTMiddleware {
	return &JWTMiddleware{
		authService: authService,
		logger:      logger,
	}
}

// RequireAuth is the middleware function
func (m *JWTMiddleware) RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID", "")
		log := m.logger.WithRequestID(requestID)

		// Extract token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			log.Warn("Missing authorization header", logger.NewField(logger.FieldIPAddress, c.IP()))
			resp := response.NewErrorSimple[interface{}](fiber.StatusUnauthorized, c.Route().Path, messages.Get(messages.CodeMissingAuthHeader))
			return c.Status(fiber.StatusUnauthorized).JSON(resp)
		}

		// Extract Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			log.Warn("Invalid authorization header format", logger.NewField(logger.FieldIPAddress, c.IP()))
			resp := response.NewErrorSimple[interface{}](fiber.StatusUnauthorized, c.Route().Path, messages.Get(messages.CodeInvalidAuthFormat))
			return c.Status(fiber.StatusUnauthorized).JSON(resp)
		}

		token := parts[1]

		// Validate token
		claims, err := m.authService.ValidateAccessToken(c.Context(), token)
		if err != nil {
			log.Error("Token validation failed",
				logger.NewField(logger.FieldError, err.Error()),
				logger.NewField(logger.FieldIPAddress, c.IP()),
			)
			resp := response.NewErrorSimple[interface{}](fiber.StatusUnauthorized, c.Route().Path, messages.Get(messages.CodeTokenInvalid))
			return c.Status(fiber.StatusUnauthorized).JSON(resp)
		}

		// Store claims in context
		c.Locals("user_id", claims.UserClaims.ID.String())
		c.Locals("is_active", claims.UserClaims.IsActive)
		c.Locals("user_claims", claims.UserClaims) // Store full user claims for access in handlers

		log.Info("JWT token validated successfully",
			logger.NewField(logger.FieldUserID, claims.UserClaims.ID.String()),
			logger.NewField("is_active", claims.UserClaims.IsActive),
			logger.NewField(logger.FieldIPAddress, c.IP()),
		)

		return c.Next()
	}
}
