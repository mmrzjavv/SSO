package auth

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/usecase/ports"
)

// LoginUseCase handles user login process
type LoginUseCase struct {
	authService  ports.AuthService
	auditService ports.AuditService
}

// NewLoginUseCase creates a new login use case
func NewLoginUseCase(
	authService ports.AuthService,
	auditService ports.AuditService,
) *LoginUseCase {
	return &LoginUseCase{
		authService:  authService,
		auditService: auditService,
	}
}

// Execute executes the login use case
func (uc *LoginUseCase) Execute(ctx context.Context, req dto.LoginRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	resp, err := uc.authService.Login(ctx, req)

	// Determine success status
	success := err == nil
	
	// Extract user ID for audit logging
	// If login was successful, userID should be in response
	// If login failed, userID will be uuid.Nil
	var userID uuid.UUID
	if success && resp != nil {
		// Login was successful, extract userID from response
		userID = uc.extractUserID(resp)
	} else {
		// Login failed, userID will be uuid.Nil
		userID = uuid.Nil
	}
	
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	
	// Always log audit event, even if login failed
	// Don't fail the request if audit logging fails, but ensure it's called
	_ = uc.auditService.LogLogin(ctx, userID, success, ipAddress, userAgent, errorMsg)

	if err != nil {
		return nil, err
	}

	return resp, nil
}

// extractUserID extracts user ID from response
func (uc *LoginUseCase) extractUserID(resp *dto.AuthResponse) uuid.UUID {
	if resp == nil || resp.UserID == "" {
		return uuid.Nil
	}

	userID, err := uuid.Parse(resp.UserID)
	if err != nil {
		return uuid.Nil
	}

	return userID
}
