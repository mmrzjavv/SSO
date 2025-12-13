package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/domain/repository"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// SessionServiceImpl implements SessionService
type SessionServiceImpl struct {
	sessionRepo repository.SessionRepository
	tokenHasher ports.TokenHasher
}

// NewSessionService creates a new session service implementation
func NewSessionService(
	sessionRepo repository.SessionRepository,
	tokenHasher ports.TokenHasher,
) ports.SessionService {
	return &SessionServiceImpl{
		sessionRepo: sessionRepo,
		tokenHasher: tokenHasher,
	}
}

// CreateSession creates a new session
func (s *SessionServiceImpl) CreateSession(ctx context.Context, userID uuid.UUID, refreshToken string, expiresAt time.Time, ipAddress, userAgent string) (uuid.UUID, error) {
	// Hash the refresh token before storing (deterministic hash for lookup)
	refreshTokenHash := s.tokenHasher.Hash(refreshToken)

	// Create session entity
	sessionID := uuid.New()
	session := &entity.Session{
		BaseEntity: entity.BaseEntity{
			ID:        sessionID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		UserID:          userID,
		RefreshTokenHash: refreshTokenHash,
		ExpiresAt:       expiresAt,
		IPAddress:       ipAddress,
		UserAgent:       userAgent,
	}

	err := s.sessionRepo.Create(session)
	if err != nil {
		return uuid.Nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to create session", err)
	}

	return sessionID, nil
}

// GetSessionByRefreshToken retrieves a session by refresh token hash
func (s *SessionServiceImpl) GetSessionByRefreshToken(ctx context.Context, refreshToken string) (*ports.SessionInfo, error) {
	// Hash the refresh token to look it up (deterministic hash)
	refreshTokenHash := s.tokenHasher.Hash(refreshToken)

	session, err := s.sessionRepo.GetByRefreshTokenHash(refreshTokenHash)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "Session not found", err)
	}

	return &ports.SessionInfo{
		ID:        session.ID,
		UserID:    session.UserID,
		ExpiresAt: session.ExpiresAt,
		RevokedAt: session.RevokedAt,
	}, nil
}

// RevokeSession revokes a session
func (s *SessionServiceImpl) RevokeSession(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionRepo.RevokeByID(sessionID)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to revoke session", err)
	}
	return nil
}

// RevokeUserSessions revokes all sessions for a user
func (s *SessionServiceImpl) RevokeUserSessions(ctx context.Context, userID uuid.UUID) error {
	err := s.sessionRepo.RevokeByUserID(userID)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to revoke user sessions", err)
	}
	return nil
}

// IsSessionValid checks if a session is valid
func (s *SessionServiceImpl) IsSessionValid(ctx context.Context, sessionID uuid.UUID) (bool, error) {
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return false, nil
	}

	now := time.Now()
	if session.IsExpired(now) || session.IsRevoked() {
		return false, nil
	}

	return true, nil
}

