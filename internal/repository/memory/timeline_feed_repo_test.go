package memory

import (
	"linkedin/internal/domain"
	"testing"
	"time"
)

func TestTimelineFeedRepo_Push(t *testing.T) {
	repo := NewTimelineFeedRepository()

	post := &domain.Post{ID: "p1", AuthorID: "u1", Text: "Hi", CreatedAt: time.Now()}
	repo.Push("u2", post)

	if repo.GetFeedCount("u2") != 1 {
		t.Errorf("expected 1, got %d", repo.GetFeedCount("u2"))
	}
}

func TestTimelineFeedRepo_GetFeed_Empty(t *testing.T) {
	repo := NewTimelineFeedRepository()

	feed := repo.GetFeed("u1")
	if len(feed) != 0 {
		t.Errorf("expected empty feed, got %d", len(feed))
	}
}

func TestTimelineFeedRepo_GetFeed_SortedNewestFirst(t *testing.T) {
	repo := NewTimelineFeedRepository()

	baseTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repo.Push("u1", &domain.Post{ID: "p1", AuthorID: "a", Text: "old", CreatedAt: baseTime})
	repo.Push("u1", &domain.Post{ID: "p2", AuthorID: "b", Text: "new", CreatedAt: baseTime.Add(time.Hour)})
	repo.Push("u1", &domain.Post{ID: "p3", AuthorID: "c", Text: "middle", CreatedAt: baseTime.Add(30 * time.Minute)})

	feed := repo.GetFeed("u1")
	if len(feed) != 3 {
		t.Fatalf("expected 3, got %d", len(feed))
	}
	if feed[0].ID != "p2" {
		t.Errorf("expected p2 first (newest), got %s", feed[0].ID)
	}
	if feed[1].ID != "p3" {
		t.Errorf("expected p3 second, got %s", feed[1].ID)
	}
	if feed[2].ID != "p1" {
		t.Errorf("expected p1 last (oldest), got %s", feed[2].ID)
	}
}

func TestTimelineFeedRepo_GetFeedCount(t *testing.T) {
	repo := NewTimelineFeedRepository()

	if repo.GetFeedCount("u1") != 0 {
		t.Error("expected 0")
	}

	repo.Push("u1", &domain.Post{ID: "p1", AuthorID: "a", CreatedAt: time.Now()})
	repo.Push("u1", &domain.Post{ID: "p2", AuthorID: "b", CreatedAt: time.Now()})

	if repo.GetFeedCount("u1") != 2 {
		t.Errorf("expected 2, got %d", repo.GetFeedCount("u1"))
	}
}

func TestTimelineFeedRepo_MultipleUsers(t *testing.T) {
	repo := NewTimelineFeedRepository()

	post := &domain.Post{ID: "p1", AuthorID: "author", Text: "shared", CreatedAt: time.Now()}
	repo.Push("u1", post)
	repo.Push("u2", post)
	repo.Push("u3", post)

	if repo.GetFeedCount("u1") != 1 {
		t.Error("expected 1 for u1")
	}
	if repo.GetFeedCount("u2") != 1 {
		t.Error("expected 1 for u2")
	}
	if repo.GetFeedCount("u3") != 1 {
		t.Error("expected 1 for u3")
	}
}

