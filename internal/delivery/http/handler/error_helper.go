package handler

import (
	"github.com/gofiber/fiber/v2"

	domainerrors "sso/internal/shared/errors"
	"sso/internal/shared/messages"
	"sso/internal/shared/response"
)

// mapErrorToHTTP converts domain errors into HTTP error responses
// This is a simple helper function - no need for a service
func mapErrorToHTTP(c *fiber.Ctx, err error, operation string) error {
	// Convert to app error (includes user-friendly Persian message)
	appErr := convertToAppError(err)
	// Map error code to HTTP status code
	status := getHTTPStatus(appErr.Code)

	// Return error response with user-friendly message
	resp := response.NewErrorWithDetailsSimple[interface{}](status, operation, appErr.InternalMessage, appErr.ClientMessage)
	return c.Status(status).JSON(resp)
}

// convertToAppError converts a domain error to an AppError
func convertToAppError(err error) *domainerrors.AppError {
	// Check if it's already a domain error
	domainErr, ok := err.(*domainerrors.DomainError)
	if ok {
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
func getHTTPStatus(code string) int {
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

