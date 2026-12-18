package service

import (
	"linkedin/internal/repository/memory"
	"testing"
)

func TestUserService_CreateUser(t *testing.T) {
	userRepo := memory.NewUserRepository()
	svc := NewUserService(userRepo)

	user, err := svc.CreateUser("Alice", "http://pic.com/alice.jpg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Name != "Alice" {
		t.Errorf("expected Alice, got %s", user.Name)
	}
	if user.ProfilePicURL != "http://pic.com/alice.jpg" {
		t.Errorf("unexpected profile pic URL: %s", user.ProfilePicURL)
	}
	if user.ID == "" {
		t.Error("expected non-empty ID")
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}

func TestUserService_GetUser(t *testing.T) {
	userRepo := memory.NewUserRepository()
	svc := NewUserService(userRepo)

	// Not found
	_, err := svc.GetUser("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent user")
	}

	// Found
	created, _ := svc.CreateUser("Bob", "")
	got, err := svc.GetUser(created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "Bob" {
		t.Errorf("expected Bob, got %s", got.Name)
	}
}

func TestUserService_GetAllUsers(t *testing.T) {
	userRepo := memory.NewUserRepository()
	svc := NewUserService(userRepo)

	// Empty
	users, err := svc.GetAllUsers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 0 {
		t.Errorf("expected 0, got %d", len(users))
	}

	// With users
	svc.CreateUser("A", "")
	svc.CreateUser("B", "")

	users, err = svc.GetAllUsers()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2, got %d", len(users))
	}
}

