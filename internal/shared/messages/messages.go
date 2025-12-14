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
	CodeInvalidOTP         = "AUTH_INVALID_OTP"
	CodeExpiredOTP          = "AUTH_EXPIRED_OTP"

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
	CodeAlreadyExists        = "ALREADY_EXISTS"
	CodeUserAlreadyExists    = "USER_ALREADY_EXISTS"

	// Success messages
	CodeLoginSuccess              = "SUCCESS_LOGIN"
	CodeLogoutSuccess             = "SUCCESS_LOGOUT"
	CodeRefreshSuccess            = "SUCCESS_REFRESH"
	CodeGetProfileSuccess         = "SUCCESS_GET_PROFILE"
	CodeRequestSuccess            = "SUCCESS_REQUEST"
	CodeOperationSuccess          = "SUCCESS_OPERATION"
	CodeChangePasswordSuccess     = "SUCCESS_CHANGE_PASSWORD"
	CodeAdminChangePasswordSuccess = "SUCCESS_ADMIN_CHANGE_PASSWORD"
	CodeOTPSentSuccess            = "SUCCESS_OTP_SENT"
	CodeUserRegisteredSuccess     = "SUCCESS_USER_REGISTERED"

	// Log messages
	CodeLogRequestFailed = "LOG_REQUEST_FAILED"
)

// Persian messages map
var persianMessages = map[string]string{
	// Authentication errors
	CodeInvalidCredentials: "شماره موبایل یا رمز عبور اشتباه است",
	CodeUserInactive:       "حساب کاربری شما غیرفعال است",
	CodeTokenInvalid:       "توکن احراز هویت معتبر نیست. لطفاً دوباره وارد شوید",
	CodeTokenExpired:       "توکن احراز هویت منقضی شده است. لطفاً دوباره وارد شوید",
	CodeUnauthorized:       "برای دسترسی به این بخش، لطفاً وارد حساب کاربری خود شوید",
	CodeMissingAuthHeader:  "لطفاً ابتدا وارد حساب کاربری خود شوید",
	CodeInvalidAuthFormat:  "فرمت توکن احراز هویت نامعتبر است. لطفاً دوباره وارد شوید",
	CodeInvalidOTP:          "کد تایید وارد شده اشتباه است. لطفاً کد صحیح را وارد کنید",
	CodeExpiredOTP:          "کد تایید منقضی شده است. لطفاً کد جدید درخواست کنید",

	// Validation errors
	CodeInvalidInput:    "اطلاعات ارسالی نامعتبر است. لطفاً تمام فیلدهای الزامی را به درستی پر کنید",
	CodeValidationError: "خطا در اعتبارسنجی اطلاعات. لطفاً اطلاعات را بررسی و دوباره تلاش کنید",

	// Not found errors
	CodeNotFound:        "مورد درخواستی یافت نشد",
	CodeUserNotFound:    "کاربری با این مشخصات یافت نشد",
	CodeSessionNotFound: "نشست کاربری یافت نشد. لطفاً دوباره وارد شوید",

	// Internal errors
	CodeInternalError: "خطای داخلی سرور رخ داده است. لطفاً بعداً تلاش کنید",
	CodeDatabaseError: "خطا در ارتباط با پایگاه داده. لطفاً بعداً تلاش کنید",

	// Conflict errors
	CodeAlreadyExists:     "این مورد قبلاً در سیستم ثبت شده است",
	CodeUserAlreadyExists: "کاربری با این شماره موبایل قبلاً در سیستم ثبت شده است. لطفاً وارد شوید",

	// Success messages
	CodeLoginSuccess:               "ورود به حساب کاربری با موفقیت انجام شد",
	CodeLogoutSuccess:              "خروج از حساب کاربری با موفقیت انجام شد",
	CodeRefreshSuccess:             "توکن احراز هویت با موفقیت تازه‌سازی شد",
	CodeGetProfileSuccess:          "اطلاعات حساب کاربری با موفقیت دریافت شد",
	CodeRequestSuccess:             "درخواست شما با موفقیت انجام شد",
	CodeOperationSuccess:           "عملیات با موفقیت انجام شد",
	CodeChangePasswordSuccess:      "رمز عبور شما با موفقیت تغییر یافت",
	CodeAdminChangePasswordSuccess: "رمز عبور کاربر با موفقیت تغییر یافت",
	CodeOTPSentSuccess:              "کد تایید ۶ رقمی به شماره موبایل شما ارسال شد. لطفاً کد را وارد کنید",
	CodeUserRegisteredSuccess:      "ثبت‌نام شما با موفقیت انجام شد. اکنون می‌توانید وارد شوید",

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


