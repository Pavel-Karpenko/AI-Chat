package chat

import (
	"log"
	"net/http"

	"github.com/cto/ai-chat/internal/auth"
	"github.com/cto/ai-chat/internal/conversation"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // restrict in production
	},
}

type Handler struct {
	hub       *Hub
	processor *Processor
	convRepo  *conversation.Repository
	authSvc   *auth.Service
}

func NewHandler(hub *Hub, processor *Processor, convRepo *conversation.Repository, authSvc *auth.Service) *Handler {
	return &Handler{
		hub:       hub,
		processor: processor,
		convRepo:  convRepo,
		authSvc:   authSvc,
	}
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	conversationID := chi.URLParam(r, "conversationID")

	// Auth via query param (WS upgrade doesn't support custom headers in browsers)
	tokenStr := r.URL.Query().Get("token")
	if tokenStr == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	claims, err := h.authSvc.ValidateAccessToken(tokenStr)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	userID := claims.UserID

	// Verify conversation ownership
	if _, err := h.convRepo.GetByID(r.Context(), conversationID, userID); err != nil {
		log.Printf("ws: conversation %s not found for user %s: %v", conversationID, userID, err)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		hub:            h.hub,
		conn:           conn,
		send:           make(chan []byte, 256),
		userID:         userID,
		conversationID: conversationID,
	}
	h.hub.register <- client

	go client.writePump()
	client.readPump(h.processor)
}
