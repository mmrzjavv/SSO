package sqlserver

import (
	"database/sql"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/domain/repository"
)

// SessionRepository implements repository.SessionRepository for SQL Server
type SessionRepository struct {
	db Connection
}

// NewSessionRepository creates a new session repository
func NewSessionRepository(db Connection) repository.SessionRepository {
	return &SessionRepository{db: db}
}

// Create creates a new session
func (r *SessionRepository) Create(session *entity.Session) error {
	query := `
		INSERT INTO sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at)
		VALUES (CAST(@p1 AS UNIQUEIDENTIFIER), CAST(@p2 AS UNIQUEIDENTIFIER), @p3, @p4, @p5, @p6, @p7, @p8, @p9)
	`

	_, err := r.db.GetDB().Exec(query,
		session.ID.String(),
		session.UserID.String(), // UserID is now read as string from database, so format is correct
		session.RefreshTokenHash,
		session.ExpiresAt,
		toNullTime(session.RevokedAt),
		toNullString(session.IPAddress),
		toNullString(session.UserAgent),
		session.CreatedAt,
		session.UpdatedAt,
	)
	return err
}

// GetByID retrieves a session by ID
func (r *SessionRepository) GetByID(id uuid.UUID) (*entity.Session, error) {
	query := `
		SELECT CAST(id AS VARCHAR(36)), CAST(user_id AS VARCHAR(36)), refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at
		FROM sessions
		WHERE id = CAST(@p1 AS UNIQUEIDENTIFIER)
	`

	session := &entity.Session{}
	var revokedAt sql.NullTime
	var ipAddress, userAgent sql.NullString
	var sessionIDStr, userIDStr string

	err := r.db.GetDB().QueryRow(query, id.String()).Scan(
		&sessionIDStr,
		&userIDStr,
		&session.RefreshTokenHash,
		&session.ExpiresAt,
		&revokedAt,
		&ipAddress,
		&userAgent,
		&session.CreatedAt,
		&session.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	// Parse UUIDs from string
	session.ID, err = uuid.Parse(sessionIDStr)
	if err != nil {
		return nil, err
	}
	session.UserID, err = uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	if revokedAt.Valid {
		session.RevokedAt = &revokedAt.Time
	}
	if ipAddress.Valid {
		session.IPAddress = ipAddress.String
	}
	if userAgent.Valid {
		session.UserAgent = userAgent.String
	}

	return session, nil
}

// GetByUserID retrieves all sessions for a user
func (r *SessionRepository) GetByUserID(userID uuid.UUID) ([]*entity.Session, error) {
	query := `
		SELECT CAST(id AS VARCHAR(36)), CAST(user_id AS VARCHAR(36)), refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at
		FROM sessions
		WHERE user_id = CAST(@p1 AS UNIQUEIDENTIFIER)
		ORDER BY created_at DESC
	`

	rows, err := r.db.GetDB().Query(query, userID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*entity.Session
	for rows.Next() {
		session := &entity.Session{}
		var revokedAt sql.NullTime
		var ipAddress, userAgent sql.NullString
		var sessionIDStr, userIDStr string

		err := rows.Scan(
			&sessionIDStr,
			&userIDStr,
			&session.RefreshTokenHash,
			&session.ExpiresAt,
			&revokedAt,
			&ipAddress,
			&userAgent,
			&session.CreatedAt,
			&session.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Parse UUIDs from string
		session.ID, err = uuid.Parse(sessionIDStr)
		if err != nil {
			return nil, err
		}
		session.UserID, err = uuid.Parse(userIDStr)
		if err != nil {
			return nil, err
		}

		if revokedAt.Valid {
			session.RevokedAt = &revokedAt.Time
		}
		if ipAddress.Valid {
			session.IPAddress = ipAddress.String
		}
		if userAgent.Valid {
			session.UserAgent = userAgent.String
		}

		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

// GetByRefreshTokenHash retrieves a session by refresh token hash
func (r *SessionRepository) GetByRefreshTokenHash(refreshTokenHash string) (*entity.Session, error) {
	query := `
		SELECT CAST(id AS VARCHAR(36)), CAST(user_id AS VARCHAR(36)), refresh_token_hash, expires_at, revoked_at, ip_address, user_agent, created_at, updated_at
		FROM sessions
		WHERE refresh_token_hash = @p1
	`

	session := &entity.Session{}
	var revokedAt sql.NullTime
	var ipAddress, userAgent sql.NullString
	var sessionIDStr, userIDStr string

	err := r.db.GetDB().QueryRow(query, refreshTokenHash).Scan(
		&sessionIDStr,
		&userIDStr,
		&session.RefreshTokenHash,
		&session.ExpiresAt,
		&revokedAt,
		&ipAddress,
		&userAgent,
		&session.CreatedAt,
		&session.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	// Parse UUIDs from string
	session.ID, err = uuid.Parse(sessionIDStr)
	if err != nil {
		return nil, err
	}
	session.UserID, err = uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	if revokedAt.Valid {
		session.RevokedAt = &revokedAt.Time
	}
	if ipAddress.Valid {
		session.IPAddress = ipAddress.String
	}
	if userAgent.Valid {
		session.UserAgent = userAgent.String
	}

	return session, nil
}

// Update updates a session
func (r *SessionRepository) Update(session *entity.Session) error {
	query := `
		UPDATE sessions
		SET user_id = @p1, refresh_token_hash = @p2, expires_at = @p3, revoked_at = @p4, 
		    ip_address = @p5, user_agent = @p6, updated_at = @p7
		WHERE id = @p8
	`

	_, err := r.db.GetDB().Exec(query,
		session.UserID,
		session.RefreshTokenHash,
		session.ExpiresAt,
		toNullTime(session.RevokedAt),
		toNullString(session.IPAddress),
		toNullString(session.UserAgent),
		session.UpdatedAt,
		session.ID,
	)
	return err
}

// Delete deletes a session
func (r *SessionRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM sessions WHERE id = @p1`
	_, err := r.db.GetDB().Exec(query, id)
	return err
}

// RevokeByID revokes a session by ID
func (r *SessionRepository) RevokeByID(id uuid.UUID) error {
	query := `
		UPDATE sessions
		SET revoked_at = GETUTCDATE(), updated_at = GETUTCDATE()
		WHERE id = @p1
	`
	_, err := r.db.GetDB().Exec(query, id)
	return err
}

// RevokeByUserID revokes all sessions for a user
func (r *SessionRepository) RevokeByUserID(userID uuid.UUID) error {
	query := `
		UPDATE sessions
		SET revoked_at = GETUTCDATE(), updated_at = GETUTCDATE()
		WHERE user_id = @p1 AND revoked_at IS NULL
	`
	_, err := r.db.GetDB().Exec(query, userID)
	return err
}

// DeleteExpired deletes expired sessions
func (r *SessionRepository) DeleteExpired() error {
	query := `DELETE FROM sessions WHERE expires_at < GETUTCDATE()`
	_, err := r.db.GetDB().Exec(query)
	return err
}
