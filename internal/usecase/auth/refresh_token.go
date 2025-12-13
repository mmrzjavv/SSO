package auth

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/delivery/http/dto"
	"sso/internal/usecase/ports"
)

// RefreshTokenUseCase handles token refresh
type RefreshTokenUseCase struct {
	authService   ports.AuthService
	auditService  ports.AuditService
}

// NewRefreshTokenUseCase creates a new refresh token use case
func NewRefreshTokenUseCase(
	authService ports.AuthService,
	auditService ports.AuditService,
) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		authService:  authService,
		auditService: auditService,
	}
}

// Execute executes the refresh token use case
func (uc *RefreshTokenUseCase) Execute(ctx context.Context, req dto.RefreshTokenRequest, ipAddress, userAgent string) (*dto.AuthResponse, error) {
	// Call auth service
	resp, err := uc.authService.RefreshToken(ctx, req)
	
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
	_ = uc.auditService.LogTokenRefresh(ctx, userID, err == nil, ipAddress, userAgent, errorMsg)
	
	if err != nil {
		return nil, err
	}
	
	return resp, nil
}

