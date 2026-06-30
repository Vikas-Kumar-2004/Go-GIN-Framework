package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"api_rate_limiting/domain"
)

type userService struct {
	userRepo domain.UserRepository
}

func NewUserService(userRepo domain.UserRepository) domain.UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) Signup(name string) (*domain.User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("name is required")
	}

	apiKey, err := generateAPIKey()
	if err != nil {
		return nil, errors.New("failed to generate API key")
	}

	user := &domain.User{
		Name:   name,
		APIKey: apiKey,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

func generateAPIKey() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "API-" + hex.EncodeToString(bytes), nil
}
