package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// TokenService defines token service operations
type TokenService interface {
	GenerateAccessToken(ctx context.Context, user *UserClaims) (string, error)
	GenerateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error)
	ValidateAccessToken(ctx context.Context, token string) (*TokenClaims, error)
	ValidateRefreshToken(ctx context.Context, token string) (*TokenClaims, error)
}

// UserClaims contains all user data to be included in JWT token (excluding created_at, updated_at, password_hash)
type UserClaims struct {
	ID                   uuid.UUID  `json:"id"`
	BirthDate            time.Time  `json:"birth_date"`
	MobileNumber         string     `json:"mobile_number"`
	NationalIdentityCode string     `json:"national_identity_code"`
	FirstName            *string    `json:"first_name,omitempty"`
	LastName             *string    `json:"last_name,omitempty"`
	FatherName           *string    `json:"father_name,omitempty"`
	Gender               *string    `json:"gender,omitempty"`
	DeathStatus          *string    `json:"death_status,omitempty"`
	IDSerie              *string    `json:"id_serie,omitempty"`
	IDSerial             *string    `json:"id_serial,omitempty"`
	CertificateNumber    *string    `json:"certificate_number,omitempty"`
	Email                *string    `json:"email,omitempty"`
	PhoneNumberConfirmed bool       `json:"phone_number_confirmed"`
	IsActive             bool       `json:"is_active"`
	LastLoginAt          *time.Time `json:"last_login_at,omitempty"`
	ShahkarVerification  bool       `json:"shahkar_verification"`
	NIDVerification      bool       `json:"nid_verification"`
}

// TokenClaims represents JWT token claims
type TokenClaims struct {
	UserClaims                          // All user data
	Issuer               string    `json:"iss"`
	Audience             string    `json:"aud"`
	IssuedAt             time.Time `json:"iat"`
	ExpiresAt            time.Time `json:"exp"`
}
