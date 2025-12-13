package uuid

import (
	"github.com/google/uuid"
)

// Generator provides an abstraction for UUID generation
type Generator interface {
	New() uuid.UUID
	NewString() string
	Parse(s string) (uuid.UUID, error)
	MustParse(s string) uuid.UUID
}

// UUIDGenerator implements Generator using google/uuid
type UUIDGenerator struct{}

// NewUUIDGenerator creates a new UUIDGenerator instance
func NewUUIDGenerator() Generator {
	return &UUIDGenerator{}
}

// New generates a new UUID
func (u *UUIDGenerator) New() uuid.UUID {
	return uuid.New()
}

// NewString generates a new UUID as a string
func (u *UUIDGenerator) NewString() string {
	return uuid.New().String()
}

// Parse parses a UUID string
func (u *UUIDGenerator) Parse(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

// MustParse parses a UUID string and panics on error
func (u *UUIDGenerator) MustParse(s string) uuid.UUID {
	return uuid.MustParse(s)
}
