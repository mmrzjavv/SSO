package auth

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/usecase/ports"
)

// LoginUseCase handles user login
type LoginUseCase struct {
	authService   ports.AuthService
	auditService  ports.AuditService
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
	// Call auth service
	resp, err := uc.authService.Login(ctx, req)
	
	// Extract user ID for audit (if available)
	var userID uuid.UUID
	if resp != nil && resp.UserID != "" {
		if parsedID, parseErr := uuid.Parse(resp.UserID); parseErr == nil {
			userID = parsedID
		}
	}
	
	// Audit log
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	_ = uc.auditService.LogLogin(ctx, userID, err == nil, ipAddress, userAgent, errorMsg)
	
	if err != nil {
		return nil, err
	}
	
	return resp, nil
}

