package entity

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user entity in the domain
type User struct {
	BaseEntity
	// Required fields
	BirthDate      time.Time  `json:"birth_date"`       // Required datetime
	MobileNumber   string     `json:"mobile_number"`    // Required
	NationalIDCode string     `json:"national_identity_code"` // Required
	PasswordHash   string     `json:"-"`                // Never expose password hash, can be null
	
	// Optional personal info
	FirstName   *string `json:"first_name,omitempty"`
	LastName    *string `json:"last_name,omitempty"`
	FatherName  *string `json:"father_name,omitempty"`
	Gender      *string `json:"gender,omitempty"`
	DeathStatus *string `json:"death_status,omitempty"`
	
	// Optional ID fields
	IDSerie          *string `json:"id_serie,omitempty"`
	IDSerial         *string `json:"id_serial,omitempty"`
	CertificateNumber *string `json:"certificate_number,omitempty"`
	
	// Optional contact
	Email *string `json:"email,omitempty"`
	
	// Status fields
	PhoneNumberConfirmed bool       `json:"phone_number_confirmed"`
	IsActive             bool       `json:"is_active"`
	LastLoginAt          *time.Time `json:"last_login_at,omitempty"`
	
	// Verification fields
	ShahkarVerification bool `json:"shahkar_verification"`
	NIDVerification     bool `json:"nid_verification"`
}

// NewUser creates a new user entity
func NewUser(id uuid.UUID, birthDate time.Time, mobileNumber, nationalIDCode, passwordHash string) *User {
	now := time.Now()
	return &User{
		BaseEntity: BaseEntity{
			ID:        id,
			CreatedAt: now,
			UpdatedAt: now,
		},
		BirthDate:           birthDate,
		MobileNumber:        mobileNumber,
		NationalIDCode:      nationalIDCode,
		PasswordHash:        passwordHash,
		PhoneNumberConfirmed: false,
		IsActive:            true,
		ShahkarVerification: false,
		NIDVerification:     false,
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

// ConfirmPhoneNumber confirms the phone number
func (u *User) ConfirmPhoneNumber() {
	u.PhoneNumberConfirmed = true
	u.UpdatedAt = time.Now()
}

// VerifyShahkar marks shahkar verification as complete
func (u *User) VerifyShahkar() {
	u.ShahkarVerification = true
	u.UpdatedAt = time.Now()
}

// VerifyNID marks NID verification as complete
func (u *User) VerifyNID() {
	u.NIDVerification = true
	u.UpdatedAt = time.Now()
}
