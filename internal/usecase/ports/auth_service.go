package ports

import (
	"context"

	"sso/internal/delivery/http/dto"
)

// AuthService defines authentication service operations
type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
	RefreshToken(ctx context.Context, req dto.RefreshTokenRequest) (*dto.AuthResponse, error)
	Logout(ctx context.Context, userID string, refreshToken string) error
}
