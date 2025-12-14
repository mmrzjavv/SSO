package handler

import (
	"github.com/gofiber/fiber/v2"

	"sso/internal/shared/clock"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/shared/logger"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
)

// ErrorMapper maps domain errors to HTTP responses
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

// MapError maps an error to an HTTP response
func (m *ErrorMapperImpl) MapError(c *fiber.Ctx, err error, operation string) error {
	requestID := c.Get("X-Request-ID", "")
	log := m.logger.WithRequestID(requestID)

	appErr := m.convertToAppError(err)
	status := m.getHTTPStatus(appErr.Code)

	log.Error("Request failed",
		logger.NewField(logger.FieldOperation, operation),
		logger.NewField(logger.FieldError, appErr.InternalMessage),
		logger.NewField("error_code", appErr.Code),
		logger.NewField("http_status", status),
		logger.NewField(logger.FieldIPAddress, c.IP()),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	resp := response.NewError[interface{}](m.clock, status, operation, appErr.ClientMessage)
	return c.Status(status).JSON(resp)
}

// convertToAppError converts error to AppError
func (m *ErrorMapperImpl) convertToAppError(err error) *domainerrors.AppError {
	domainErr, ok := err.(*domainerrors.DomainError)
	if ok {
		return domainerrors.ConvertDomainErrorToAppError(domainErr)
	}

	return domainerrors.NewAppError(
		domainerrors.ErrCodeInternal,
		messages.Get(messages.CodeInternalError),
		err.Error(),
	)
}

// getHTTPStatus maps error code to HTTP status code
func (m *ErrorMapperImpl) getHTTPStatus(code string) int {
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
