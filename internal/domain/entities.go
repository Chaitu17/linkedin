package domain

import "time"

// User represents a registered user on the platform.
type User struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ProfilePicURL string `json:"profile_pic_url"`
	CreatedAt     time.Time `json:"created_at"`
}

// Post represents a user's post which can contain text and an optional image.
type Post struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"author_id"`
	Text      string    `json:"text"`
	ImageURL  string    `json:"image_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Like represents a user liking a post.
type Like struct {
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Comment represents a user's comment on a post.
type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// PostDetail is an enriched view of a post with likes and comments.
// Uses pagination for likes/comments to handle celebrity-scale posts
// (millions of likes/comments on a single post).
type PostDetail struct {
	Post          Post            `json:"post"`
	LikesCount    int             `json:"likes_count"`
	CommentsCount int             `json:"comments_count"`
	LikedBy       []UserSummary   `json:"liked_by"`        // paginated subset
	Comments      []CommentDetail `json:"comments"`         // paginated subset
	HasMoreLikes  bool            `json:"has_more_likes"`
	HasMoreComments bool          `json:"has_more_comments"`
}

// UserSummary is a lightweight user representation for display.
type UserSummary struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ProfilePicURL string `json:"profile_pic_url"`
}

// CommentDetail is a comment enriched with user info.
type CommentDetail struct {
	ID            string    `json:"id"`
	Text          string    `json:"text"`
	UserID        string    `json:"user_id"`
	UserName      string    `json:"user_name"`
	ProfilePicURL string    `json:"profile_pic_url"`
	CreatedAt     time.Time `json:"created_at"`
}

