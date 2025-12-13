package sqlserver

import (
	"database/sql"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/domain/repository"
)

// UserRepository implements repository.UserRepository for SQL Server
type UserRepository struct {
	db Connection
}

// NewUserRepository creates a new user repository
func NewUserRepository(db Connection) repository.UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *entity.User) error {
	query := `
		INSERT INTO users (id, email, password_hash, is_active, last_login_at, created_at, updated_at)
		VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7)
	`

	_, err := r.db.GetDB().Exec(query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.IsActive,
		toNullTime(user.LastLoginAt),
		user.CreatedAt,
		user.UpdatedAt,
	)
	return err
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(id uuid.UUID) (*entity.User, error) {
	query := `
		SELECT CAST(id AS VARCHAR(36)), email, password_hash, is_active, last_login_at, created_at, updated_at
		FROM users
		WHERE id = CAST(@p1 AS UNIQUEIDENTIFIER)
	`

	user := &entity.User{}
	var lastLoginAt sql.NullTime
	var userIDStr string

	err := r.db.GetDB().QueryRow(query, id.String()).Scan(
		&userIDStr,
		&user.Email,
		&user.PasswordHash,
		&user.IsActive,
		&lastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	// Parse UUID from string to ensure correct format
	user.ID, err = uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(email string) (*entity.User, error) {
	query := `
		SELECT CAST(id AS VARCHAR(36)), email, password_hash, is_active, last_login_at, created_at, updated_at
		FROM users
		WHERE email = @p1
	`

	user := &entity.User{}
	var lastLoginAt sql.NullTime
	var userIDStr string

	err := r.db.GetDB().QueryRow(query, email).Scan(
		&userIDStr,
		&user.Email,
		&user.PasswordHash,
		&user.IsActive,
		&lastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	// Parse UUID from string to ensure correct format
	user.ID, err = uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// Update updates a user
func (r *UserRepository) Update(user *entity.User) error {
	query := `
		UPDATE users
		SET email = @p1, password_hash = @p2, is_active = @p3, last_login_at = @p4, updated_at = @p5
		WHERE id = @p6
	`

	_, err := r.db.GetDB().Exec(query,
		user.Email,
		user.PasswordHash,
		user.IsActive,
		toNullTime(user.LastLoginAt),
		user.UpdatedAt,
		user.ID,
	)
	return err
}

// Delete deletes a user
func (r *UserRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = @p1`
	_, err := r.db.GetDB().Exec(query, id)
	return err
}

// Exists checks if a user exists by ID
func (r *UserRepository) Exists(id uuid.UUID) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE id = @p1`
	var count int
	err := r.db.GetDB().QueryRow(query, id).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE email = @p1`
	var count int
	err := r.db.GetDB().QueryRow(query, email).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
