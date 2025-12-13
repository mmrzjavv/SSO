package ports

// TokenHasher handles token hashing (deterministic, for lookup)
type TokenHasher interface {
	Hash(token string) string
}

