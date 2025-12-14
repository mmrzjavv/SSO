package errors

import (
	"fmt"
	"runtime"
	"strings"

	"sso/internal/shared/messages"
)

// AppError represents an application error with internal and client-facing messages
type AppError struct {
	Code            string
	ClientMessage   string // Persian (Farsi) message for client
	InternalMessage string // Technical message for logging
	InternalError   error  // Original error (never exposed to client)
	Stack           string // Stack trace (never exposed to client)
}

// Error implements the error interface
func (e *AppError) Error() string {
	return e.InternalMessage
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.InternalError
}

// NewAppError creates a new application error
func NewAppError(code, clientMessage, internalMessage string) *AppError {
	return &AppError{
		Code:            code,
		ClientMessage:   clientMessage,
		InternalMessage: internalMessage,
		Stack:           captureStack(),
	}
}

// NewAppErrorWithCause creates a new application error with a cause
func NewAppErrorWithCause(code, clientMessage, internalMessage string, err error) *AppError {
	return &AppError{
		Code:            code,
		ClientMessage:   clientMessage,
		InternalMessage: fmt.Sprintf("%s: %v", internalMessage, err),
		InternalError:   err,
		Stack:           captureStack(),
	}
}

// captureStack captures the stack trace (for internal logging only)
func captureStack() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// Message builder instance
var msgBuilder = messages.NewMessageBuilder()

// Legacy constants for backward compatibility (deprecated - use message builder instead)
var (
	PersianInvalidCredentials = messages.Get(messages.CodeInvalidCredentials)
	PersianUserInactive       = messages.Get(messages.CodeUserInactive)
	PersianTokenInvalid       = messages.Get(messages.CodeTokenInvalid)
	PersianTokenExpired       = messages.Get(messages.CodeTokenExpired)
	PersianUnauthorized       = messages.Get(messages.CodeUnauthorized)
	PersianInvalidInput       = messages.Get(messages.CodeInvalidInput)
	PersianValidationError    = messages.Get(messages.CodeValidationError)
	PersianNotFound           = messages.Get(messages.CodeNotFound)
	PersianUserNotFound       = messages.Get(messages.CodeUserNotFound)
	PersianSessionNotFound    = messages.Get(messages.CodeSessionNotFound)
	PersianInternalError      = messages.Get(messages.CodeInternalError)
	PersianDatabaseError      = messages.Get(messages.CodeDatabaseError)
	PersianAlreadyExists      = messages.Get(messages.CodeAlreadyExists)
)

// Error code to message code mapping
var errorCodeToMessageCode = map[string]string{
	ErrCodeNotFound:      messages.CodeNotFound,
	ErrCodeUnauthorized:  messages.CodeUnauthorized,
	ErrCodeForbidden:     messages.CodeUserInactive,
	ErrCodeInvalidInput:  messages.CodeInvalidInput,
	ErrCodeValidation:    messages.CodeValidationError,
	ErrCodeInternal:      messages.CodeInternalError,
	ErrCodeAlreadyExists: messages.CodeAlreadyExists,
}

// GetPersianMessage returns the Persian message for an error code using message builder
func GetPersianMessage(code string) string {
	if msgCode, ok := errorCodeToMessageCode[code]; ok {
		return msgBuilder.Get(msgCode)
	}
	return msgBuilder.Get(messages.CodeInternalError)
}

// ConvertDomainErrorToAppError converts a DomainError to AppError with Persian message
func ConvertDomainErrorToAppError(domainErr *DomainError) *AppError {
	persianMsg := GetPersianMessage(domainErr.Code)

	// Override with specific messages for common cases
	switch domainErr.Code {
	case ErrCodeUnauthorized:
		if strings.Contains(domainErr.Message, "credentials") || strings.Contains(domainErr.Message, "password") {
			persianMsg = msgBuilder.Get(messages.CodeInvalidCredentials)
		} else if strings.Contains(domainErr.Message, "token") {
			persianMsg = msgBuilder.Get(messages.CodeTokenInvalid)
		} else if strings.Contains(domainErr.Message, "OTP") || strings.Contains(domainErr.Message, "otp") {
			if strings.Contains(domainErr.Message, "expired") {
				persianMsg = msgBuilder.Get(messages.CodeExpiredOTP)
			} else {
				persianMsg = msgBuilder.Get(messages.CodeInvalidOTP)
			}
		}
	case ErrCodeForbidden:
		if strings.Contains(domainErr.Message, "inactive") {
			persianMsg = msgBuilder.Get(messages.CodeUserInactive)
		}
	case ErrCodeNotFound:
		if strings.Contains(domainErr.Message, "user") {
			persianMsg = msgBuilder.Get(messages.CodeUserNotFound)
		} else if strings.Contains(domainErr.Message, "session") {
			persianMsg = msgBuilder.Get(messages.CodeSessionNotFound)
		}
	case ErrCodeAlreadyExists:
		if strings.Contains(domainErr.Message, "mobile number") || strings.Contains(domainErr.Message, "user") {
			persianMsg = msgBuilder.Get(messages.CodeUserAlreadyExists)
		}
	}

	// Build internal message without the [CODE] prefix
	internalMsg := domainErr.Message
	if domainErr.Err != nil {
		internalMsg = fmt.Sprintf("%s: %v", domainErr.Message, domainErr.Err)
	}

	return &AppError{
		Code:            domainErr.Code,
		ClientMessage:   persianMsg,
		InternalMessage: internalMsg,
		InternalError:   domainErr.Err,
		Stack:           captureStack(),
	}
}
