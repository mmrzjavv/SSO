package errors

import (
	"fmt"
	"runtime"
	"strings"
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

// Persian error messages
const (
	// Authentication errors
	PersianInvalidCredentials = "نام کاربری یا رمز عبور اشتباه است"
	PersianUserInactive       = "حساب کاربری شما غیرفعال است"
	PersianTokenInvalid       = "توکن معتبر نیست"
	PersianTokenExpired       = "توکن منقضی شده است"
	PersianUnauthorized       = "دسترسی غیرمجاز"
	
	// Validation errors
	PersianInvalidInput       = "ورودی نامعتبر است"
	PersianValidationError    = "خطا در اعتبارسنجی داده‌ها"
	
	// Not found errors
	PersianNotFound           = "یافت نشد"
	PersianUserNotFound       = "کاربر یافت نشد"
	PersianSessionNotFound    = "جلسه یافت نشد"
	
	// Internal errors
	PersianInternalError      = "خطای داخلی سرور"
	PersianDatabaseError      = "خطا در ارتباط با پایگاه داده"
	
	// Conflict errors
	PersianAlreadyExists      = "قبلاً ثبت شده است"
)

// Error code to Persian message mapping
var errorCodeToPersian = map[string]string{
	ErrCodeNotFound:      PersianNotFound,
	ErrCodeUnauthorized:  PersianUnauthorized,
	ErrCodeForbidden:     PersianUserInactive,
	ErrCodeInvalidInput:  PersianInvalidInput,
	ErrCodeValidation:    PersianValidationError,
	ErrCodeInternal:       PersianInternalError,
	ErrCodeAlreadyExists:  PersianAlreadyExists,
}

// GetPersianMessage returns the Persian message for an error code
func GetPersianMessage(code string) string {
	if msg, ok := errorCodeToPersian[code]; ok {
		return msg
	}
	return PersianInternalError
}

// ConvertDomainErrorToAppError converts a DomainError to AppError with Persian message
func ConvertDomainErrorToAppError(domainErr *DomainError) *AppError {
	persianMsg := GetPersianMessage(domainErr.Code)
	
	// Override with specific messages for common cases
	switch domainErr.Code {
	case ErrCodeUnauthorized:
		if strings.Contains(domainErr.Message, "credentials") || strings.Contains(domainErr.Message, "password") {
			persianMsg = PersianInvalidCredentials
		} else if strings.Contains(domainErr.Message, "token") {
			persianMsg = PersianTokenInvalid
		}
	case ErrCodeForbidden:
		if strings.Contains(domainErr.Message, "inactive") {
			persianMsg = PersianUserInactive
		}
	case ErrCodeNotFound:
		if strings.Contains(domainErr.Message, "user") {
			persianMsg = PersianUserNotFound
		} else if strings.Contains(domainErr.Message, "session") {
			persianMsg = PersianSessionNotFound
		}
	}
	
	return &AppError{
		Code:            domainErr.Code,
		ClientMessage:   persianMsg,
		InternalMessage: domainErr.Error(),
		InternalError:   domainErr.Err,
		Stack:           captureStack(),
	}
}


