package security

import (
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"sso/internal/usecase/ports"
)

// JWTServiceRS256 implements JWTService using RS256 algorithm
type JWTServiceRS256 struct {
	privateKey        *rsa.PrivateKey
	publicKey         *rsa.PublicKey
	issuer            string
	audience          string
	encryptionService *AESEncryptionService
}

// NewJWTServiceRS256 creates a new JWT service with RS256
func NewJWTServiceRS256(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey, issuer, audience string, encryptionService *AESEncryptionService) ports.JWTService {
	return &JWTServiceRS256{
		privateKey:        privateKey,
		publicKey:         publicKey,
		issuer:            issuer,
		audience:          audience,
		encryptionService: encryptionService,
	}
}

// Sign signs a JWT token with RS256
func (s *JWTServiceRS256) Sign(claims *ports.TokenClaims) (string, error) {
	// Encrypt sensitive claims - include all user data
	claimsData := map[string]interface{}{
		"id":                     claims.UserClaims.ID.String(),
		"birth_date":             claims.UserClaims.BirthDate,
		"mobile_number":          claims.UserClaims.MobileNumber,
		"national_identity_code": claims.UserClaims.NationalIdentityCode,
		"is_active":              claims.UserClaims.IsActive,
		"phone_number_confirmed": claims.UserClaims.PhoneNumberConfirmed,
		"shahkar_verification":   claims.UserClaims.ShahkarVerification,
		"nid_verification":        claims.UserClaims.NIDVerification,
	}

	// Add optional fields if they exist
	if claims.UserClaims.FirstName != nil {
		claimsData["first_name"] = *claims.UserClaims.FirstName
	}
	if claims.UserClaims.LastName != nil {
		claimsData["last_name"] = *claims.UserClaims.LastName
	}
	if claims.UserClaims.FatherName != nil {
		claimsData["father_name"] = *claims.UserClaims.FatherName
	}
	if claims.UserClaims.Gender != nil {
		claimsData["gender"] = *claims.UserClaims.Gender
	}
	if claims.UserClaims.DeathStatus != nil {
		claimsData["death_status"] = *claims.UserClaims.DeathStatus
	}
	if claims.UserClaims.IDSerie != nil {
		claimsData["id_serie"] = *claims.UserClaims.IDSerie
	}
	if claims.UserClaims.IDSerial != nil {
		claimsData["id_serial"] = *claims.UserClaims.IDSerial
	}
	if claims.UserClaims.CertificateNumber != nil {
		claimsData["certificate_number"] = *claims.UserClaims.CertificateNumber
	}
	if claims.UserClaims.Email != nil {
		claimsData["email"] = *claims.UserClaims.Email
	}
	if claims.UserClaims.LastLoginAt != nil {
		claimsData["last_login_at"] = *claims.UserClaims.LastLoginAt
	}

	claimsJSON, err := json.Marshal(claimsData)
	if err != nil {
		return "", errors.New("failed to marshal claims")
	}

	var encryptedClaims string
	if s.encryptionService != nil {
		encryptedClaims, err = s.encryptionService.EncryptString(string(claimsJSON))
		if err != nil {
			return "", fmt.Errorf("failed to encrypt claims: %w", err)
		}
		// Verify encryption worked - encrypted data should not be readable JSON
		if len(encryptedClaims) == 0 {
			return "", errors.New("encryption produced empty result")
		}
	} else {
		// No encryption service available - this should not happen in production
		return "", errors.New("encryption service is required but not available")
	}

	// Create JWT with encrypted claims
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"enc": encryptedClaims, // Encrypted claims
		"iss": s.issuer,
		"aud": s.audience,
		"iat": claims.IssuedAt.Unix(),
		"exp": claims.ExpiresAt.Unix(),
	})

	tokenString, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// Verify verifies a JWT token with RS256
