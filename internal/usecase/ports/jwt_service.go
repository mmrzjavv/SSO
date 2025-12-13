package ports

// JWTService handles JWT token signing and verification
type JWTService interface {
	Sign(claims *TokenClaims) (string, error)
	Verify(token string) (*TokenClaims, error)
}

