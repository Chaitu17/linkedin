package memory

import (
	"linkedin/internal/domain"
	"linkedin/internal/repository"
	"sync"
	"time"
)

// likeRepo stores likes with O(1) dedup check using a set per post.
// Likes are stored in reverse chronological order for efficient paginated reads.
type likeRepo struct {
	mu      sync.RWMutex
	likes   map[string][]domain.Like      // postID -> ordered list of likes (newest first)
	likeSet map[string]map[string]struct{} // postID -> set of userIDs (for O(1) dedup)
}

func NewLikeRepository() repository.LikeRepository {
	return &likeRepo{
		likes:   make(map[string][]domain.Like),
		likeSet: make(map[string]map[string]struct{}),
	}
}

func (r *likeRepo) Like(postID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.likeSet[postID] == nil {
		r.likeSet[postID] = make(map[string]struct{})
	}
	if _, exists := r.likeSet[postID][userID]; exists {
		return nil // already liked, idempotent
	}
	r.likeSet[postID][userID] = struct{}{}
	// Prepend (newest first) for efficient paginated reads
	r.likes[postID] = append([]domain.Like{{
		PostID:    postID,
		UserID:    userID,
		CreatedAt: time.Now(),
	}}, r.likes[postID]...)
	return nil
}

func (r *likeRepo) Unlike(postID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.likeSet[postID] == nil {
		return nil
	}
	if _, exists := r.likeSet[postID][userID]; !exists {
		return nil
	}
	delete(r.likeSet[postID], userID)
	// Remove from list — for production this would be a tombstone/lazy delete,
	// but for correctness we remove here.
	likes := r.likes[postID]
	for i, l := range likes {
		if l.UserID == userID {
			r.likes[postID] = append(likes[:i], likes[i+1:]...)
			break
		}
	}
	return nil
}

func (r *likeRepo) GetLikesByPostID(postID string) []domain.Like {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.likes[postID]
}

// GetLikesPaginated returns a paginated window of likes (newest first).
// Only loads O(size) data, critical for celebrity posts with millions of likes.
func (r *likeRepo) GetLikesPaginated(postID string, page, size int) ([]domain.Like, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	all := r.likes[postID]
	total := len(all)
	offset := page * size
	if offset >= total {
		return nil, total
	}
	end := offset + size
	if end > total {
		end = total
	}
	// Return a copy of the slice window
	result := make([]domain.Like, end-offset)
	copy(result, all[offset:end])
	return result, total
}

func (r *likeRepo) HasLiked(postID, userID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.likeSet[postID] == nil {
		return false
	}
	_, exists := r.likeSet[postID][userID]
	return exists
}

func (r *likeRepo) CountByPostID(postID string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.likeSet[postID])
}
