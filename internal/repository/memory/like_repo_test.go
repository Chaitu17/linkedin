package memory

import (
	"fmt"
	"sync"
	"testing"
)

func TestLikeRepo_Like(t *testing.T) {
	repo := NewLikeRepository()

	err := repo.Like("p1", "u1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Idempotent - liking again should not error
	err = repo.Like("p1", "u1")
	if err != nil {
		t.Fatalf("expected idempotent like, got %v", err)
	}

	// Count should still be 1
	if repo.CountByPostID("p1") != 1 {
		t.Errorf("expected count 1 after duplicate like, got %d", repo.CountByPostID("p1"))
	}
}

func TestLikeRepo_Unlike(t *testing.T) {
	repo := NewLikeRepository()

	// Unlike non-existent - should not error
	err := repo.Unlike("p1", "u1")
	if err != nil {
		t.Fatalf("unlike non-existent should not error, got %v", err)
	}

	// Like then unlike
	repo.Like("p1", "u1")
	repo.Like("p1", "u2")

	err = repo.Unlike("p1", "u1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.CountByPostID("p1") != 1 {
		t.Errorf("expected 1 after unlike, got %d", repo.CountByPostID("p1"))
	}
	if repo.HasLiked("p1", "u1") {
		t.Error("u1 should no longer have liked p1")
	}
	if !repo.HasLiked("p1", "u2") {
		t.Error("u2 should still have liked p1")
	}

	// Unlike when post has no likes set (nil set case)
	err = repo.Unlike("p999", "u1")
	if err != nil {
		t.Fatalf("unlike on nil set should not error, got %v", err)
	}
}

func TestLikeRepo_HasLiked(t *testing.T) {
	repo := NewLikeRepository()

	if repo.HasLiked("p1", "u1") {
		t.Error("should not have liked")
	}

	repo.Like("p1", "u1")
	if !repo.HasLiked("p1", "u1") {
		t.Error("should have liked")
	}

	// Different post
	if repo.HasLiked("p2", "u1") {
		t.Error("should not have liked p2")
	}

	// Nil set for post
	if repo.HasLiked("p999", "u1") {
		t.Error("should not have liked nonexistent post")
	}
}

func TestLikeRepo_CountByPostID(t *testing.T) {
	repo := NewLikeRepository()

	if repo.CountByPostID("p1") != 0 {
		t.Error("expected 0 for non-existent post")
	}

	repo.Like("p1", "u1")
	repo.Like("p1", "u2")
	repo.Like("p1", "u3")

	if repo.CountByPostID("p1") != 3 {
		t.Errorf("expected 3, got %d", repo.CountByPostID("p1"))
	}
}

func TestLikeRepo_GetLikesByPostID(t *testing.T) {
	repo := NewLikeRepository()

	// Empty
	likes := repo.GetLikesByPostID("p1")
	if len(likes) != 0 {
		t.Errorf("expected 0 likes, got %d", len(likes))
	}

	repo.Like("p1", "u1")
	repo.Like("p1", "u2")

	likes = repo.GetLikesByPostID("p1")
	if len(likes) != 2 {
		t.Errorf("expected 2 likes, got %d", len(likes))
	}
}

func TestLikeRepo_GetLikesPaginated(t *testing.T) {
	repo := NewLikeRepository()

	// Empty post
	likes, total := repo.GetLikesPaginated("p1", 0, 10)
	if len(likes) != 0 {
		t.Errorf("expected 0, got %d", len(likes))
	}
	if total != 0 {
		t.Errorf("expected total 0, got %d", total)
	}

	// Add 20 likes
	for i := 0; i < 20; i++ {
		repo.Like("p1", fmt.Sprintf("u%d", i))
	}

	// Page 0, size 5
	likes, total = repo.GetLikesPaginated("p1", 0, 5)
	if total != 20 {
		t.Errorf("expected total 20, got %d", total)
	}
	if len(likes) != 5 {
		t.Errorf("expected 5 likes, got %d", len(likes))
	}

	// Page 3, size 5 → last 5
	likes, total = repo.GetLikesPaginated("p1", 3, 5)
	if len(likes) != 5 {
		t.Errorf("expected 5 likes on page 3, got %d", len(likes))
	}

	// Page 4, size 5 → beyond range
	likes, total = repo.GetLikesPaginated("p1", 4, 5)
	if len(likes) != 0 {
		t.Errorf("expected 0 beyond range, got %d", len(likes))
	}
	if total != 20 {
		t.Errorf("expected total 20, got %d", total)
	}

	// Page 0, size 100 → all 20
	likes, total = repo.GetLikesPaginated("p1", 0, 100)
	if len(likes) != 20 {
		t.Errorf("expected 20, got %d", len(likes))
	}
}

func TestLikeRepo_GetLikesPaginated_NewestFirst(t *testing.T) {
	repo := NewLikeRepository()

	repo.Like("p1", "first")
	repo.Like("p1", "second")
	repo.Like("p1", "third")

	likes, _ := repo.GetLikesPaginated("p1", 0, 10)
	// Newest first: third, second, first
	if likes[0].UserID != "third" {
		t.Errorf("expected 'third' first, got %s", likes[0].UserID)
	}
	if likes[2].UserID != "first" {
		t.Errorf("expected 'first' last, got %s", likes[2].UserID)
	}
}

func TestLikeRepo_Concurrency(t *testing.T) {
	repo := NewLikeRepository()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			repo.Like("p1", fmt.Sprintf("u%d", id))
		}(i)
	}
	wg.Wait()

	if repo.CountByPostID("p1") != 100 {
		t.Errorf("expected 100, got %d", repo.CountByPostID("p1"))
	}
}

