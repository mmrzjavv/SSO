package messages

// Message codes - organized by category
const (
	// Authentication errors
	CodeInvalidCredentials = "AUTH_INVALID_CREDENTIALS"
	CodeUserInactive       = "AUTH_USER_INACTIVE"
	CodeTokenInvalid       = "AUTH_TOKEN_INVALID"
	CodeTokenExpired       = "AUTH_TOKEN_EXPIRED"
	CodeUnauthorized       = "AUTH_UNAUTHORIZED"
	CodeMissingAuthHeader  = "AUTH_MISSING_HEADER"
	CodeInvalidAuthFormat  = "AUTH_INVALID_FORMAT"

	// Validation errors
	CodeInvalidInput    = "VALIDATION_INVALID_INPUT"
	CodeValidationError = "VALIDATION_ERROR"

	// Not found errors
	CodeNotFound        = "NOT_FOUND"
	CodeUserNotFound    = "USER_NOT_FOUND"
	CodeSessionNotFound = "SESSION_NOT_FOUND"

	// Internal errors
	CodeInternalError = "INTERNAL_ERROR"
	CodeDatabaseError = "DATABASE_ERROR"

	// Conflict errors
	CodeAlreadyExists = "ALREADY_EXISTS"

	// Success messages
	CodeLoginSuccess              = "SUCCESS_LOGIN"
	CodeLogoutSuccess             = "SUCCESS_LOGOUT"
	CodeRefreshSuccess            = "SUCCESS_REFRESH"
	CodeGetProfileSuccess         = "SUCCESS_GET_PROFILE"
	CodeRequestSuccess            = "SUCCESS_REQUEST"
	CodeOperationSuccess          = "SUCCESS_OPERATION"
	CodeChangePasswordSuccess     = "SUCCESS_CHANGE_PASSWORD"
	CodeAdminChangePasswordSuccess = "SUCCESS_ADMIN_CHANGE_PASSWORD"

	// Log messages
	CodeLogRequestFailed = "LOG_REQUEST_FAILED"
)

// Persian messages map
var persianMessages = map[string]string{
	// Authentication errors
	CodeInvalidCredentials: "نام کاربری یا رمز عبور اشتباه است",
	CodeUserInactive:       "حساب کاربری شما غیرفعال است",
	CodeTokenInvalid:       "توکن معتبر نیست",
	CodeTokenExpired:       "توکن منقضی شده است",
	CodeUnauthorized:       "دسترسی غیرمجاز",
	CodeMissingAuthHeader:  "هدر احراز هویت یافت نشد",
	CodeInvalidAuthFormat:  "فرمت هدر احراز هویت نامعتبر است",

	// Validation errors
	CodeInvalidInput:    "ورودی نامعتبر است",
	CodeValidationError: "خطا در اعتبارسنجی داده‌ها",

	// Not found errors
	CodeNotFound:        "یافت نشد",
	CodeUserNotFound:    "کاربر یافت نشد",
	CodeSessionNotFound: "جلسه یافت نشد",

	// Internal errors
	CodeInternalError: "خطای داخلی سرور",
	CodeDatabaseError: "خطا در ارتباط با پایگاه داده",

	// Conflict errors
	CodeAlreadyExists: "قبلاً ثبت شده است",

	// Success messages
	CodeLoginSuccess:               "ورود با موفقیت انجام شد",
	CodeLogoutSuccess:              "خروج با موفقیت انجام شد",
	CodeRefreshSuccess:             "توکن با موفقیت تازه‌سازی شد",
	CodeGetProfileSuccess:          "دریافت اطلاعات کاربر با موفقیت انجام شد",
	CodeRequestSuccess:             "درخواست با موفقیت انجام شد",
	CodeOperationSuccess:           "عملیات با موفقیت انجام شد",
	CodeChangePasswordSuccess:      "رمز عبور با موفقیت تغییر یافت",
	CodeAdminChangePasswordSuccess: "رمز عبور کاربر با موفقیت تغییر یافت",

	// Log messages
	CodeLogRequestFailed: "درخواست ناموفق",
}

// MessageBuilder provides methods to get messages by code
type MessageBuilder struct{}

// NewMessageBuilder creates a new message builder
func NewMessageBuilder() *MessageBuilder {
	return &MessageBuilder{}
}

// Get returns the Persian message for the given code
// If the code is not found, returns the internal error message
func (mb *MessageBuilder) Get(code string) string {
	if msg, ok := persianMessages[code]; ok {
		return msg
	}
	return persianMessages[CodeInternalError]
}

// GetWithDefault returns the Persian message for the given code
// If the code is not found, returns the provided default message
func (mb *MessageBuilder) GetWithDefault(code string, defaultMsg string) string {
	if msg, ok := persianMessages[code]; ok {
		return msg
	}
	return defaultMsg
}

// Global message builder instance
var defaultBuilder = NewMessageBuilder()

// Get is a convenience function that uses the default message builder
func Get(code string) string {
	return defaultBuilder.Get(code)
}

// GetWithDefault is a convenience function that uses the default message builder
func GetWithDefault(code string, defaultMsg string) string {
	return defaultBuilder.GetWithDefault(code, defaultMsg)
}


