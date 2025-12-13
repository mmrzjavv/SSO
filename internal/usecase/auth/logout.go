package auth

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/usecase/ports"
)

// LogoutUseCase handles user logout
type LogoutUseCase struct {
	authService   ports.AuthService
	auditService  ports.AuditService
}

// NewLogoutUseCase creates a new logout use case
func NewLogoutUseCase(
	authService ports.AuthService,
	auditService ports.AuditService,
) *LogoutUseCase {
	return &LogoutUseCase{
		authService:  authService,
		auditService: auditService,
	}
}

// Execute executes the logout use case
func (uc *LogoutUseCase) Execute(ctx context.Context, userIDStr, refreshToken, ipAddress, userAgent string) error {
	// Parse user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return err
	}
	
	// Call auth service
	err = uc.authService.Logout(ctx, userIDStr, refreshToken)
	
	// Audit log
	_ = uc.auditService.LogLogout(ctx, userID, ipAddress, userAgent)
	
	return err
}

