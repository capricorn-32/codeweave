package user

import (
	"context"
	"time"

	"github.com/codeweave/backend/internal/auth"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Service defines user business operations.
type Service interface {
	Register(ctx context.Context, email, username, password string) (*User, error)
	Authenticate(ctx context.Context, email, password string) (*User, error)
	GetUser(ctx context.Context, id string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
}

type service struct {
	userRepo Repository
	tokenMgr auth.TokenManager
}

// NewService creates a new user service.
func NewService(userRepo Repository, tokenMgr auth.TokenManager) Service {
	return &service{
		userRepo: userRepo,
		tokenMgr: tokenMgr,
	}
}

// Register registers a new user.
func (s *service) Register(ctx context.Context, email, username, password string) (*User, error) {
	if email == "" || username == "" || password == "" {
		return nil, apperrors.NewValidationError("email, username, and password are required")
	}

	if len(password) < 8 {
		return nil, apperrors.NewValidationError("password must be at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to hash password", err)
	}

	user := &User{
		ID:           uuid.New().String(),
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	user.PasswordHash = ""
	return user, nil
}

// Authenticate authenticates a user with email and password.
func (s *service) Authenticate(ctx context.Context, email, password string) (*User, error) {
	if email == "" || password == "" {
		return nil, apperrors.NewValidationError("email and password are required")
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, apperrors.NewUnauthorizedError("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, apperrors.NewUnauthorizedError("invalid email or password")
	}

	user.PasswordHash = ""
	return user, nil
}

// GetUser gets a user by ID.
func (s *service) GetUser(ctx context.Context, id string) (*User, error) {
	return s.userRepo.GetByID(ctx, id)
}

// UpdateUser updates a user.
func (s *service) UpdateUser(ctx context.Context, user *User) error {
	user.UpdatedAt = time.Now()
	return s.userRepo.Update(ctx, user)
}
