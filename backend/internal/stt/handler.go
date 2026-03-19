package stt

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type Handler struct {
	client *Client
}

func NewHandler(client *Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) Recognize(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")

	// Определяем формат по Content-Type запроса
	ct := r.Header.Get("Content-Type")
	format := "oggopus" // по умолчанию: OGG/WebM Opus
	if strings.Contains(ct, "lpcm") || strings.Contains(ct, "pcm") {
		format = "lpcm"
	}

	text, err := h.client.Recognize(r.Body, lang, format)
	if err != nil {
		log.Printf("stt error (format=%s lang=%s ct=%s): %v", format, lang, ct, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"text": text})
}
