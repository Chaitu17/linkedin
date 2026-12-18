package service

import (
	"linkedin/internal/domain"
	"linkedin/internal/repository/memory"
	"testing"
	"time"
)

func TestPostService_CreatePost(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	// Author doesn't exist
	_, err := svc.CreatePost("nonexistent", "Hello", "")
	if err == nil {
		t.Fatal("expected error for nonexistent author")
	}

	// Successful create
	u, _ := userSvc.CreateUser("Alice", "")
	post, err := svc.CreatePost(u.ID, "Hello World", "http://img.com/1.jpg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if post.AuthorID != u.ID {
		t.Errorf("expected author %s, got %s", u.ID, post.AuthorID)
	}
	if post.Text != "Hello World" {
		t.Errorf("expected text 'Hello World', got '%s'", post.Text)
	}
	if post.ImageURL != "http://img.com/1.jpg" {
		t.Errorf("expected image URL, got '%s'", post.ImageURL)
	}
}

func TestPostService_CreatePost_FanOutForNonCelebrity(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	author, _ := userSvc.CreateUser("Author", "")
	follower, _ := userSvc.CreateUser("Follower", "")
	connRepo.Connect(author.ID, follower.ID)

	// Author is not a celebrity (only 1 connection)
	post, _ := svc.CreatePost(author.ID, "Non-celeb post", "")

	// Wait a bit for async fan-out
	time.Sleep(50 * time.Millisecond)

	// Follower's feed should have the post
	feed := feedRepo.GetFeed(follower.ID)
	if len(feed) != 1 {
		t.Fatalf("expected 1 post in follower feed, got %d", len(feed))
	}
	if feed[0].ID != post.ID {
		t.Errorf("expected post %s, got %s", post.ID, feed[0].ID)
	}
}

func TestPostService_CreatePost_NoFanOutForCelebrity(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	celeb, _ := userSvc.CreateUser("Celebrity", "")

	// Create enough connections to make celeb a celebrity
	for i := 0; i < CelebrityThreshold; i++ {
		follower, _ := userSvc.CreateUser("F", "")
		connRepo.Connect(celeb.ID, follower.ID)
	}

	// Celeb posts — should NOT fan out
	svc.CreatePost(celeb.ID, "Celebrity post", "")

	time.Sleep(50 * time.Millisecond)

	// Check first follower's feed — should be empty (no fan-out for celebrity)
	conns := connRepo.GetConnections(celeb.ID)
	feed := feedRepo.GetFeed(conns[0])
	if len(feed) != 0 {
		t.Errorf("expected 0 posts in follower feed (celebrity should not fan out), got %d", len(feed))
	}
}

func TestPostService_GetPostDetail(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	// Post not found
	_, err := svc.GetPostDetail("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent post")
	}

	// Create post with likes and comments
	author, _ := userSvc.CreateUser("Author", "http://pic.com/author.jpg")
	liker, _ := userSvc.CreateUser("Liker", "http://pic.com/liker.jpg")
	commenter, _ := userSvc.CreateUser("Commenter", "")

	post, _ := svc.CreatePost(author.ID, "Test post", "")
	svc.LikePost(post.ID, liker.ID)
	svc.CommentOnPost(post.ID, commenter.ID, "Nice post!")

	detail, err := svc.GetPostDetail(post.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.LikesCount != 1 {
		t.Errorf("expected 1 like, got %d", detail.LikesCount)
	}
	if detail.CommentsCount != 1 {
		t.Errorf("expected 1 comment, got %d", detail.CommentsCount)
	}
	if len(detail.LikedBy) != 1 {
		t.Fatalf("expected 1 liker, got %d", len(detail.LikedBy))
	}
	if detail.LikedBy[0].Name != "Liker" {
		t.Errorf("expected Liker, got %s", detail.LikedBy[0].Name)
	}
	if len(detail.Comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(detail.Comments))
	}
	if detail.Comments[0].Text != "Nice post!" {
		t.Errorf("expected 'Nice post!', got '%s'", detail.Comments[0].Text)
	}
	if detail.Comments[0].UserName != "Commenter" {
		t.Errorf("expected Commenter, got %s", detail.Comments[0].UserName)
	}
}

