package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// BaseService defines common service operations
type BaseService[TEntity any, TCreateDTO any, TUpdateDTO any, TResponseDTO any] interface {
	Create(ctx context.Context, dto TCreateDTO) (*TResponseDTO, error)
	GetByID(ctx context.Context, id uuid.UUID) (*TResponseDTO, error)
	Update(ctx context.Context, id uuid.UUID, dto TUpdateDTO) (*TResponseDTO, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
}

// ListService extends BaseService with list operations
type ListService[TEntity any, TCreateDTO any, TUpdateDTO any, TResponseDTO any] interface {
	BaseService[TEntity, TCreateDTO, TUpdateDTO, TResponseDTO]
	List(ctx context.Context, options ListOptions) (*ListResult[TResponseDTO], error)
	Count(ctx context.Context) (int64, error)
}

// ListOptions provides pagination and filtering options
type ListOptions struct {
	Page     int
	PageSize int
	SortBy   string
	SortDir  string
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

// ClockService provides time operations
type ClockService interface {
	Now() time.Time
	Since(t time.Time) time.Duration
}

// UUIDService provides UUID generation operations
type UUIDService interface {
	New() uuid.UUID
	NewString() string
	Parse(s string) (uuid.UUID, error)
	MustParse(s string) uuid.UUID
}
