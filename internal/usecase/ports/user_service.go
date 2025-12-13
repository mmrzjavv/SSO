package ports

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
)

// UserService defines user service operations
type UserService interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	VerifyPassword(ctx context.Context, user *entity.User, password string) (bool, error)
}
