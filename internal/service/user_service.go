package service

import (
	"linkedin/internal/domain"
	"linkedin/internal/repository"
	"time"

	"github.com/google/uuid"
)

// UserService handles user-related business logic.
type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) CreateUser(name, profilePicURL string) (*domain.User, error) {
	user := &domain.User{
		ID:            uuid.New().String(),
		Name:          name,
		ProfilePicURL: profilePicURL,
		CreatedAt:     time.Now(),
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetUser(id string) (*domain.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *UserService) GetAllUsers() ([]*domain.User, error) {
	return s.userRepo.GetAll()
}

