package ports

import (
	"context"

	"github.com/google/uuid"
)

// AuditService defines audit service operations
type AuditService interface {
	LogLogin(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent string, errorMsg string) error
	LogLogout(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error
	LogTokenRefresh(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent string, errorMsg string) error
	LogPasswordChange(ctx context.Context, userID uuid.UUID, success bool, ipAddress, userAgent string, errorMsg string) error
}
