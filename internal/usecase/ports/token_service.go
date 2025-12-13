package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// TokenService defines token service operations
type TokenService interface {
	GenerateAccessToken(ctx context.Context, userID uuid.UUID, isActive bool) (string, error)
	GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error)
	ValidateAccessToken(ctx context.Context, token string) (*TokenClaims, error)
	ValidateRefreshToken(ctx context.Context, token string) (*TokenClaims, error)
}

// TokenClaims represents JWT token claims
type TokenClaims struct {
	Subject  string    `json:"sub"`      // User ID
	IsActive bool      `json:"is_active"`
	Issuer   string    `json:"iss"`
	Audience string    `json:"aud"`
	IssuedAt time.Time `json:"iat"`
	ExpiresAt time.Time `json:"exp"`
}
