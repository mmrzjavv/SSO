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
}
