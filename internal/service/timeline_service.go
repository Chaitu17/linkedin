package service

import (
	"container/heap"
	"linkedin/internal/domain"
	"linkedin/internal/repository"
)

// CelebrityThreshold defines the connection count above which a user is
// considered a "celebrity". Celebrity posts use fan-out on read (pull model)
// while non-celebrity posts use fan-out on write (push model).
const CelebrityThreshold = 10000

// TimelineService builds a user's feed using a hybrid fan-out approach:
//   - Non-celebrity connections: posts are pre-computed (pushed) into the user's feed on write.
//   - Celebrity connections: posts are pulled at read time via k-way merge.
//
// This avoids the O(N) fan-out cost when a celebrity (with millions of connections) posts,
// while keeping read latency low for the common case (pre-computed feed).
type TimelineService struct {
	connRepo repository.ConnectionRepository
	postRepo repository.PostRepository
	userRepo repository.UserRepository
	feedRepo repository.TimelineFeedRepository
}

func NewTimelineService(
	connRepo repository.ConnectionRepository,
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
	feedRepo repository.TimelineFeedRepository,
) *TimelineService {
	return &TimelineService{
		connRepo: connRepo,
		postRepo: postRepo,
		userRepo: userRepo,
		feedRepo: feedRepo,
	}
}

// TimelineResponse represents a paginated timeline.
type TimelineResponse struct {
	Posts []*domain.Post `json:"posts"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
	Total int           `json:"total"`
}

// GetTimeline returns a merged timeline from:
//  1. The user's pre-computed feed (posts from non-celebrity connections, pushed on write)
//  2. Posts from celebrity connections + self (pulled on read via k-way merge)
//
// The two streams are merged using a heap to produce a globally sorted result.
//
// Time complexity:  O((offset + size) * log(C + 1))  where C = number of celebrity connections
//                   (typically C is very small, e.g., < 50)
// Space complexity: O(C + 1) for the heap (not O(total_connections))
func (s *TimelineService) GetTimeline(userID string, page, size int) (*TimelineResponse, error) {
	if _, err := s.userRepo.GetByID(userID); err != nil {
		return nil, err
	}

	// Separate connections into celebrities and non-celebrities.
	// Non-celebrity posts are already in feedRepo; celebrity posts need to be pulled.
	connections := s.connRepo.GetConnections(userID)

	celebrityIDs := make([]string, 0)
	for _, connID := range connections {
		if s.connRepo.ConnectionCount(connID) >= CelebrityThreshold {
			celebrityIDs = append(celebrityIDs, connID)
		}
	}

	// Always include self posts via pull (user's own posts aren't pushed to their own feed)
	pullIDs := append(celebrityIDs, userID)

	// Get pre-computed feed (from non-celebrity connections)
	precomputedFeed := s.feedRepo.GetFeed(userID)

	// Use k-way merge: one stream per celebrity + self, plus one stream for precomputed feed.
	posts, total := s.mergeTimeline(precomputedFeed, pullIDs, page, size)

	return &TimelineResponse{
		Posts: posts,
		Page:  page,
		Size:  size,
		Total: total,
	}, nil
}

// IsCelebrity checks if a user exceeds the celebrity threshold.
func (s *TimelineService) IsCelebrity(userID string) bool {
	return s.connRepo.ConnectionCount(userID) >= CelebrityThreshold
}

// FanOutPost pushes a post to all the author's connections' pre-computed feeds.
// This should ONLY be called for non-celebrity authors.
func (s *TimelineService) FanOutPost(post *domain.Post) {
	connections := s.connRepo.GetConnections(post.AuthorID)
	for _, connID := range connections {
		s.feedRepo.Push(connID, post)
	}
}

// ----- Heap-based k-way merge for hybrid timeline -----

// mergeItem represents one element in the merge heap.
type mergeItem struct {
	post      *domain.Post
	sourceID  string // "precomputed" or a userID for pull sources
	sourceIdx int    // cursor position in that source's list
}

// mergeHeap is a max-heap ordered by CreatedAt (newest first).
type mergeHeap []*mergeItem

func (h mergeHeap) Len() int { return len(h) }
func (h mergeHeap) Less(i, j int) bool {
	return h[i].post.CreatedAt.After(h[j].post.CreatedAt)
}
func (h mergeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *mergeHeap) Push(x interface{}) {
	*h = append(*h, x.(*mergeItem))
}

func (h *mergeHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return item
}

const precomputedSourceID = "__precomputed__"

// mergeTimeline merges the pre-computed feed with pull-based sources (celebrity + self)
// using a heap, and applies pagination.
func (s *TimelineService) mergeTimeline(
	precomputedFeed []*domain.Post,
	pullIDs []string,
	page, size int,
) ([]*domain.Post, int) {
	if size <= 0 {
		return nil, 0
	}

	// Build a map of pull sources (celebrity + self posts, sorted desc)
	pullSources := make(map[string][]*domain.Post, len(pullIDs))
	total := len(precomputedFeed)
	for _, uid := range pullIDs {
		posts, count := s.postRepo.GetByUserIDs([]string{uid}, 0, 100000)
		pullSources[uid] = posts
		total += count
	}

	offset := page * size
	if offset >= total {
		return nil, total
	}

	// Initialize heap with first element from each source
	h := &mergeHeap{}
	heap.Init(h)

	if len(precomputedFeed) > 0 {
		heap.Push(h, &mergeItem{
			post:      precomputedFeed[0],
			sourceID:  precomputedSourceID,
			sourceIdx: 0,
		})
	}

	for _, uid := range pullIDs {
		if posts := pullSources[uid]; len(posts) > 0 {
			heap.Push(h, &mergeItem{
				post:      posts[0],
				sourceID:  uid,
				sourceIdx: 0,
			})
		}
	}

	// Advance through merged stream
	need := offset + size
	if need > total {
		need = total
	}

	result := make([]*domain.Post, 0, size)
	seen := make(map[string]struct{}) // deduplicate posts that appear in multiple sources
	count := 0

	for h.Len() > 0 && count < need {
		item := heap.Pop(h).(*mergeItem)

		// Deduplicate
		if _, dup := seen[item.post.ID]; dup {
			s.pushNext(h, item, precomputedFeed, pullSources)
			total--
			if need > total {
				need = total
			}
			continue
		}
		seen[item.post.ID] = struct{}{}
		count++

		if count > offset {
			result = append(result, item.post)
		}

		// Push next element from the same source
		s.pushNext(h, item, precomputedFeed, pullSources)
	}

	return result, total
}

// pushNext advances the cursor in the source that the popped item came from.
func (s *TimelineService) pushNext(
	h *mergeHeap,
	item *mergeItem,
	precomputedFeed []*domain.Post,
	pullSources map[string][]*domain.Post,
) {
	nextIdx := item.sourceIdx + 1

	if item.sourceID == precomputedSourceID {
		if nextIdx < len(precomputedFeed) {
			heap.Push(h, &mergeItem{
				post:      precomputedFeed[nextIdx],
				sourceID:  precomputedSourceID,
				sourceIdx: nextIdx,
			})
		}
	} else {
		if posts := pullSources[item.sourceID]; nextIdx < len(posts) {
			heap.Push(h, &mergeItem{
				post:      posts[nextIdx],
				sourceID:  item.sourceID,
				sourceIdx: nextIdx,
			})
		}
	}
}
