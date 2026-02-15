package dto

import "time"

// LoginRequest represents a login request
type LoginRequest struct {
	MobileNumber string `json:"mobile_number" validate:"required"`
	Password     string `json:"password" validate:"required,min=8"`
}

// RefreshTokenRequest represents a refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// AuthResponse represents an authentication response
type AuthResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"` // seconds
	UserID       string    `json:"user_id"`
	MobileNumber string    `json:"mobile_number"`
	Email        *string   `json:"email,omitempty"`
	IsActive     bool      `json:"is_active"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// LogoutRequest represents a logout request
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// RegisterRequest represents a user registration request
type RegisterRequest struct {
	MobileNumber         string  `json:"mobile_number" validate:"required"`
	NationalIdentityCode string  `json:"national_identity_code" validate:"required"`
	Password             string  `json:"password" validate:"required,min=8"`
	BirthDate            string  `json:"birth_date" validate:"required"` // Format: YYYY-MM-DD
	FirstName            *string `json:"first_name,omitempty"`
	LastName             *string `json:"last_name,omitempty"`
	Email                *string `json:"email,omitempty" validate:"omitempty,email"`
}

// VerifyOTPRequest represents an OTP verification request
type VerifyOTPRequest struct {
	MobileNumber string `json:"mobile_number" validate:"required"`
	OTPCode      string `json:"otp_code" validate:"required,len=6"`
}

// RegisterResponse represents a registration response
type RegisterResponse struct {
	Message      string  `json:"message"`
	MobileNumber string  `json:"mobile_number"`
	OtpCode      *string `json:"otp_code,omitempty"` // Only set when DEBUG_OTP=1 (testing)
}

// VerifyOTPResponse represents an OTP verification response
type VerifyOTPResponse struct {
	Message      string `json:"message"`
	UserID       string `json:"user_id"`
	MobileNumber string `json:"mobile_number"`
}

// SendOTPForLoginRequest represents a request to send OTP for login
type SendOTPForLoginRequest struct {
	MobileNumber string `json:"mobile_number" validate:"required"`
}

// SendOTPForLoginResponse represents a response after sending OTP for login
type SendOTPForLoginResponse struct {
	Message      string `json:"message"`
	MobileNumber string `json:"mobile_number"`
}

// LoginWithOTPRequest represents a login request with OTP
type LoginWithOTPRequest struct {
	MobileNumber string `json:"mobile_number" validate:"required"`
	OTPCode      string `json:"otp_code" validate:"required,len=6"`
}

// UserResponse represents user data response
type UserResponse struct {
	ID                   string     `json:"id"`
	BirthDate            time.Time  `json:"birth_date"`
	MobileNumber         string     `json:"mobile_number"`
	NationalIdentityCode string     `json:"national_identity_code"`
	FirstName            *string    `json:"first_name,omitempty"`
	LastName             *string    `json:"last_name,omitempty"`
	FatherName           *string    `json:"father_name,omitempty"`
	Gender               *string    `json:"gender,omitempty"`
	DeathStatus          *string    `json:"death_status,omitempty"`
	IDSerie              *string    `json:"id_serie,omitempty"`
	IDSerial             *string    `json:"id_serial,omitempty"`
	CertificateNumber    *string    `json:"certificate_number,omitempty"`
	Email                *string    `json:"email,omitempty"`
	PhoneNumberConfirmed bool       `json:"phone_number_confirmed"`
	IsActive             bool       `json:"is_active"`
	LastLoginAt          *time.Time `json:"last_login_at,omitempty"`
	ShahkarVerification  bool       `json:"shahkar_verification"`
	NIDVerification      bool       `json:"nid_verification"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// ChangePasswordRequest represents a self change password request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

// AdminChangePasswordRequest represents an admin change password request
type AdminChangePasswordRequest struct {
	UserID      string `json:"user_id" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}
