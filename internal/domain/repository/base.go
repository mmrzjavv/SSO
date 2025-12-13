package repository

import (
	"time"

	"github.com/google/uuid"
)

// BaseRepository defines common repository operations
type BaseRepository[T any] interface {
	Create(entity *T) error
	GetByID(id uuid.UUID) (*T, error)
	Update(entity *T) error
	Delete(id uuid.UUID) error
	Exists(id uuid.UUID) (bool, error)
}

// ListRepository extends BaseRepository with list operations
type ListRepository[T any] interface {
	BaseRepository[T]
	List(options ListOptions) (*ListResult[T], error)
	Count() (int64, error)
}

// ListOptions provides pagination and filtering options
type ListOptions struct {
	Page     int
	PageSize int
	SortBy   string
	SortDir  string // "asc" or "desc"
	Filters  map[string]interface{}
}

// ListResult represents a paginated list result
type ListResult[T any] struct {
	Items      []T
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

// Timestampable interface for entities with timestamps
type Timestampable interface {
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
	SetCreatedAt(t time.Time)
	SetUpdatedAt(t time.Time)
}

// Identifiable interface for entities with IDs
type Identifiable interface {
	GetID() uuid.UUID
	SetID(id uuid.UUID)
}
