package memory

import (
	"linkedin/internal/domain"
	"linkedin/internal/repository"
	"sync"
)

// commentRepo stores comments indexed by post for fast retrieval.
// Comments are stored newest-first for efficient paginated reads.
type commentRepo struct {
	mu           sync.RWMutex
	comments     map[string]*domain.Comment  // commentID -> Comment
	postComments map[string][]*domain.Comment // postID -> comments ordered newest first
}

func NewCommentRepository() repository.CommentRepository {
	return &commentRepo{
		comments:     make(map[string]*domain.Comment),
		postComments: make(map[string][]*domain.Comment),
	}
}

func (r *commentRepo) Create(comment *domain.Comment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.comments[comment.ID] = comment
	// Prepend (newest first) for efficient paginated reads
	r.postComments[comment.PostID] = append([]*domain.Comment{comment}, r.postComments[comment.PostID]...)
	return nil
}

func (r *commentRepo) GetByPostID(postID string) []*domain.Comment {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.postComments[postID]
}

// GetByPostIDPaginated returns a paginated window of comments (newest first).
// Only loads O(size) data, critical for celebrity posts with millions of comments.
func (r *commentRepo) GetByPostIDPaginated(postID string, page, size int) ([]*domain.Comment, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	all := r.postComments[postID]
	total := len(all)
	offset := page * size
	if offset >= total {
		return nil, total
	}
	end := offset + size
	if end > total {
		end = total
	}
	result := make([]*domain.Comment, end-offset)
	copy(result, all[offset:end])
	return result, total
}

func (r *commentRepo) CountByPostID(postID string) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.postComments[postID])
}
