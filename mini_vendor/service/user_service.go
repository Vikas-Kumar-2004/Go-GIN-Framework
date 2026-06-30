package service

import (
	"context"
	"errors"
	"fmt"

	"pgxpostgress/domain"
	"pgxpostgress/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Sentinel errors — callers can use errors.Is() for precise handling
var (
	ErrEmailRequired    = errors.New("email is required")
	ErrNameRequired     = errors.New("name is required")
	ErrPasswordRequired = errors.New("password is required")
	ErrInvalidUserID    = errors.New("valid user ID is required")
)

type UserService interface {
	List(ctx context.Context) ([]domain.User, int, error)
	Create(ctx context.Context, user domain.User) error
	Get(ctx context.Context, id uuid.UUID) (*domain.User, error)
	Update(ctx context.Context, user domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) List(ctx context.Context) ([]domain.User, int, error) {
	return s.repo.List(ctx)
}

func (s *userService) Create(ctx context.Context, user domain.User) error {
	// Validation
	if user.Email == "" {
		return ErrEmailRequired
	}
	if user.Name == "" {
		return ErrNameRequired
	}
	if user.Password == "" {
		return ErrPasswordRequired
	}

	// Always generate ID in the service layer
	user.ID = uuid.New()

	// Hash password — wrap original error for observability
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("service.Create hash password: %w", err)
	}
	user.Password = string(hashed)

	return s.repo.Create(ctx, user)
}

func (s *userService) Get(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	// Guard against zero-value UUID reaching the DB
	if id == uuid.Nil {
		return nil, ErrInvalidUserID
	}
	return s.repo.Get(ctx, id)
}

func (s *userService) Update(ctx context.Context, user domain.User) error {
	// Ensure the ID is present before hitting the DB
	if user.ID == uuid.Nil {
		return ErrInvalidUserID
	}

	// Confirm the user exists before updating
	if _, err := s.repo.Get(ctx, user.ID); err != nil {
		return fmt.Errorf("service.Update: %w", err)
	}

	return s.repo.Update(ctx, user)
}

func (s *userService) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrInvalidUserID
	}
	return s.repo.Delete(ctx, id)
}
