package memory

import (
	"container/heap"
	"fmt"
	"linkedin/internal/domain"
	"linkedin/internal/repository"
	"sort"
	"sync"
)

// ----- Max-Heap for K-Way Merge -----

// heapItem holds a pointer to a post and the cursor position in that user's sorted list.
type heapItem struct {
	post     *domain.Post
	userID   string
	index    int // current index in that user's sorted post list
}

// postHeap is a max-heap ordered by CreatedAt (newest first).
type postHeap []*heapItem

func (h postHeap) Len() int { return len(h) }
func (h postHeap) Less(i, j int) bool {
	// Max-heap: newest post has higher priority
	return h[i].post.CreatedAt.After(h[j].post.CreatedAt)
}
func (h postHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *postHeap) Push(x interface{}) {
	*h = append(*h, x.(*heapItem))
}

func (h *postHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return item
}

// postRepo stores posts with per-user indexes for efficient timeline queries.
type postRepo struct {
	mu        sync.RWMutex
	posts     map[string]*domain.Post   // postID -> Post
	userPosts map[string][]*domain.Post // userID -> posts sorted by CreatedAt desc
}

func NewPostRepository() repository.PostRepository {
	return &postRepo{
		posts:     make(map[string]*domain.Post),
		userPosts: make(map[string][]*domain.Post),
	}
}

func (r *postRepo) Create(post *domain.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.posts[post.ID]; exists {
		return fmt.Errorf("post with id %s already exists", post.ID)
	}
	r.posts[post.ID] = post
	// Insert into per-user list maintaining desc order by CreatedAt
	r.userPosts[post.AuthorID] = append(r.userPosts[post.AuthorID], post)
	// Sort desc by CreatedAt (newest first)
	sort.Slice(r.userPosts[post.AuthorID], func(i, j int) bool {
		return r.userPosts[post.AuthorID][i].CreatedAt.After(r.userPosts[post.AuthorID][j].CreatedAt)
	})
	return nil
}

func (r *postRepo) GetByID(id string) (*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	post, ok := r.posts[id]
	if !ok {
		return nil, fmt.Errorf("post not found: %s", id)
	}
	return post, nil
}

// GetByUserIDs performs a true k-way merge using a max-heap over the sorted
// per-user post lists. This avoids collecting and re-sorting all posts.
//
// Time:  O((offset + size) * log K)  where K = len(userIDs)
// Space: O(K) for the heap
//
// We only advance the heap enough to reach the requested page, then stop.
func (r *postRepo) GetByUserIDs(userIDs []string, page, size int) ([]*domain.Post, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(userIDs) == 0 || size <= 0 {
		return nil, 0
	}

	// Calculate total count (needed for pagination metadata).
	total := 0
	for _, uid := range userIDs {
		total += len(r.userPosts[uid])
	}

	offset := page * size
	if offset >= total {
		return nil, total
	}

	// Initialize the max-heap with the first (newest) post from each user's list.
	h := &postHeap{}
	heap.Init(h)
	for _, uid := range userIDs {
		if posts, ok := r.userPosts[uid]; ok && len(posts) > 0 {
			heap.Push(h, &heapItem{
				post:   posts[0],
				userID: uid,
				index:  0,
			})
		}
	}

	// Advance through the merged stream: skip `offset` items, then collect `size`.
	need := offset + size
	if need > total {
		need = total
	}

	result := make([]*domain.Post, 0, size)
	count := 0

	for h.Len() > 0 && count < need {
		item := heap.Pop(h).(*heapItem)
		count++

		// Only collect posts that fall within the requested page window.
		if count > offset {
			result = append(result, item.post)
		}

		// Push the next post from the same user's list into the heap.
		nextIdx := item.index + 1
		if userPosts, ok := r.userPosts[item.userID]; ok && nextIdx < len(userPosts) {
			heap.Push(h, &heapItem{
				post:   userPosts[nextIdx],
				userID: item.userID,
				index:  nextIdx,
			})
		}
	}

	return result, total
}

