package entity

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user entity in the domain
type User struct {
	BaseEntity
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"` // Never expose password hash
	IsActive     bool       `json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

// NewUser creates a new user entity
func NewUser(id uuid.UUID, email, passwordHash string) *User {
	now := time.Now()
	return &User{
		BaseEntity: BaseEntity{
			ID:        id,
			CreatedAt: now,
			UpdatedAt: now,
		},
		Email:        email,
		PasswordHash: passwordHash,
		IsActive:     true,
	}
}

// UpdateLastLogin updates the last login timestamp
func (u *User) UpdateLastLogin(t time.Time) {
	u.LastLoginAt = &t
	u.UpdatedAt = t
}

// Activate activates the user
func (u *User) Activate() {
	u.IsActive = true
	u.UpdatedAt = time.Now()
}

// Deactivate deactivates the user
func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = time.Now()
}
