package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// TokenServiceImpl implements TokenService
type TokenServiceImpl struct {
	jwtService ports.JWTService
	clock      ports.ClockService
	issuer     string
	audience   string
}

// NewTokenService creates a new token service implementation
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

// GenerateAccessToken generates an access token (15 minutes)
func (s *TokenServiceImpl) GenerateAccessToken(ctx context.Context, userID uuid.UUID, isActive bool) (string, error) {
	now := s.clock.Now()
	expiresAt := now.Add(15 * time.Minute)

	claims := &ports.TokenClaims{
		Subject:   userID.String(),
		IsActive:  isActive,
		Issuer:    s.issuer,
		Audience:  s.audience,
		IssuedAt:  now,
		ExpiresAt: expiresAt,
	}

	token, err := s.jwtService.Sign(claims)
	if err != nil {
		return "", domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to sign access token", err)
	}

	return token, nil
}

// GenerateRefreshToken generates a refresh token
func (s *TokenServiceImpl) GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	now := s.clock.Now()
	expiresAt := now.Add(7 * 24 * time.Hour) // 7 days

	claims := &ports.TokenClaims{
		Subject:   userID.String(),
		IsActive:  true,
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

// ValidateAccessToken validates an access token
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

// ValidateRefreshToken validates a refresh token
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

