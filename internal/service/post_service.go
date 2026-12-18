package service

import (
	"fmt"
	"linkedin/internal/domain"
	"linkedin/internal/repository"
	"time"

	"github.com/google/uuid"
)

// PostService handles post, like, and comment business logic.
type PostService struct {
	postRepo        repository.PostRepository
	likeRepo        repository.LikeRepository
	commentRepo     repository.CommentRepository
	userRepo        repository.UserRepository
	timelineService *TimelineService
}

func NewPostService(
	postRepo repository.PostRepository,
	likeRepo repository.LikeRepository,
	commentRepo repository.CommentRepository,
	userRepo repository.UserRepository,
	timelineService *TimelineService,
) *PostService {
	return &PostService{
		postRepo:        postRepo,
		likeRepo:        likeRepo,
		commentRepo:     commentRepo,
		userRepo:        userRepo,
		timelineService: timelineService,
	}
}

func (s *PostService) CreatePost(authorID, text, imageURL string) (*domain.Post, error) {
	if _, err := s.userRepo.GetByID(authorID); err != nil {
		return nil, fmt.Errorf("author: %w", err)
	}
	post := &domain.Post{
		ID:        uuid.New().String(),
		AuthorID:  authorID,
		Text:      text,
		ImageURL:  imageURL,
		CreatedAt: time.Now(),
	}
	if err := s.postRepo.Create(post); err != nil {
		return nil, err
	}

	// Hybrid fan-out: only push to connections' feeds if the author is NOT a celebrity.
	// Celebrity posts will be pulled at read time to avoid O(N) write amplification.
	if !s.timelineService.IsCelebrity(authorID) {
		go s.timelineService.FanOutPost(post)
	}

	return post, nil
}

func (s *PostService) GetPostDetail(postID string) (*domain.PostDetail, error) {
	return s.GetPostDetailPaginated(postID, 0, 10, 0, 20)
}

// GetPostDetailPaginated returns an enriched post view with paginated likes and comments.
// This is critical for celebrity posts that may have millions of likes/comments —
// we only load a bounded window (O(likesSize + commentsSize)) instead of everything.
//
// Time:  O(likesSize + commentsSize) for the paginated retrieval
// Space: O(likesSize + commentsSize) — bounded, not proportional to total engagement
func (s *PostService) GetPostDetailPaginated(postID string, likesPage, likesSize, commentsPage, commentsSize int) (*domain.PostDetail, error) {
	post, err := s.postRepo.GetByID(postID)
	if err != nil {
		return nil, err
	}

	// Get paginated likes — only fetch a bounded window
	likes, totalLikes := s.likeRepo.GetLikesPaginated(postID, likesPage, likesSize)
	likedBy := make([]domain.UserSummary, 0, len(likes))
	for _, like := range likes {
		if user, err := s.userRepo.GetByID(like.UserID); err == nil {
			likedBy = append(likedBy, domain.UserSummary{
				ID:            user.ID,
				Name:          user.Name,
				ProfilePicURL: user.ProfilePicURL,
			})
		}
	}

	// Get paginated comments — only fetch a bounded window
	comments, totalComments := s.commentRepo.GetByPostIDPaginated(postID, commentsPage, commentsSize)
	commentDetails := make([]domain.CommentDetail, 0, len(comments))
	for _, c := range comments {
		cd := domain.CommentDetail{
			ID:        c.ID,
			Text:      c.Text,
			UserID:    c.UserID,
			CreatedAt: c.CreatedAt,
		}
		if user, err := s.userRepo.GetByID(c.UserID); err == nil {
			cd.UserName = user.Name
			cd.ProfilePicURL = user.ProfilePicURL
		}
		commentDetails = append(commentDetails, cd)
	}

	return &domain.PostDetail{
		Post:            *post,
		LikesCount:      totalLikes,
		CommentsCount:   totalComments,
		LikedBy:         likedBy,
		Comments:        commentDetails,
		HasMoreLikes:    (likesPage+1)*likesSize < totalLikes,
		HasMoreComments: (commentsPage+1)*commentsSize < totalComments,
	}, nil
}

func (s *PostService) LikePost(postID, userID string) error {
	if _, err := s.postRepo.GetByID(postID); err != nil {
		return err
	}
	if _, err := s.userRepo.GetByID(userID); err != nil {
		return err
	}
	return s.likeRepo.Like(postID, userID)
}

func (s *PostService) UnlikePost(postID, userID string) error {
	return s.likeRepo.Unlike(postID, userID)
}

func (s *PostService) CommentOnPost(postID, userID, text string) (*domain.Comment, error) {
	if _, err := s.postRepo.GetByID(postID); err != nil {
		return nil, err
	}
	if _, err := s.userRepo.GetByID(userID); err != nil {
		return nil, err
	}
	comment := &domain.Comment{
		ID:        uuid.New().String(),
		PostID:    postID,
		UserID:    userID,
		Text:      text,
		CreatedAt: time.Now(),
	}
	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}
	return comment, nil
}

