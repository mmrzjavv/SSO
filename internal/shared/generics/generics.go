package generics

import (
	"time"

	"github.com/google/uuid"
)

// Entity represents a base entity with common fields
type Entity interface {
	GetID() uuid.UUID
	GetCreatedAt() time.Time
	GetUpdatedAt() time.Time
}

// Repository provides generic repository operations
type Repository[T Entity] interface {
	Create(entity *T) error
	GetByID(id uuid.UUID) (*T, error)
	Update(entity *T) error
	Delete(id uuid.UUID) error
	Exists(id uuid.UUID) (bool, error)
}

// ListOptions provides pagination and filtering options
type ListOptions struct {
	Page     int
	PageSize int
	SortBy   string
	SortDir  string // "asc" or "desc"
}

// ListResult represents a paginated list result
type ListResult[T Entity] struct {
	Items      []T
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

// ListRepository provides list operations with pagination
type ListRepository[T Entity] interface {
	Repository[T]
	List(options ListOptions) (*ListResult[T], error)
	Count() (int64, error)
}
