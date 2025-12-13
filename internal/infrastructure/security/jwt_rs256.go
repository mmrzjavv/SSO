package security

import (
	"crypto/rsa"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"sso/internal/usecase/ports"
)

// JWTServiceRS256 implements JWTService using RS256 algorithm
type JWTServiceRS256 struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	issuer     string
	audience   string
}

// NewJWTServiceRS256 creates a new JWT service with RS256
func NewJWTServiceRS256(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey, issuer, audience string) ports.JWTService {
	return &JWTServiceRS256{
		privateKey: privateKey,
		publicKey:  publicKey,
		issuer:     issuer,
		audience:   audience,
	}
}

// Sign signs a JWT token with RS256
func (s *JWTServiceRS256) Sign(claims *ports.TokenClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub":       claims.Subject,
		"is_active": claims.IsActive,
		"iss":       s.issuer,
		"aud":       s.audience,
		"iat":       claims.IssuedAt.Unix(),
		"exp":       claims.ExpiresAt.Unix(),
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

	// Extract claims
	subject, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("missing or invalid subject")
	}

	isActive, ok := claims["is_active"].(bool)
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

