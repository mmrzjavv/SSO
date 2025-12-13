package handler

import (
	"github.com/gofiber/fiber/v2"

	"sso/internal/shared/clock"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/shared/logger"
	"sso/internal/shared/response"
)

// ErrorMapper maps domain errors to HTTP responses with Persian messages
type ErrorMapper interface {
	MapError(c *fiber.Ctx, err error, operation string) error
}

// ErrorMapperImpl implements ErrorMapper
type ErrorMapperImpl struct {
	clock  clock.Clock
	logger logger.Logger
}

// NewErrorMapper creates a new error mapper
func NewErrorMapper(clock clock.Clock, logger logger.Logger) ErrorMapper {
	return &ErrorMapperImpl{
		clock:  clock,
		logger: logger,
	}
}

// MapError maps an error to an HTTP response with Persian client message
func (m *ErrorMapperImpl) MapError(c *fiber.Ctx, err error, operation string) error {
	requestID := c.Get("X-Request-ID", "")
	log := m.logger.WithRequestID(requestID)

	// Convert to AppError if it's a DomainError
	var appErr *domainerrors.AppError
	domainErr, ok := err.(*domainerrors.DomainError)
	if ok {
		appErr = domainerrors.ConvertDomainErrorToAppError(domainErr)
	} else {
		// Unknown error - create generic AppError
		appErr = domainerrors.NewAppError(
			domainerrors.ErrCodeInternal,
			domainerrors.PersianInternalError,
			err.Error(),
		)
	}

	// Log internal error details (never expose to client)
	log.Error("Request failed",
		logger.NewField(logger.FieldOperation, operation),
		logger.NewField(logger.FieldError, appErr.InternalMessage),
		logger.NewField("error_code", appErr.Code),
		logger.NewField(logger.FieldIPAddress, c.IP()),
	)

	// Map error code to HTTP status
	status := m.mapErrorCodeToStatus(appErr.Code)
	
	// Return Persian message to client (never expose internal details)
	resp := response.NewError[interface{}](m.clock, status, operation, appErr.ClientMessage)
	return c.Status(status).JSON(resp)
}

// mapErrorCodeToStatus maps domain error codes to HTTP status codes
func (m *ErrorMapperImpl) mapErrorCodeToStatus(code string) int {
	switch code {
	case domainerrors.ErrCodeNotFound:
		return fiber.StatusNotFound
	case domainerrors.ErrCodeUnauthorized:
		return fiber.StatusUnauthorized
	case domainerrors.ErrCodeForbidden:
		return fiber.StatusForbidden
	case domainerrors.ErrCodeInvalidInput, domainerrors.ErrCodeValidation:
		return fiber.StatusBadRequest
	case domainerrors.ErrCodeAlreadyExists:
		return fiber.StatusConflict
	default:
		return fiber.StatusInternalServerError
	}
}

