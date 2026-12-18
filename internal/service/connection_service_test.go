package service

import (
	"linkedin/internal/repository/memory"
	"testing"
)

func TestConnectionService_Connect(t *testing.T) {
	userRepo := memory.NewUserRepository()
	connRepo := memory.NewConnectionRepository()
	svc := NewConnectionService(connRepo, userRepo)
	userSvc := NewUserService(userRepo)

	u1, _ := userSvc.CreateUser("Alice", "")
	u2, _ := userSvc.CreateUser("Bob", "")

	// Successful connect
	err := svc.Connect(u1.ID, u2.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// User1 doesn't exist
	err = svc.Connect("nonexistent", u2.ID)
	if err == nil {
		t.Fatal("expected error for nonexistent user1")
	}

	// User2 doesn't exist
	err = svc.Connect(u1.ID, "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent user2")
	}
}

func TestConnectionService_GetConnections(t *testing.T) {
	userRepo := memory.NewUserRepository()
	connRepo := memory.NewConnectionRepository()
	svc := NewConnectionService(connRepo, userRepo)
	userSvc := NewUserService(userRepo)

	// User doesn't exist
	_, err := svc.GetConnections("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent user")
	}

	u1, _ := userSvc.CreateUser("Alice", "")
	u2, _ := userSvc.CreateUser("Bob", "")
	u3, _ := userSvc.CreateUser("Charlie", "")

	svc.Connect(u1.ID, u2.ID)
	svc.Connect(u1.ID, u3.ID)

	conns, err := svc.GetConnections(u1.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conns) != 2 {
		t.Errorf("expected 2 connections, got %d", len(conns))
	}
}

func TestConnectionService_AreConnected(t *testing.T) {
	userRepo := memory.NewUserRepository()
	connRepo := memory.NewConnectionRepository()
	svc := NewConnectionService(connRepo, userRepo)
	userSvc := NewUserService(userRepo)

	u1, _ := userSvc.CreateUser("Alice", "")
	u2, _ := userSvc.CreateUser("Bob", "")

	if svc.AreConnected(u1.ID, u2.ID) {
		t.Error("should not be connected yet")
	}

	svc.Connect(u1.ID, u2.ID)

	if !svc.AreConnected(u1.ID, u2.ID) {
		t.Error("should be connected")
	}
	if !svc.AreConnected(u2.ID, u1.ID) {
		t.Error("should be bidirectional")
	}
}

