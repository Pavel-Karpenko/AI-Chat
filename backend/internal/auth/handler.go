package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cto/ai-chat/internal/user"
)

type Handler struct {
	svc     *Service
	userRepo *user.Repository
}

func NewHandler(svc *Service, userRepo *user.Repository) *Handler {
	return &Handler{svc: svc, userRepo: userRepo}
}

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" || req.Password == "" {
		jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}
	hash, err := h.svc.HashPassword(req.Password)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	u, err := h.userRepo.Create(r.Context(), req.Email, hash)
	if err != nil {
		jsonError(w, "email already registered", http.StatusConflict)
		return
	}
	resp, err := h.issueTokens(r, u.ID)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	jsonOK(w, resp, http.StatusCreated)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}
	u, err := h.userRepo.GetByEmail(r.Context(), req.Email)
	if err != nil {
		jsonError(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	if err := h.svc.CheckPassword(u.PasswordHash, req.Password); err != nil {
		jsonError(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	resp, err := h.issueTokens(r, u.ID)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	jsonOK(w, resp, http.StatusOK)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.RefreshToken == "" {
		jsonError(w, "invalid request", http.StatusBadRequest)
		return
	}
	claims, err := h.svc.ValidateRefreshToken(body.RefreshToken)
	if err != nil {
		jsonError(w, "invalid token", http.StatusUnauthorized)
		return
	}
	if err := h.svc.VerifyRefreshToken(r.Context(), claims.UserID, body.RefreshToken); err != nil {
		jsonError(w, "invalid token", http.StatusUnauthorized)
		return
	}
	// Rotate
	if err := h.svc.RevokeRefreshToken(r.Context(), claims.UserID); err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	resp, err := h.issueTokens(r, claims.UserID)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	jsonOK(w, resp, http.StatusOK)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = h.svc.RevokeRefreshToken(r.Context(), userID)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) issueTokens(r *http.Request, userID string) (*tokenResp, error) {
	access, err := h.svc.SignAccessToken(userID)
	if err != nil {
		return nil, err
	}
	refresh, err := h.svc.SignRefreshToken(userID)
	if err != nil {
		return nil, err
	}
	if err := h.svc.StoreRefreshToken(r.Context(), userID, refresh); err != nil {
		return nil, err
	}
	return &tokenResp{AccessToken: access, RefreshToken: refresh}, nil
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

var _ = errors.New // keep import
