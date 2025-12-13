package service

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/domain/repository"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// UserServiceImpl implements UserService
type UserServiceImpl struct {
	userRepo repository.UserRepository
	hasher   ports.PasswordHasher
}

// NewUserService creates a new user service implementation
func NewUserService(
	userRepo repository.UserRepository,
	hasher ports.PasswordHasher,
) ports.UserService {
	return &UserServiceImpl{
		userRepo: userRepo,
		hasher:   hasher,
	}
}

// GetByID retrieves a user by ID
func (s *UserServiceImpl) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "User not found", err)
	}
	return user, nil
}

// GetByEmail retrieves a user by email
func (s *UserServiceImpl) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "User not found", err)
	}
	return user, nil
}

// VerifyPassword verifies a user's password
func (s *UserServiceImpl) VerifyPassword(ctx context.Context, user *entity.User, password string) (bool, error) {
	return s.hasher.Verify(user.PasswordHash, password), nil
}

