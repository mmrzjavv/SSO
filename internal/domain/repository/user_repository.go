package repository

import (
	"github.com/google/uuid"

	"sso/internal/domain/entity"
)

// UserRepository defines user repository operations
type UserRepository interface {
	Create(user *entity.User) error
	GetByID(id uuid.UUID) (*entity.User, error)
	GetByEmail(email string) (*entity.User, error)
	GetByMobileNumber(mobileNumber string) (*entity.User, error)
	Update(user *entity.User) error
	Delete(id uuid.UUID) error
	Exists(id uuid.UUID) (bool, error)
	ExistsByEmail(email string) (bool, error)
	ExistsByMobileNumber(mobileNumber string) (bool, error)
}
