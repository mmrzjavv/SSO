package ports

// PasswordHasher handles password hashing and verification
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hashedPassword, password string) bool
}

