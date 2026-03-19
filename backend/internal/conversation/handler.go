package conversation

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cto/ai-chat/internal/auth"
	"github.com/cto/ai-chat/internal/message"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	repo    *Repository
	msgRepo *message.Repository
}

func NewHandler(repo *Repository, msgRepo *message.Repository) *Handler {
	return &Handler{repo: repo, msgRepo: msgRepo}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	convs, err := h.repo.List(r.Context(), userID, limit, offset)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	if convs == nil {
		convs = []Conversation{}
	}
	jsonOK(w, convs, http.StatusOK)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	var req struct {
		AgentID *string `json:"agent_id"`
		Title   string  `json:"title"`
		Model   string  `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if req.Title == "" {
		req.Title = "New Chat"
	}
	if req.Model == "" {
		req.Model = "ollama/llama3.2:3b"
	}
	c, err := h.repo.Create(r.Context(), userID, req.AgentID, req.Title, req.Model)
	if err != nil && req.AgentID != nil {
		// FK violation (deleted agent) — retry without agent
		c, err = h.repo.Create(r.Context(), userID, nil, req.Title, req.Model)
	}
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	jsonOK(w, c, http.StatusCreated)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")
	c, err := h.repo.GetByID(r.Context(), id, userID)
	if err != nil {
		jsonError(w, "not found", http.StatusNotFound)
		return
	}
	jsonOK(w, c, http.StatusOK)
}

func (h *Handler) UpdateTitle(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}
	c, err := h.repo.UpdateTitle(r.Context(), id, userID, req.Title)
	if err != nil {
		jsonError(w, "not found", http.StatusNotFound)
		return
	}
	jsonOK(w, c, http.StatusOK)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")
	if err := h.repo.Delete(r.Context(), id, userID); err != nil {
		jsonError(w, "not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	userID, _ := auth.UserIDFromContext(r.Context())
	id := chi.URLParam(r, "id")
	// Verify ownership
	if _, err := h.repo.GetByID(r.Context(), id, userID); err != nil {
		jsonError(w, "not found", http.StatusNotFound)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	msgs, err := h.msgRepo.List(r.Context(), id, limit, offset)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	if msgs == nil {
		msgs = []message.Message{}
	}
	jsonOK(w, msgs, http.StatusOK)
}

func jsonOK(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
