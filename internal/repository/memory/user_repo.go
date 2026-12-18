package memory

import (
	"fmt"
	"linkedin/internal/domain"
	"linkedin/internal/repository"
	"sync"
)

// userRepo is a thread-safe in-memory user store.
type userRepo struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

func NewUserRepository() repository.UserRepository {
	return &userRepo{
		users: make(map[string]*domain.User),
	}
}

func (r *userRepo) Create(user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.users[user.ID]; exists {
		return fmt.Errorf("user with id %s already exists", user.ID)
	}
	r.users[user.ID] = user
	return nil
}

func (r *userRepo) GetByID(id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[id]
	if !ok {
		return nil, fmt.Errorf("user not found: %s", id)
	}
	return user, nil
}

func (r *userRepo) GetAll() ([]*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*domain.User, 0, len(r.users))
	for _, u := range r.users {
		result = append(result, u)
	}
	return result, nil
}

