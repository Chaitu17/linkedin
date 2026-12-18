package handler

import (
	"encoding/json"
	"linkedin/internal/service"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ConnectionHandler struct {
	connService *service.ConnectionService
	userService *service.UserService
}

func NewConnectionHandler(connService *service.ConnectionService, userService *service.UserService) *ConnectionHandler {
	return &ConnectionHandler{connService: connService, userService: userService}
}

func (h *ConnectionHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.Connect)
	return r
}

type connectRequest struct {
	UserID1 string `json:"user_id_1"`
	UserID2 string `json:"user_id_2"`
}

func (h *ConnectionHandler) Connect(w http.ResponseWriter, r *http.Request) {
	var req connectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.UserID1 == "" || req.UserID2 == "" {
		writeError(w, http.StatusBadRequest, "both user_id_1 and user_id_2 are required")
		return
	}
	if err := h.connService.Connect(req.UserID1, req.UserID2); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "connected"})
}

// GetConnections is mounted under /users/{id}/connections
func (h *ConnectionHandler) GetConnections(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	connIDs, err := h.connService.GetConnections(userID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	// Return user summaries for connections
	type connectionResponse struct {
		Connections []interface{} `json:"connections"`
		Count       int           `json:"count"`
	}

	users := make([]interface{}, 0, len(connIDs))
	for _, cid := range connIDs {
		if u, err := h.userService.GetUser(cid); err == nil {
			users = append(users, u)
		}
	}
	writeJSON(w, http.StatusOK, connectionResponse{
		Connections: users,
		Count:       len(users),
	})
}

