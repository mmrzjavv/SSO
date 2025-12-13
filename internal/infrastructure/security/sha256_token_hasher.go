package security

import (
	"crypto/sha256"
	"encoding/hex"

	"sso/internal/usecase/ports"
)

// SHA256TokenHasher implements TokenHasher using SHA256 (deterministic)
type SHA256TokenHasher struct{}

// NewSHA256TokenHasher creates a new SHA256 token hasher
func NewSHA256TokenHasher() ports.TokenHasher {
	return &SHA256TokenHasher{}
}

// Hash hashes a token using SHA256
func (h *SHA256TokenHasher) Hash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

