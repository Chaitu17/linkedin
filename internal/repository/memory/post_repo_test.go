package memory

import (
	"fmt"
	"linkedin/internal/domain"
	"sync"
	"testing"
	"time"
)

func TestPostRepo_Create(t *testing.T) {
	repo := NewPostRepository()

	post := &domain.Post{
		ID:        "p1",
		AuthorID:  "u1",
		Text:      "Hello World",
		CreatedAt: time.Now(),
	}

	err := repo.Create(post)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Duplicate
	err = repo.Create(post)
	if err == nil {
		t.Fatal("expected error for duplicate post")
	}
}

func TestPostRepo_GetByID(t *testing.T) {
	repo := NewPostRepository()

	// Not found
	_, err := repo.GetByID("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent post")
	}

	// Found
	post := &domain.Post{ID: "p1", AuthorID: "u1", Text: "Hi", CreatedAt: time.Now()}
	repo.Create(post)

	got, err := repo.GetByID("p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Text != "Hi" {
		t.Errorf("expected 'Hi', got '%s'", got.Text)
	}
}

func TestPostRepo_GetByUserIDs_Empty(t *testing.T) {
	repo := NewPostRepository()

	// Empty userIDs
	posts, total := repo.GetByUserIDs([]string{}, 0, 10)
	if posts != nil {
		t.Errorf("expected nil, got %v", posts)
	}
	if total != 0 {
		t.Errorf("expected 0 total, got %d", total)
	}

	// Zero size
	posts, total = repo.GetByUserIDs([]string{"u1"}, 0, 0)
	if posts != nil {
		t.Errorf("expected nil for zero size")
	}

	// Negative size
	posts, total = repo.GetByUserIDs([]string{"u1"}, 0, -1)
	if posts != nil {
		t.Errorf("expected nil for negative size")
	}
}

func TestPostRepo_GetByUserIDs_Pagination(t *testing.T) {
	repo := NewPostRepository()

	// Create 5 posts for u1 (different times)
	baseTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		repo.Create(&domain.Post{
			ID:        fmt.Sprintf("p%d", i),
			AuthorID:  "u1",
			Text:      fmt.Sprintf("Post %d", i),
			CreatedAt: baseTime.Add(time.Duration(i) * time.Hour),
		})
	}

	// Page 0, size 2 → newest 2
	posts, total := repo.GetByUserIDs([]string{"u1"}, 0, 2)
	if total != 5 {
		t.Errorf("expected total 5, got %d", total)
	}
	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}
	if posts[0].ID != "p4" {
		t.Errorf("expected p4 first, got %s", posts[0].ID)
	}
	if posts[1].ID != "p3" {
		t.Errorf("expected p3 second, got %s", posts[1].ID)
	}

	// Page 2, size 2 → last post
	posts, total = repo.GetByUserIDs([]string{"u1"}, 2, 2)
	if len(posts) != 1 {
		t.Fatalf("expected 1 post on last page, got %d", len(posts))
	}
	if posts[0].ID != "p0" {
		t.Errorf("expected p0, got %s", posts[0].ID)
	}

	// Page beyond range
	posts, total = repo.GetByUserIDs([]string{"u1"}, 10, 2)
	if len(posts) != 0 {
		t.Errorf("expected 0 posts beyond range, got %d", len(posts))
	}
	if total != 5 {
		t.Errorf("expected total still 5, got %d", total)
	}
}

func TestPostRepo_GetByUserIDs_MultipleUsers(t *testing.T) {
	repo := NewPostRepository()

	baseTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// u1: posts at hour 1, 3, 5
	// u2: posts at hour 2, 4
	repo.Create(&domain.Post{ID: "u1p1", AuthorID: "u1", Text: "a", CreatedAt: baseTime.Add(1 * time.Hour)})
	repo.Create(&domain.Post{ID: "u1p2", AuthorID: "u1", Text: "b", CreatedAt: baseTime.Add(3 * time.Hour)})
	repo.Create(&domain.Post{ID: "u1p3", AuthorID: "u1", Text: "c", CreatedAt: baseTime.Add(5 * time.Hour)})
	repo.Create(&domain.Post{ID: "u2p1", AuthorID: "u2", Text: "d", CreatedAt: baseTime.Add(2 * time.Hour)})
	repo.Create(&domain.Post{ID: "u2p2", AuthorID: "u2", Text: "e", CreatedAt: baseTime.Add(4 * time.Hour)})

	// Merged result should be: u1p3(5h), u2p2(4h), u1p2(3h), u2p1(2h), u1p1(1h)
	posts, total := repo.GetByUserIDs([]string{"u1", "u2"}, 0, 10)
	if total != 5 {
		t.Errorf("expected total 5, got %d", total)
	}
	if len(posts) != 5 {
		t.Fatalf("expected 5 posts, got %d", len(posts))
	}

	expectedOrder := []string{"u1p3", "u2p2", "u1p2", "u2p1", "u1p1"}
	for i, expected := range expectedOrder {
		if posts[i].ID != expected {
			t.Errorf("position %d: expected %s, got %s", i, expected, posts[i].ID)
		}
	}
}

func TestPostRepo_Concurrency(t *testing.T) {
	repo := NewPostRepository()
	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			repo.Create(&domain.Post{
				ID:        fmt.Sprintf("p%d", id),
				AuthorID:  "u1",
				Text:      "text",
				CreatedAt: time.Now(),
			})
		}(i)
	}
	wg.Wait()

	_, total := repo.GetByUserIDs([]string{"u1"}, 0, 100)
	if total != 50 {
		t.Errorf("expected 50, got %d", total)
	}
}

