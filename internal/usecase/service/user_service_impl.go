package service

import (
	"context"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/domain/repository"
	domainerrors "sso/internal/shared/errors"
	"sso/internal/usecase/ports"
)

// UserServiceImpl handles user-related operations
// It provides methods to find users and verify passwords
type UserServiceImpl struct {
	userRepo repository.UserRepository // Database access for users
	hasher   ports.PasswordHasher      // Password hashing/verification (Argon2id)
}

// NewUserService creates a new user service
func NewUserService(
	userRepo repository.UserRepository,
	hasher ports.PasswordHasher,
) ports.UserService {
	return &UserServiceImpl{
		userRepo: userRepo,
		hasher:   hasher,
	}
}

// GetByID finds a user by their unique ID
func (s *UserServiceImpl) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "User not found", err)
	}
	return user, nil
}

// GetByEmail finds a user by their email address
func (s *UserServiceImpl) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "User not found", err)
	}
	return user, nil
}

// GetByMobileNumber finds a user by their mobile number
func (s *UserServiceImpl) GetByMobileNumber(ctx context.Context, mobileNumber string) (*entity.User, error) {
	user, err := s.userRepo.GetByMobileNumber(mobileNumber)
	if err != nil {
		return nil, domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "User not found", err)
	}
	return user, nil
}

// VerifyPassword checks if the provided password matches the user's stored password hash
// Returns true if password is correct, false otherwise
func (s *UserServiceImpl) VerifyPassword(ctx context.Context, user *entity.User, password string) (bool, error) {
	return s.hasher.Verify(user.PasswordHash, password), nil
}

// CreateUser creates a new user with the provided password
// The password will be hashed before storing
func (s *UserServiceImpl) CreateUser(ctx context.Context, user *entity.User, password string) error {
	// Hash the password
	passwordHash, err := s.hasher.Hash(password)
	if err != nil {
		return err
	}
	
	// Set the password hash on the user entity
	user.PasswordHash = passwordHash
	
	// Create the user in the repository
	return s.userRepo.Create(user)
}

// ChangePassword changes a user's password
// The new password will be hashed before storing
func (s *UserServiceImpl) ChangePassword(ctx context.Context, userID uuid.UUID, newPassword string) error {
	// Get the user
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeNotFound, "User not found", err)
	}

	// Hash the new password
	passwordHash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return domainerrors.NewDomainErrorWithCause(domainerrors.ErrCodeInternal, "Failed to hash password", err)
	}

	// Update the password hash
	user.PasswordHash = passwordHash

	// Update the user in the repository
	return s.userRepo.Update(user)
}

