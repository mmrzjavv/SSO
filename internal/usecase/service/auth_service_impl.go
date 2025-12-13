package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// AuthServiceImpl implements AuthService
type AuthServiceImpl struct {
	userService    ports.UserService
	tokenService   ports.TokenService
	sessionService ports.SessionService
	clock          ports.ClockService
}

// NewAuthService creates a new auth service implementation
func NewAuthService(
	userService ports.UserService,
	tokenService ports.TokenService,
	sessionService ports.SessionService,
	clock ports.ClockService,
) ports.AuthService {
	return &AuthServiceImpl{
		userService:    userService,
		tokenService:   tokenService,
		sessionService: sessionService,
		clock:          clock,
	}
}

// Login handles user login
func (s *AuthServiceImpl) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	// Get user by email
	user, err := s.userService.GetByEmail(ctx, req.Email)
	if err != nil {
		// Security: Don't reveal if user exists or not - return generic invalid credentials
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Verify password
	valid, err := s.userService.VerifyPassword(ctx, user, req.Password)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to verify password", err)
	}
	if !valid {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Generate tokens
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, user.ID, user.IsActive)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate access token", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate refresh token", err)
	}

	// Create session (refresh token expires in 7 days)
	now := s.clock.Now()
	expiresAt := now.Add(7 * 24 * time.Hour)
	_, err = s.sessionService.CreateSession(ctx, user.ID, refreshToken, expiresAt, "", "")
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Access token expires in 15 minutes
	accessTokenExpiresAt := now.Add(15 * time.Minute)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes in seconds
		UserID:       user.ID.String(),
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

// RefreshToken handles token refresh
func (s *AuthServiceImpl) RefreshToken(ctx context.Context, req dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	// Validate refresh token
	claims, err := s.tokenService.ValidateRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid refresh token")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID in token")
	}

	// Get user
	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Verify session exists and is valid
	// Hash the refresh token to check session
	// Note: In real implementation, we'd hash the token here
	// For now, we'll check via session service
	sessionInfo, err := s.sessionService.GetSessionByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session not found or invalid")
	}

	// Check if session is expired or revoked
	now := s.clock.Now()
	if now.After(sessionInfo.ExpiresAt) {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session expired")
	}
	if sessionInfo.RevokedAt != nil {
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session revoked")
	}

	// Generate new tokens
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, user.ID, user.IsActive)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate access token", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate refresh token", err)
	}

	// Revoke old session and create new one
	_ = s.sessionService.RevokeSession(ctx, sessionInfo.ID)
	expiresAt := now.Add(7 * 24 * time.Hour)
	_, err = s.sessionService.CreateSession(ctx, user.ID, refreshToken, expiresAt, "", "")
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Access token expires in 15 minutes
	accessTokenExpiresAt := now.Add(15 * time.Minute)

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes in seconds
		UserID:       user.ID.String(),
		Email:        user.Email,
		IsActive:     user.IsActive,
		ExpiresAt:    accessTokenExpiresAt,
	}, nil
}

// Logout handles user logout
func (s *AuthServiceImpl) Logout(ctx context.Context, userIDStr, refreshToken string) error {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID")
	}

	// Get session by refresh token
	sessionInfo, err := s.sessionService.GetSessionByRefreshToken(ctx, refreshToken)
	if err != nil {
		// Session not found, but we'll still return success for idempotency
		return nil
	}

	// Verify session belongs to user
	if sessionInfo.UserID != userID {
		return domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "Session does not belong to user")
	}

	// Revoke session
	return s.sessionService.RevokeSession(ctx, sessionInfo.ID)
}