func (s *JWTServiceRS256) Verify(tokenString string) (*ports.TokenClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims format")
	}

	// Extract encrypted claims
	encryptedClaims, ok := claims["enc"].(string)
	if !ok {
		return nil, errors.New("missing encrypted claims")
	}

	// Decrypt claims
	if s.encryptionService == nil {
		return nil, errors.New("encryption service is required but not available")
	}

	decryptedJSON, err := s.encryptionService.DecryptString(encryptedClaims)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt claims: %w", err)
	}

	var claimsData map[string]interface{}
	if err := json.Unmarshal([]byte(decryptedJSON), &claimsData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal decrypted claims: %w", err)
	}

	// Extract decrypted claims
	idStr, ok := claimsData["id"].(string)
	if !ok {
		return nil, errors.New("missing or invalid id")
	}

	userID, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user id format: %w", err)
	}

	// Parse birth_date - JSON marshals time.Time as RFC3339 string
	var birthDate time.Time
	if bd, ok := claimsData["birth_date"].(string); ok {
		birthDate, err = time.Parse(time.RFC3339, bd)
		if err != nil {
			// Try other common formats
			formats := []string{
				time.RFC3339Nano,
				"2006-01-02T15:04:05Z07:00",
				"2006-01-02 15:04:05",
			}
			for _, format := range formats {
				if parsed, parseErr := time.Parse(format, bd); parseErr == nil {
					birthDate = parsed
					err = nil
					break
				}
			}
			if err != nil {
				return nil, fmt.Errorf("invalid birth_date format: %w", err)
			}
		}
	} else if bd, ok := claimsData["birth_date"].(float64); ok {
		// Unix timestamp (seconds)
		birthDate = time.Unix(int64(bd), 0)
	} else {
		return nil, errors.New("missing or invalid birth_date")
	}

	mobileNumber, _ := claimsData["mobile_number"].(string)
	nationalIDCode, _ := claimsData["national_identity_code"].(string)

	isActive, ok := claimsData["is_active"].(bool)
	if !ok {
		return nil, errors.New("missing or invalid is_active")
	}

	phoneNumberConfirmed, _ := claimsData["phone_number_confirmed"].(bool)
	shahkarVerification, _ := claimsData["shahkar_verification"].(bool)
	nidVerification, _ := claimsData["nid_verification"].(bool)

	// Extract optional fields
	var firstName, lastName, fatherName, gender, deathStatus *string
	var idSerie, idSerial, certificateNumber, email *string
	var lastLoginAt *time.Time

	if fn, ok := claimsData["first_name"].(string); ok {
		firstName = &fn
	}
	if ln, ok := claimsData["last_name"].(string); ok {
		lastName = &ln
	}
	if fn, ok := claimsData["father_name"].(string); ok {
		fatherName = &fn
	}
	if g, ok := claimsData["gender"].(string); ok {
		gender = &g
	}
	if ds, ok := claimsData["death_status"].(string); ok {
		deathStatus = &ds
	}
	if is, ok := claimsData["id_serie"].(string); ok {
		idSerie = &is
	}
	if is, ok := claimsData["id_serial"].(string); ok {
		idSerial = &is
	}
	if cn, ok := claimsData["certificate_number"].(string); ok {
		certificateNumber = &cn
	}
	if e, ok := claimsData["email"].(string); ok {
		email = &e
	}
	if lla, ok := claimsData["last_login_at"].(string); ok {
		if parsed, err := time.Parse(time.RFC3339, lla); err == nil {
			lastLoginAt = &parsed
		}
	} else if lla, ok := claimsData["last_login_at"].(float64); ok {
		parsed := time.Unix(int64(lla), 0)
		lastLoginAt = &parsed
	}

	iss, _ := claims["iss"].(string)
	aud, _ := claims["aud"].(string)

	var iat, exp int64
	if iatFloat, ok := claims["iat"].(float64); ok {
		iat = int64(iatFloat)
	}
	if expFloat, ok := claims["exp"].(float64); ok {
		exp = int64(expFloat)
	}

	return &ports.TokenClaims{
		UserClaims: ports.UserClaims{
			ID:                   userID,
			BirthDate:            birthDate,
			MobileNumber:         mobileNumber,
			NationalIdentityCode: nationalIDCode,
			FirstName:            firstName,
			LastName:             lastName,
			FatherName:           fatherName,
			Gender:               gender,
			DeathStatus:          deathStatus,
			IDSerie:              idSerie,
			IDSerial:             idSerial,
			CertificateNumber:    certificateNumber,
			Email:                email,
			PhoneNumberConfirmed: phoneNumberConfirmed,
			IsActive:             isActive,
			LastLoginAt:          lastLoginAt,
			ShahkarVerification:  shahkarVerification,
			NIDVerification:      nidVerification,
		},
		Issuer:    iss,
		Audience:  aud,
		IssuedAt:  time.Unix(iat, 0),
		ExpiresAt: time.Unix(exp, 0),
	}, nil
}
