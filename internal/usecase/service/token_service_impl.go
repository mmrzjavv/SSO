package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// TokenServiceImpl handles JWT token generation and validation
// It creates access tokens (short-lived) and refresh tokens (long-lived)
type TokenServiceImpl struct {
	jwtService ports.JWTService   // JWT signing/verification service
	clock      ports.ClockService // Time service (for expiration)
	issuer     string             // Who issued the token
	audience   string             // Who the token is for
}

// NewTokenService creates a new token service
func NewTokenService(
	jwtService ports.JWTService,
	clock ports.ClockService,
	issuer, audience string,
) ports.TokenService {
	return &TokenServiceImpl{
		jwtService: jwtService,
		clock:      clock,
		issuer:     issuer,
		audience:   audience,
	}
}

// GenerateAccessToken creates a short-lived access token (expires in 15 minutes)
// Access tokens are used to authenticate API requests
func (s *TokenServiceImpl) GenerateAccessToken(ctx context.Context, user *ports.UserClaims) (string, error) {
	now := s.clock.Now()
	expiresAt := now.Add(15 * time.Minute)

	claims := &ports.TokenClaims{
		UserClaims: *user,
		Issuer:     s.issuer,
		Audience:   s.audience,
		IssuedAt:   now,
		ExpiresAt:  expiresAt,
	}

	token, err := s.jwtService.Sign(claims)
	if err != nil {
		return "", domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to sign access token", err)
	}

	return token, nil
}

// GenerateRefreshToken creates a long-lived refresh token (expires in 7 days)
// Refresh tokens are used to get new access tokens without re-login
func (s *TokenServiceImpl) GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	now := s.clock.Now()
	expiresAt := now.Add(7 * 24 * time.Hour) // 7 days

	// Refresh tokens only need minimal user info
	claims := &ports.TokenClaims{
		UserClaims: ports.UserClaims{
			ID:       userID,
			IsActive: true,
		},
		Issuer:    s.issuer,
		Audience:  s.audience,
		IssuedAt:  now,
		ExpiresAt: expiresAt,
	}

	token, err := s.jwtService.Sign(claims)
	if err != nil {
		return "", domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to sign refresh token", err)
	}

	return token, nil
}

// ValidateAccessToken verifies an access token and extracts its claims
// Returns error if token is invalid or expired
func (s *TokenServiceImpl) ValidateAccessToken(ctx context.Context, token string) (*ports.TokenClaims, error) {
	claims, err := s.jwtService.Verify(token)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeUnauthorized, "Invalid access token", err)
	}

	// Check expiration
	now := s.clock.Now()
	if now.After(claims.ExpiresAt) {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Access token expired")
	}

	return claims, nil
}

// ValidateRefreshToken verifies a refresh token and extracts its claims
// Returns error if token is invalid or expired
func (s *TokenServiceImpl) ValidateRefreshToken(ctx context.Context, token string) (*ports.TokenClaims, error) {
	claims, err := s.jwtService.Verify(token)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeUnauthorized, "Invalid refresh token", err)
	}

	// Check expiration
	now := s.clock.Now()
	if now.After(claims.ExpiresAt) {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Refresh token expired")
	}

	return claims, nil
}
