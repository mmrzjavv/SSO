package handler

import (
	"github.com/gofiber/fiber/v2"

	"sso/internal/shared/clock"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/shared/logger"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
)

// ErrorMapper converts domain errors into HTTP error responses
// It maps error codes to HTTP status codes and formats error messages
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

// MapError converts an error to an HTTP error response
// Steps:
// 1. Convert domain error to app error (with user-friendly message)
// 2. Map error code to HTTP status code
// 3. Log the error for debugging
// 4. Return formatted error response
func (m *ErrorMapperImpl) MapError(c *fiber.Ctx, err error, operation string) error {
	requestID := c.Get("X-Request-ID", "")
	log := m.logger.WithRequestID(requestID)

	// Convert to app error (includes user-friendly Persian message)
	appErr := m.convertToAppError(err)
	// Map error code to HTTP status code
	status := m.getHTTPStatus(appErr.Code)

	// Log error for debugging (internal message, not user message)
	log.Error("Request failed",
		logger.NewField(logger.FieldOperation, operation),
		logger.NewField(logger.FieldError, appErr.InternalMessage),
		logger.NewField("error_code", appErr.Code),
		logger.NewField("http_status", status),
		logger.NewField(logger.FieldIPAddress, c.IP()),
		logger.NewField("method", c.Method()),
		logger.NewField("path", c.Path()),
	)

	// Return error response with user-friendly message and detailed error for debugging
	resp := response.NewErrorWithDetails[interface{}](m.clock, status, operation, appErr.InternalMessage, appErr.ClientMessage)
	return c.Status(status).JSON(resp)
}

// convertToAppError converts a domain error to an AppError
// AppError includes both internal (for logging) and client (for user) messages
func (m *ErrorMapperImpl) convertToAppError(err error) *domainerrors.AppError {
	// Check if it's already a domain error
	domainErr, ok := err.(*domainerrors.DomainError)
	if ok {
		// Convert to app error with Persian message
		return domainerrors.ConvertDomainErrorToAppError(domainErr)
	}

	// Check if it's already an AppError
	appErr, ok := err.(*domainerrors.AppError)
	if ok {
		return appErr
	}

	// Unknown error - treat as internal error
	errorMsg := err.Error()
	if errorMsg == "" {
		errorMsg = "Unknown error occurred"
	}
	return domainerrors.NewAppError(
		domainerrors.ErrCodeInternal,
		messages.Get(messages.CodeInternalError),
		errorMsg,
	)
}

// getHTTPStatus maps error code to HTTP status code
// This determines what HTTP status code to return based on the error type
func (m *ErrorMapperImpl) getHTTPStatus(code string) int {
	switch code {
	case domainerrors.ErrCodeNotFound:
		return fiber.StatusNotFound // 404
	case domainerrors.ErrCodeUnauthorized:
		return fiber.StatusUnauthorized // 401
	case domainerrors.ErrCodeForbidden:
		return fiber.StatusForbidden // 403
	case domainerrors.ErrCodeInvalidInput, domainerrors.ErrCodeValidation:
		return fiber.StatusBadRequest // 400
	case domainerrors.ErrCodeAlreadyExists:
		return fiber.StatusConflict // 409
	default:
		return fiber.StatusInternalServerError // 500
	}
}
