package memory

import (
	"linkedin/internal/domain"
	"linkedin/internal/repository"
	"sort"
	"sync"
)

// timelineFeedRepo stores pre-computed timeline feeds per user.
// Posts from non-celebrity connections are pushed here on write.
type timelineFeedRepo struct {
	mu    sync.RWMutex
	feeds map[string][]*domain.Post // userID -> posts sorted by CreatedAt desc
}

func NewTimelineFeedRepository() repository.TimelineFeedRepository {
	return &timelineFeedRepo{
		feeds: make(map[string][]*domain.Post),
	}
}

func (r *timelineFeedRepo) Push(userID string, post *domain.Post) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.feeds[userID] = append(r.feeds[userID], post)
	// Maintain desc order by CreatedAt (newest first)
	sort.Slice(r.feeds[userID], func(i, j int) bool {
		return r.feeds[userID][i].CreatedAt.After(r.feeds[userID][j].CreatedAt)
	})
}

func (r *timelineFeedRepo) GetFeed(userID string) []*domain.Post {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.feeds[userID]
}

func (r *timelineFeedRepo) GetFeedCount(userID string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.feeds[userID])
}