func TestPostService_GetPostDetailPaginated(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	author, _ := userSvc.CreateUser("Author", "")
	post, _ := svc.CreatePost(author.ID, "Popular post", "")

	// Add 25 likes and 30 comments
	for i := 0; i < 25; i++ {
		u, _ := userSvc.CreateUser("U", "")
		svc.LikePost(post.ID, u.ID)
	}
	for i := 0; i < 30; i++ {
		u, _ := userSvc.CreateUser("C", "")
		svc.CommentOnPost(post.ID, u.ID, "Comment")
	}

	// Paginated: likes page 0 size 5, comments page 0 size 10
	detail, err := svc.GetPostDetailPaginated(post.ID, 0, 5, 0, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.LikesCount != 25 {
		t.Errorf("expected 25 total likes, got %d", detail.LikesCount)
	}
	if detail.CommentsCount != 30 {
		t.Errorf("expected 30 total comments, got %d", detail.CommentsCount)
	}
	if len(detail.LikedBy) != 5 {
		t.Errorf("expected 5 likes in page, got %d", len(detail.LikedBy))
	}
	if len(detail.Comments) != 10 {
		t.Errorf("expected 10 comments in page, got %d", len(detail.Comments))
	}
	if !detail.HasMoreLikes {
		t.Error("expected HasMoreLikes=true")
	}
	if !detail.HasMoreComments {
		t.Error("expected HasMoreComments=true")
	}

	// Last page of likes: page 4, size 5 → 5 likes, no more
	detail, _ = svc.GetPostDetailPaginated(post.ID, 4, 5, 0, 10)
	if len(detail.LikedBy) != 5 {
		t.Errorf("expected 5 on last page, got %d", len(detail.LikedBy))
	}
	if detail.HasMoreLikes {
		t.Error("expected HasMoreLikes=false on last page")
	}

	// Beyond range
	detail, _ = svc.GetPostDetailPaginated(post.ID, 10, 5, 10, 10)
	if len(detail.LikedBy) != 0 {
		t.Errorf("expected 0 beyond range, got %d", len(detail.LikedBy))
	}
	if len(detail.Comments) != 0 {
		t.Errorf("expected 0 beyond range, got %d", len(detail.Comments))
	}
}

func TestPostService_GetPostDetailPaginated_NonexistentPost(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)

	_, err := svc.GetPostDetailPaginated("nonexistent", 0, 10, 0, 10)
	if err == nil {
		t.Fatal("expected error for nonexistent post")
	}
}

func TestPostService_GetPostDetailPaginated_DeletedUser(t *testing.T) {
	// Test that likes/comments from users that can't be resolved still work
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	author, _ := userSvc.CreateUser("Author", "")
	post, _ := svc.CreatePost(author.ID, "Test", "")

	// Directly add a like from a non-existent user via repo
	likeRepo.Like(post.ID, "ghost_user")
	commentRepo.Create(&domain.Comment{
		ID:        "ghost_comment",
		PostID:    post.ID,
		UserID:    "ghost_user",
		Text:      "Ghost comment",
		CreatedAt: time.Now(),
	})

	detail, err := svc.GetPostDetailPaginated(post.ID, 0, 10, 0, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Ghost user like won't be resolved to UserSummary
	if detail.LikesCount != 1 {
		t.Errorf("expected 1 like count, got %d", detail.LikesCount)
	}
	// likedBy won't have the ghost since GetByID fails
	if len(detail.LikedBy) != 0 {
		t.Errorf("expected 0 resolved likers (ghost), got %d", len(detail.LikedBy))
	}
	// Comment detail should still exist but without user name
	if len(detail.Comments) != 1 {
		t.Fatalf("expected 1 comment, got %d", len(detail.Comments))
	}
	if detail.Comments[0].UserName != "" {
		t.Errorf("expected empty username for ghost, got '%s'", detail.Comments[0].UserName)
	}
}

func TestPostService_LikePost(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	// Post doesn't exist
	err := svc.LikePost("nonexistent", "u1")
	if err == nil {
		t.Fatal("expected error for nonexistent post")
	}

	// User doesn't exist
	author, _ := userSvc.CreateUser("Author", "")
	post, _ := svc.CreatePost(author.ID, "Post", "")
	err = svc.LikePost(post.ID, "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent user")
	}

	// Successful like
	liker, _ := userSvc.CreateUser("Liker", "")
	err = svc.LikePost(post.ID, liker.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPostService_UnlikePost(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	author, _ := userSvc.CreateUser("Author", "")
	post, _ := svc.CreatePost(author.ID, "Post", "")
	liker, _ := userSvc.CreateUser("Liker", "")

	// Unlike when not liked — should not error
	err := svc.UnlikePost(post.ID, liker.ID)
	if err != nil {
		t.Fatalf("unlike when not liked should not error, got %v", err)
	}

	// Like then unlike
	svc.LikePost(post.ID, liker.ID)
	err = svc.UnlikePost(post.ID, liker.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPostService_CommentOnPost(t *testing.T) {
	userRepo := memory.NewUserRepository()
	postRepo := memory.NewPostRepository()
	likeRepo := memory.NewLikeRepository()
	commentRepo := memory.NewCommentRepository()
	connRepo := memory.NewConnectionRepository()
	feedRepo := memory.NewTimelineFeedRepository()
	timelineSvc := NewTimelineService(connRepo, postRepo, userRepo, feedRepo)
	svc := NewPostService(postRepo, likeRepo, commentRepo, userRepo, timelineSvc)
	userSvc := NewUserService(userRepo)

	// Post doesn't exist
	_, err := svc.CommentOnPost("nonexistent", "u1", "text")
	if err == nil {
		t.Fatal("expected error for nonexistent post")
	}

	// User doesn't exist
	author, _ := userSvc.CreateUser("Author", "")
	post, _ := svc.CreatePost(author.ID, "Post", "")
	_, err = svc.CommentOnPost(post.ID, "nonexistent", "text")
	if err == nil {
		t.Fatal("expected error for nonexistent user")
	}

	// Successful comment
	commenter, _ := userSvc.CreateUser("Commenter", "")
	comment, err := svc.CommentOnPost(post.ID, commenter.ID, "Nice!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if comment.Text != "Nice!" {
		t.Errorf("expected 'Nice!', got '%s'", comment.Text)
	}
	if comment.PostID != post.ID {
		t.Errorf("expected post ID %s, got %s", post.ID, comment.PostID)
	}
	if comment.UserID != commenter.ID {
		t.Errorf("expected user ID %s, got %s", commenter.ID, comment.UserID)
	}
}

