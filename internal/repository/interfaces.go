package repository

import "linkedin/internal/domain"

// UserRepository defines operations on users.
type UserRepository interface {
	Create(user *domain.User) error
	GetByID(id string) (*domain.User, error)
	GetAll() ([]*domain.User, error)
}

// ConnectionRepository defines operations on user connections (bidirectional graph).
type ConnectionRepository interface {
	// Connect creates a bidirectional connection between two users.
	Connect(userID1, userID2 string) error
	// AreConnected checks if two users are directly connected.
	AreConnected(userID1, userID2 string) bool
	// GetConnections returns all 1st-degree connection IDs for a user.
	GetConnections(userID string) []string
	// ConnectionCount returns the number of 1st-degree connections for a user.
	ConnectionCount(userID string) int
}

// PostRepository defines operations on posts.
type PostRepository interface {
	Create(post *domain.Post) error
	GetByID(id string) (*domain.Post, error)
	// GetByUserIDs returns posts from the given user IDs, sorted by CreatedAt desc,
	// with offset-based pagination.
	GetByUserIDs(userIDs []string, page, size int) ([]*domain.Post, int)
}

// TimelineFeedRepository stores pre-computed timeline feeds for users.
// Non-celebrity posts are fan-out on write into each connection's feed.
type TimelineFeedRepository interface {
	// Push adds a post to a user's pre-computed feed.
	Push(userID string, post *domain.Post)
	// GetFeed returns the pre-computed feed posts sorted by CreatedAt desc.
	GetFeed(userID string) []*domain.Post
	// GetFeedCount returns the total number of posts in a user's feed.
	GetFeedCount(userID string) int
}

// LikeRepository defines operations on likes.
type LikeRepository interface {
	Like(postID, userID string) error
	Unlike(postID, userID string) error
	// GetLikesByPostID returns ALL likes for a post (use sparingly, prefer paginated).
	GetLikesByPostID(postID string) []domain.Like
	// GetLikesPaginated returns a paginated subset of likes for a post, newest first.
	GetLikesPaginated(postID string, page, size int) ([]domain.Like, int)
	HasLiked(postID, userID string) bool
	CountByPostID(postID string) int
}

// CommentRepository defines operations on comments.
type CommentRepository interface {
	Create(comment *domain.Comment) error
	GetByPostID(postID string) []*domain.Comment
	// GetByPostIDPaginated returns a paginated subset of comments, newest first.
	GetByPostIDPaginated(postID string, page, size int) ([]*domain.Comment, int)
	CountByPostID(postID string) int
}

