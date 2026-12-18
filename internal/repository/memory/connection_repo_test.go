package memory

import (
	"fmt"
	"sync"
	"testing"
)

func TestConnectionRepo_Connect(t *testing.T) {
	repo := NewConnectionRepository()

	// Successful connection
	err := repo.Connect("u1", "u2")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Self-connection should fail
	err = repo.Connect("u1", "u1")
	if err == nil {
		t.Fatal("expected error for self-connection")
	}

	// Duplicate connection should be idempotent (no error)
	err = repo.Connect("u1", "u2")
	if err != nil {
		t.Fatalf("duplicate connect should not error, got %v", err)
	}
}

func TestConnectionRepo_AreConnected(t *testing.T) {
	repo := NewConnectionRepository()

	// Not connected
	if repo.AreConnected("u1", "u2") {
		t.Error("expected not connected")
	}

	// After connecting - bidirectional
	repo.Connect("u1", "u2")
	if !repo.AreConnected("u1", "u2") {
		t.Error("expected u1->u2 connected")
	}
	if !repo.AreConnected("u2", "u1") {
		t.Error("expected u2->u1 connected (bidirectional)")
	}

	// Non-existent user
	if repo.AreConnected("u1", "u999") {
		t.Error("expected not connected with non-existent")
	}
}

func TestConnectionRepo_GetConnections(t *testing.T) {
	repo := NewConnectionRepository()

	// No connections
	conns := repo.GetConnections("u1")
	if conns != nil {
		t.Errorf("expected nil, got %v", conns)
	}

	// With connections
	repo.Connect("u1", "u2")
	repo.Connect("u1", "u3")
	repo.Connect("u1", "u4")

	conns = repo.GetConnections("u1")
	if len(conns) != 3 {
		t.Errorf("expected 3 connections, got %d", len(conns))
	}

	// Check u2 has 1 connection (to u1)
	conns = repo.GetConnections("u2")
	if len(conns) != 1 {
		t.Errorf("expected 1 connection for u2, got %d", len(conns))
	}
}

func TestConnectionRepo_ConnectionCount(t *testing.T) {
	repo := NewConnectionRepository()

	// Zero connections
	if repo.ConnectionCount("u1") != 0 {
		t.Error("expected 0 connections")
	}

	repo.Connect("u1", "u2")
	repo.Connect("u1", "u3")

	if repo.ConnectionCount("u1") != 2 {
		t.Errorf("expected 2, got %d", repo.ConnectionCount("u1"))
	}
	if repo.ConnectionCount("u2") != 1 {
		t.Errorf("expected 1, got %d", repo.ConnectionCount("u2"))
	}
}

func TestConnectionRepo_Concurrency(t *testing.T) {
	repo := NewConnectionRepository()
	var wg sync.WaitGroup

	// Create 100 connections to u1 concurrently
	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			repo.Connect("u1", fmt.Sprintf("u%d", id+1000))
		}(i)
	}
	wg.Wait()

	if repo.ConnectionCount("u1") != 100 {
		t.Errorf("expected 100 connections, got %d", repo.ConnectionCount("u1"))
	}
}

