package memory

import (
	"fmt"
	"linkedin/internal/domain"
	"sync"
	"testing"
	"time"
)

func TestUserRepo_Create(t *testing.T) {
	repo := NewUserRepository()

	user := &domain.User{
		ID:            "u1",
		Name:          "Alice",
		ProfilePicURL: "http://pic.com/alice.jpg",
		CreatedAt:     time.Now(),
	}

	// Successful create
	err := repo.Create(user)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Duplicate create
	err = repo.Create(user)
	if err == nil {
		t.Fatal("expected error for duplicate user, got nil")
	}
}

func TestUserRepo_GetByID(t *testing.T) {
	repo := NewUserRepository()

	// Not found
	_, err := repo.GetByID("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent user")
	}

	// Found
	user := &domain.User{ID: "u1", Name: "Bob", CreatedAt: time.Now()}
	repo.Create(user)

	got, err := repo.GetByID("u1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "Bob" {
		t.Errorf("expected Bob, got %s", got.Name)
	}
}

func TestUserRepo_GetAll(t *testing.T) {
	repo := NewUserRepository()

	// Empty
	users, err := repo.GetAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 0 {
		t.Errorf("expected 0 users, got %d", len(users))
	}

	// With users
	repo.Create(&domain.User{ID: "u1", Name: "A", CreatedAt: time.Now()})
	repo.Create(&domain.User{ID: "u2", Name: "B", CreatedAt: time.Now()})

	users, err = repo.GetAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}

func TestUserRepo_Concurrency(t *testing.T) {
	repo := NewUserRepository()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			user := &domain.User{
				ID:        fmt.Sprintf("u%d", id),
				Name:      fmt.Sprintf("User%d", id),
				CreatedAt: time.Now(),
			}
			repo.Create(user)
		}(i)
	}
	wg.Wait()

	users, _ := repo.GetAll()
	if len(users) != 100 {
		t.Errorf("expected 100 users, got %d", len(users))
	}
}


