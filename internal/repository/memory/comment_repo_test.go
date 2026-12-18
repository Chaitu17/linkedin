package memory

import (
	"fmt"
	"linkedin/internal/domain"
	"sync"
	"testing"
	"time"
)

func TestCommentRepo_Create(t *testing.T) {
	repo := NewCommentRepository()

	comment := &domain.Comment{
		ID:        "c1",
		PostID:    "p1",
		UserID:    "u1",
		Text:      "Great post!",
		CreatedAt: time.Now(),
	}

	err := repo.Create(comment)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestCommentRepo_GetByPostID(t *testing.T) {
	repo := NewCommentRepository()

	// Empty
	comments := repo.GetByPostID("p1")
	if len(comments) != 0 {
		t.Errorf("expected 0, got %d", len(comments))
	}

	// Add comments
	repo.Create(&domain.Comment{ID: "c1", PostID: "p1", UserID: "u1", Text: "First", CreatedAt: time.Now()})
	repo.Create(&domain.Comment{ID: "c2", PostID: "p1", UserID: "u2", Text: "Second", CreatedAt: time.Now()})
	repo.Create(&domain.Comment{ID: "c3", PostID: "p2", UserID: "u1", Text: "Other post", CreatedAt: time.Now()})

	comments = repo.GetByPostID("p1")
	if len(comments) != 2 {
		t.Errorf("expected 2 comments for p1, got %d", len(comments))
	}

	comments = repo.GetByPostID("p2")
	if len(comments) != 1 {
		t.Errorf("expected 1 comment for p2, got %d", len(comments))
	}
}

func TestCommentRepo_GetByPostID_NewestFirst(t *testing.T) {
	repo := NewCommentRepository()

	repo.Create(&domain.Comment{ID: "c1", PostID: "p1", UserID: "u1", Text: "First", CreatedAt: time.Now()})
	repo.Create(&domain.Comment{ID: "c2", PostID: "p1", UserID: "u2", Text: "Second", CreatedAt: time.Now()})

	comments := repo.GetByPostID("p1")
	// Newest first
	if comments[0].ID != "c2" {
		t.Errorf("expected c2 first (newest), got %s", comments[0].ID)
	}
}

func TestCommentRepo_GetByPostIDPaginated(t *testing.T) {
	repo := NewCommentRepository()

	// Empty
	comments, total := repo.GetByPostIDPaginated("p1", 0, 10)
	if len(comments) != 0 {
		t.Errorf("expected 0, got %d", len(comments))
	}
	if total != 0 {
		t.Errorf("expected total 0, got %d", total)
	}

	// Add 15 comments
	for i := 0; i < 15; i++ {
		repo.Create(&domain.Comment{
			ID:        fmt.Sprintf("c%d", i),
			PostID:    "p1",
			UserID:    fmt.Sprintf("u%d", i),
			Text:      fmt.Sprintf("Comment %d", i),
			CreatedAt: time.Now(),
		})
	}

	// Page 0, size 5
	comments, total = repo.GetByPostIDPaginated("p1", 0, 5)
	if total != 15 {
		t.Errorf("expected total 15, got %d", total)
	}
	if len(comments) != 5 {
		t.Errorf("expected 5, got %d", len(comments))
	}

	// Page 2, size 5 → last 5
	comments, total = repo.GetByPostIDPaginated("p1", 2, 5)
	if len(comments) != 5 {
		t.Errorf("expected 5, got %d", len(comments))
	}

	// Page 3, size 5 → beyond range
	comments, total = repo.GetByPostIDPaginated("p1", 3, 5)
	if len(comments) != 0 {
		t.Errorf("expected 0, got %d", len(comments))
	}
	if total != 15 {
		t.Errorf("expected total 15, got %d", total)
	}
}

func TestCommentRepo_CountByPostID(t *testing.T) {
	repo := NewCommentRepository()

	if repo.CountByPostID("p1") != 0 {
		t.Error("expected 0 for nonexistent post")
	}

	repo.Create(&domain.Comment{ID: "c1", PostID: "p1", UserID: "u1", Text: "a", CreatedAt: time.Now()})
	repo.Create(&domain.Comment{ID: "c2", PostID: "p1", UserID: "u2", Text: "b", CreatedAt: time.Now()})

	if repo.CountByPostID("p1") != 2 {
		t.Errorf("expected 2, got %d", repo.CountByPostID("p1"))
	}
}

func TestCommentRepo_Concurrency(t *testing.T) {
	repo := NewCommentRepository()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			repo.Create(&domain.Comment{
				ID:        fmt.Sprintf("c%d", id),
				PostID:    "p1",
				UserID:    fmt.Sprintf("u%d", id),
				Text:      "concurrent",
				CreatedAt: time.Now(),
			})
		}(i)
	}
	wg.Wait()

	if repo.CountByPostID("p1") != 100 {
		t.Errorf("expected 100, got %d", repo.CountByPostID("p1"))
	}
}

