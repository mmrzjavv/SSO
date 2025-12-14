package security

import (
	"crypto/rsa"
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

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
	// Encrypt sensitive claims
	claimsData := map[string]interface{}{
		"sub":       claims.Subject,
		"is_active": claims.IsActive,
	}

	claimsJSON, err := json.Marshal(claimsData)
	if err != nil {
		return "", errors.New("failed to marshal claims")
	}

	var encryptedClaims string
	if s.encryptionService != nil {
		encryptedClaims, err = s.encryptionService.EncryptString(string(claimsJSON))
		if err != nil {
			return "", errors.New("failed to encrypt claims")
		}
	} else {
		// Fallback: base64 encode if encryption is not available
		encryptedClaims = string(claimsJSON)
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
	var claimsData map[string]interface{}
	if s.encryptionService != nil {
		decryptedJSON, err := s.encryptionService.DecryptString(encryptedClaims)
		if err != nil {
			return nil, errors.New("failed to decrypt claims")
		}

		if err := json.Unmarshal([]byte(decryptedJSON), &claimsData); err != nil {
			return nil, errors.New("failed to unmarshal decrypted claims")
		}
	} else {
		// Fallback: direct unmarshal if encryption is not available
		if err := json.Unmarshal([]byte(encryptedClaims), &claimsData); err != nil {
			return nil, errors.New("failed to unmarshal claims")
		}
	}

	// Extract decrypted claims
	subject, ok := claimsData["sub"].(string)
	if !ok {
		return nil, errors.New("missing or invalid subject")
	}

	isActive, ok := claimsData["is_active"].(bool)
	if !ok {
		return nil, errors.New("missing or invalid is_active")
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
		Subject:   subject,
		IsActive:  isActive,
		Issuer:    iss,
		Audience:  aud,
		IssuedAt:  time.Unix(iat, 0),
		ExpiresAt: time.Unix(exp, 0),
	}, nil
}
