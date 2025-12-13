package security

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// TokenService handles token generation and validation
type TokenService interface {
	GenerateAccessToken(ctx context.Context, userID uuid.UUID, claims map[string]interface{}) (string, error)
	GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error)
	ValidateToken(ctx context.Context, token string) (*TokenClaims, error)
	RefreshToken(ctx context.Context, refreshToken string) (string, string, error)
	RevokeToken(ctx context.Context, token string) error
}

// TokenClaims represents JWT token claims
type TokenClaims struct {
	UserID    uuid.UUID
	Email     string
	Roles     []string
	ExpiresAt time.Time
	IssuedAt  time.Time
	Claims    map[string]interface{}
}

// PasswordHasher handles password hashing and verification
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hashedPassword, password string) bool
}

// EncryptionService handles data encryption/decryption
type EncryptionService interface {
	Encrypt(data []byte) ([]byte, error)
	Decrypt(encryptedData []byte) ([]byte, error)
}

// AuthorizationService handles authorization checks
type AuthorizationService interface {
	HasPermission(ctx context.Context, userID uuid.UUID, resource string, action string) (bool, error)
	HasRole(ctx context.Context, userID uuid.UUID, role string) (bool, error)
	GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, error)
	GetUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error)
}

