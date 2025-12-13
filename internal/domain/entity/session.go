package entity

import (
	"time"

	"github.com/google/uuid"
)

// Session represents a user session entity
type Session struct {
	BaseEntity
	UserID         uuid.UUID `json:"user_id"`
	RefreshTokenHash string   `json:"-"` // Never expose refresh token hash
	ExpiresAt      time.Time `json:"expires_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	IPAddress      string    `json:"ip_address,omitempty"`
	UserAgent      string    `json:"user_agent,omitempty"`
}

// NewSession creates a new session entity
func NewSession(id, userID uuid.UUID, refreshTokenHash string, expiresAt time.Time) *Session {
	now := time.Now()
	return &Session{
		BaseEntity: BaseEntity{
			ID:        id,
			CreatedAt: now,
			UpdatedAt: now,
		},
		UserID:          userID,
		RefreshTokenHash: refreshTokenHash,
		ExpiresAt:       expiresAt,
	}
}

// IsExpired checks if the session is expired
func (s *Session) IsExpired(now time.Time) bool {
	return now.After(s.ExpiresAt)
}

// IsRevoked checks if the session is revoked
func (s *Session) IsRevoked() bool {
	return s.RevokedAt != nil
}

// Revoke revokes the session
func (s *Session) Revoke(now time.Time) {
	s.RevokedAt = &now
	s.UpdatedAt = now
}
