package ports

import (
	"context"

	"sso/internal/delivery/http/dto"
)

// AuthService handles all authentication operations
// This interface defines the contract for authentication services
type AuthService interface {
	// Login authenticates a user and returns access/refresh tokens
	Login(ctx context.Context, req dto.LoginRequest, ipAddress, userAgent string) (*dto.AuthResponse, error)

	// RefreshToken generates new tokens using a valid refresh token
	RefreshToken(ctx context.Context, req dto.RefreshTokenRequest, ipAddress, userAgent string) (*dto.AuthResponse, error)

	// Logout revokes a user's session
	Logout(ctx context.Context, userID string, refreshToken, ipAddress, userAgent string) error

	// Register initiates user registration by sending OTP to mobile number
	Register(ctx context.Context, req dto.RegisterRequest, ipAddress, userAgent string) (*dto.RegisterResponse, error)

	// VerifyOTP verifies the OTP code and creates the user account
	VerifyOTP(ctx context.Context, req dto.VerifyOTPRequest, ipAddress, userAgent string) (*dto.VerifyOTPResponse, error)

	// SendOTPForLogin sends an OTP code to the user's mobile number for login
	SendOTPForLogin(ctx context.Context, req dto.SendOTPForLoginRequest, ipAddress, userAgent string) (*dto.SendOTPForLoginResponse, error)

	// LoginWithOTP authenticates a user using mobile number and OTP code
	LoginWithOTP(ctx context.Context, req dto.LoginWithOTPRequest, ipAddress, userAgent string) (*dto.AuthResponse, error)

	// ChangePassword allows a user to change their own password
	ChangePassword(ctx context.Context, userID string, req dto.ChangePasswordRequest, ipAddress, userAgent string) error

	// AdminChangePassword allows an admin to change any user's password
	AdminChangePassword(ctx context.Context, adminUserID string, req dto.AdminChangePasswordRequest, ipAddress, userAgent string) error
}
