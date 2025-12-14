package middleware

import (
	"github.com/gofiber/fiber/v2"

	"sso/internal/shared/clock"
	"sso/internal/shared/logger"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
)

// ActiveUserMiddleware ensures the user is active
type ActiveUserMiddleware struct {
	clock  clock.Clock
	logger logger.Logger
}

// NewActiveUserMiddleware creates a new active user middleware
func NewActiveUserMiddleware(
	clock clock.Clock,
	logger logger.Logger,
) *ActiveUserMiddleware {
	return &ActiveUserMiddleware{
		clock:  clock,
		logger: logger,
	}
}

// RequireActiveUser is the middleware function
func (m *ActiveUserMiddleware) RequireActiveUser() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID", "")
		log := m.logger.WithRequestID(requestID)

		// Get is_active from context (set by JWT middleware)
		isActive, ok := c.Locals("is_active").(bool)
		if !ok {
			log.Warn("is_active not found in context", logger.NewField(logger.FieldIPAddress, c.IP()))
			resp := response.NewError[interface{}](m.clock, fiber.StatusForbidden, c.Route().Path, messages.Get(messages.CodeUserInactive))
			return c.Status(fiber.StatusForbidden).JSON(resp)
		}

		if !isActive {
			userID := c.Locals("user_id")
			log.Warn("Inactive user attempted access",
				logger.NewField(logger.FieldUserID, userID),
				logger.NewField(logger.FieldIPAddress, c.IP()),
				logger.NewField("route", c.Route().Path),
			)
			resp := response.NewError[interface{}](m.clock, fiber.StatusForbidden, c.Route().Path, messages.Get(messages.CodeUserInactive))
			return c.Status(fiber.StatusForbidden).JSON(resp)
		}

		log.Info("Active user check passed",
			logger.NewField(logger.FieldUserID, c.Locals("user_id")),
			logger.NewField(logger.FieldIPAddress, c.IP()),
			logger.NewField("route", c.Route().Path),
		)

		return c.Next()
	}
}
