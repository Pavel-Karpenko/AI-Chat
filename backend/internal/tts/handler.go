package tts

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Handler struct {
	client *Client
}

func NewHandler(client *Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) Synthesize(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text  string `json:"text"`
		Voice string `json:"voice"`
		Lang  string `json:"lang"`
		Speed string `json:"speed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Text == "" {
		http.Error(w, `{"error":"text required"}`, http.StatusBadRequest)
		return
	}
	// Ограничение: Yandex TTS принимает не более 5000 символов
	text := req.Text
	if len([]rune(text)) > 4999 {
		runes := []rune(text)
		text = string(runes[:4999])
	}

	audio, err := h.client.Synthesize(SynthesizeParams{
		Text:  text,
		Voice: req.Voice,
		Lang:  req.Lang,
		Speed: req.Speed,
	})
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(audio)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(audio)
}
