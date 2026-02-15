package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	domainerrors "sso/internal/shared/errors"

	"sso/internal/domain"
	"sso/internal/domain/entity"
)

// normalizeMobileNumber converts Iranian mobile numbers to canonical format (09xxxxxxxxx).
// Handles: 09123456789, 9123456789, +989123456789, 00989123456789, 0912 345 6789
func normalizeMobileNumber(s string) string {
	// Extract digits only
	var digits strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	s = digits.String()
	// Remove Iran country code prefix (98) if present
	if len(s) == 12 && strings.HasPrefix(s, "98") {
		s = s[2:]
	}
	// Remove leading 0 if present (0912... -> 912...)
	if len(s) == 11 && s[0] == '0' {
		s = s[1:]
	}
	// Canonical form: 09xxxxxxxxx (11 digits)
	if len(s) == 10 && s[0] == '9' {
		return "0" + s
	}
	return s
}

// runAsync executes a function in the background (Goroutine).
// It acts as a "Fire-and-Forget" wrapper.
// Usage: runAsync(func() { ... })
func runAsync(task func()) {
	go func() {
		// Recover helps prevent the server from crashing if the background task fails
		defer func() {
			if r := recover(); r != nil {
				// In production, you would log this error properly
				fmt.Printf("⚠️ Background task panic: %v\n", r)
			}
		}()

		task()
	}()
}

// hashToken hashes a token using SHA256 (deterministic, for database lookup)
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// userToClaims converts entity.User to domain.UserClaims
func userToClaims(user *entity.User) *domain.UserClaims {
	return &domain.UserClaims{
		ID:                   user.ID,
		BirthDate:            user.BirthDate,
		MobileNumber:         user.MobileNumber,
		NationalIdentityCode: user.NationalIDCode,
		FirstName:            user.FirstName,
		LastName:             user.LastName,
		FatherName:           user.FatherName,
		Gender:               user.Gender,
		DeathStatus:          user.DeathStatus,
		IDSerie:              user.IDSerie,
		IDSerial:             user.IDSerial,
		CertificateNumber:    user.CertificateNumber,
		Email:                user.Email,
		PhoneNumberConfirmed: user.PhoneNumberConfirmed,
		IsActive:             user.IsActive,
		LastLoginAt:          user.LastLoginAt,
		ShahkarVerification:  user.ShahkarVerification,
		NIDVerification:      user.NIDVerification,
	}
}

// generateOTP generates a cryptographically secure random N-digit OTP code
func generateOTP(length int) string {
	var builder strings.Builder
	builder.Grow(length) // Pre-allocate capacity

	// Generate random bytes (each byte can represent 0-255, we only need 0-9)
	randomBytes := make([]byte, length)
	if _, err := rand.Read(randomBytes); err != nil {
		// Fallback: if crypto/rand fails, return empty (should never happen in practice)
		return ""
	}

	// Convert each byte to a digit (0-9)
	for _, b := range randomBytes {
		digit := int(b) % 10
		builder.WriteByte(byte('0' + digit))
	}

	return builder.String()
}

// getStringField safely extracts a string field from a map[string]interface{}
// Returns an error if the field is missing or not a string
func getStringField(data map[string]interface{}, key, fieldName string) (string, error) {
	value, exists := data[key]
	if !exists {
		return "", domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, fmt.Sprintf("%s not found in registration data", fieldName))
	}

	strValue, ok := value.(string)
	if !ok {
		return "", domainerrors.NewDomainError(domainerrors.ErrCodeInvalidInput, fmt.Sprintf("Invalid %s", fieldName))
	}

	return strValue, nil
}

// getOptionalStringField safely extracts an optional string field from a map[string]interface{}
// Returns nil if the field is missing or empty, otherwise returns a pointer to the string
func getOptionalStringField(data map[string]interface{}, key string) *string {
	value, exists := data[key]
	if !exists || value == nil {
		return nil
	}

	strValue, ok := value.(string)
	if !ok || strValue == "" {
		return nil
	}

	return &strValue
}
