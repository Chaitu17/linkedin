package handler

import (
	"encoding/json"
	"linkedin/internal/service"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler(postService *service.PostService) *PostHandler {
	return &PostHandler{postService: postService}
}

func (h *PostHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.CreatePost)
	r.Get("/{id}", h.GetPost)
	r.Post("/{id}/like", h.LikePost)
	r.Delete("/{id}/like", h.UnlikePost)
	r.Post("/{id}/comments", h.CommentOnPost)
	return r
}

type createPostRequest struct {
	AuthorID string `json:"author_id"`
	Text     string `json:"text"`
	ImageURL string `json:"image_url"`
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var req createPostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AuthorID == "" || req.Text == "" {
		writeError(w, http.StatusBadRequest, "author_id and text are required")
		return
	}
	post, err := h.postService.CreatePost(req.AuthorID, req.Text, req.ImageURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, post)
}

func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Pagination params for likes and comments (handles celebrity-scale posts)
	likesPage, _ := strconv.Atoi(r.URL.Query().Get("likes_page"))
	likesSize, _ := strconv.Atoi(r.URL.Query().Get("likes_size"))
	commentsPage, _ := strconv.Atoi(r.URL.Query().Get("comments_page"))
	commentsSize, _ := strconv.Atoi(r.URL.Query().Get("comments_size"))

	if likesSize <= 0 {
		likesSize = 10
	}
	if commentsSize <= 0 {
		commentsSize = 20
	}

	detail, err := h.postService.GetPostDetailPaginated(id, likesPage, likesSize, commentsPage, commentsSize)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

type likeRequest struct {
	UserID string `json:"user_id"`
}

func (h *PostHandler) LikePost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	var req likeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.UserID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	if err := h.postService.LikePost(postID, req.UserID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "liked"})
}

func (h *PostHandler) UnlikePost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	var req likeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.postService.UnlikePost(postID, req.UserID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "unliked"})
}

type commentRequest struct {
	UserID string `json:"user_id"`
	Text   string `json:"text"`
}

func (h *PostHandler) CommentOnPost(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "id")
	var req commentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.UserID == "" || req.Text == "" {
		writeError(w, http.StatusBadRequest, "user_id and text are required")
		return
	}
	comment, err := h.postService.CommentOnPost(postID, req.UserID, req.Text)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, comment)
}

