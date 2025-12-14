package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// AuthServiceImpl handles all authentication operations
// This service coordinates user authentication, token generation, and session management
type AuthServiceImpl struct {
	userService    ports.UserService
	tokenService   ports.TokenService
	sessionService ports.SessionService
	auditService   ports.AuditService
	clock          ports.ClockService
}

// NewAuthService creates a new authentication service
func NewAuthService(
	userService ports.UserService,
	tokenService ports.TokenService,
	sessionService ports.SessionService,
	auditService ports.AuditService,
	clock ports.ClockService,
) ports.AuthService {
	return &AuthServiceImpl{
		userService:    userService,
		tokenService:   tokenService,
		sessionService: sessionService,
		auditService:   auditService,
		clock:          clock,
	}
}

// Login authenticates a user and returns access/refresh tokens
// Steps:
// 1. Find user by email
// 2. Check if user is active
// 3. Verify password
// 4. Generate access token (15 min) and refresh token (7 days)
// 5. Create session in database
// 6. Log audit event
func (s *AuthServiceImpl) Login(ctx context.Context, req dto.LoginRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Step 1: Find user by email
	user, err := s.userService.GetByEmail(ctx, req.Email)
	if err != nil {
		// Security: Don't reveal if user exists - always return generic error
		s.auditService.LogLogin(ctx, uuid.Nil, false, ipAddress, userAgent, "User not found")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Step 2: Check if user account is active
	if !user.IsActive {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "User account is inactive")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Step 3: Verify password
	valid, err := s.userService.VerifyPassword(ctx, user, req.Password)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Password verification failed")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to verify password", err)
	}
	if !valid {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Invalid password")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid credentials")
	}

	// Step 4: Generate tokens
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, user.ID, user.IsActive)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to generate access token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate access token", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to generate refresh token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate refresh token", err)
	}

	// Step 5: Create session (refresh token expires in 7 days)
	now := s.clock.Now()
	expiresAt := now.Add(7 * 24 * time.Hour)
	_, err = s.sessionService.CreateSession(ctx, user.ID, refreshToken, expiresAt, ipAddress, userAgent)
	if err != nil {
		s.auditService.LogLogin(ctx, user.ID, false, ipAddress, userAgent, "Failed to create session")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Step 6: Log successful login
	s.auditService.LogLogin(ctx, user.ID, true, ipAddress, userAgent, "")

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

// RefreshToken generates new access and refresh tokens using a valid refresh token
// Steps:
// 1. Validate the refresh token
// 2. Check if session exists and is valid
// 3. Verify user is still active
// 4. Generate new tokens
// 5. Revoke old session and create new one
// 6. Log audit event
func (s *AuthServiceImpl) RefreshToken(ctx context.Context, req dto.RefreshTokenRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Step 1: Validate refresh token
	claims, err := s.tokenService.ValidateRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, uuid.Nil, false, ipAddress, userAgent, "Invalid refresh token")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Invalid refresh token")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, uuid.Nil, false, ipAddress, userAgent, "Invalid user ID in token")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID in token")
	}

	// Step 2: Verify session exists and is valid
	sessionInfo, err := s.sessionService.GetSessionByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Session not found")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session not found or invalid")
	}

	// Check if session is expired or revoked
	now := s.clock.Now()
	if now.After(sessionInfo.ExpiresAt) {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Session expired")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session expired")
	}
	if sessionInfo.RevokedAt != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Session revoked")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeUnauthorized, "Session revoked")
	}

	// Step 3: Get user and verify they're still active
	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "User not found")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeNotFound, "User not found")
	}

	if !user.IsActive {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "User account is inactive")
		return nil, domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "User account is inactive")
	}

	// Step 4: Generate new tokens
	accessToken, err := s.tokenService.GenerateAccessToken(ctx, user.ID, user.IsActive)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Failed to generate access token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate access token", err)
	}

	refreshToken, err := s.tokenService.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Failed to generate refresh token")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to generate refresh token", err)
	}

	// Step 5: Revoke old session and create new one
	_ = s.sessionService.RevokeSession(ctx, sessionInfo.ID)
	expiresAt := now.Add(7 * 24 * time.Hour)
	_, err = s.sessionService.CreateSession(ctx, user.ID, refreshToken, expiresAt, ipAddress, userAgent)
	if err != nil {
		s.auditService.LogTokenRefresh(ctx, userID, false, ipAddress, userAgent, "Failed to create session")
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	// Step 6: Log successful refresh
	s.auditService.LogTokenRefresh(ctx, userID, true, ipAddress, userAgent, "")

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

// Logout revokes a user's session
// Steps:
// 1. Parse user ID
// 2. Find session by refresh token
// 3. Verify session belongs to user
// 4. Revoke session
// 5. Log audit event
func (s *AuthServiceImpl) Logout(ctx context.Context, userIDStr, refreshToken, ipAddress, userAgent string) error {
	// Step 1: Parse user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		s.auditService.LogLogout(ctx, uuid.Nil, ipAddress, userAgent)
		return domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, "Invalid user ID")
	}

	// Step 2: Get session by refresh token
	sessionInfo, err := s.sessionService.GetSessionByRefreshToken(ctx, refreshToken)
	if err != nil {
		// Session not found, but we'll still return success for idempotency
		// This means logout is idempotent - calling it multiple times is safe
		s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
		return nil
	}

	// Step 3: Verify session belongs to user
	if sessionInfo.UserID != userID {
		s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
		return domainerrors.NewDomainError(domainerrors.ErrCodeForbidden, "Session does not belong to user")
	}

	// Step 4: Revoke session
	err = s.sessionService.RevokeSession(ctx, sessionInfo.ID)
	if err != nil {
		s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
		return err
	}

	// Step 5: Log successful logout
	s.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
	return nil
}
