package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
	"sso/internal/usecase/ports"
)

const (
	argon2Time    = 1
	argon2Memory = 64 * 1024 // 64 MB
	argon2Threads = 4
	argon2KeyLen  = 32
)

// Argon2idHasher implements PasswordHasher using Argon2id
type Argon2idHasher struct{}

// NewArgon2idHasher creates a new Argon2id hasher
func NewArgon2idHasher() ports.PasswordHasher {
	return &Argon2idHasher{}
}

// Hash hashes a password using Argon2id
func (h *Argon2idHasher) Hash(password string) (string, error) {
	// Generate random salt
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Hash password
	hash := argon2.IDKey([]byte(password), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)

	// Encode to base64
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// Format: $argon2id$v=19$m=65536,t=1,p=4$salt$hash
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argon2Memory, argon2Time, argon2Threads, b64Salt, b64Hash), nil
}

// Verify verifies a password against a hash
func (h *Argon2idHasher) Verify(hashedPassword, password string) bool {
	// Parse the hash
	parts := strings.Split(hashedPassword, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}

	// Extract parameters
	var version int
	var memory, time, threads uint32
	_, err := fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil {
		return false
	}
	_, err = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err != nil {
		return false
	}

	// Decode salt and hash
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}

	// Compute hash
	otherHash := argon2.IDKey([]byte(password), salt, time, memory, uint8(threads), uint32(len(hash)))

	// Constant-time comparison
	return subtle.ConstantTimeCompare(hash, otherHash) == 1
}

