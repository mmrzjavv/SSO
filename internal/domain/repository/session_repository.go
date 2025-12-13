package repository

import (
	"github.com/google/uuid"

	"sso/internal/domain/entity"
)

// SessionRepository defines session repository operations
type SessionRepository interface {
	Create(session *entity.Session) error
	GetByID(id uuid.UUID) (*entity.Session, error)
	GetByUserID(userID uuid.UUID) ([]*entity.Session, error)
	GetByRefreshTokenHash(refreshTokenHash string) (*entity.Session, error)
	Update(session *entity.Session) error
	Delete(id uuid.UUID) error
	RevokeByID(id uuid.UUID) error
	RevokeByUserID(userID uuid.UUID) error
	DeleteExpired() error
}
