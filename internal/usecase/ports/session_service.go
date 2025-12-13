package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// SessionService defines session service operations
type SessionService interface {
	CreateSession(ctx context.Context, userID uuid.UUID, refreshToken string, expiresAt time.Time, ipAddress, userAgent string) (uuid.UUID, error)
	GetSessionByRefreshToken(ctx context.Context, refreshTokenHash string) (*SessionInfo, error)
	RevokeSession(ctx context.Context, sessionID uuid.UUID) error
	RevokeUserSessions(ctx context.Context, userID uuid.UUID) error
	IsSessionValid(ctx context.Context, sessionID uuid.UUID) (bool, error)
}

// SessionInfo represents session information
type SessionInfo struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
	RevokedAt *time.Time
}
