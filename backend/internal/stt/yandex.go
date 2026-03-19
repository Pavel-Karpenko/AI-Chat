package stt

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

const sttURL = "https://stt.api.cloud.yandex.net/speech/v1/stt:recognize"

type Client struct {
	apiKey   string
	folderID string
}

func NewClient(apiKey, folderID string) *Client {
	return &Client{apiKey: apiKey, folderID: folderID}
}

// Recognize sends raw audio bytes to Yandex SpeechKit and returns transcribed text.
// format: "oggopus" (webm/ogg+opus) or "lpcm" (raw 16-bit PCM).
func (c *Client) Recognize(audio io.Reader, lang, format string) (string, error) {
	if lang == "" {
		lang = "ru-RU"
	}
	if format == "" {
		format = "oggopus"
	}

	params := url.Values{}
	params.Set("folderId", c.folderID)
	params.Set("lang", lang)
	params.Set("format", format)
	if format == "lpcm" {
		params.Set("sampleRateHertz", "16000")
	}

	req, err := http.NewRequest("POST", sttURL+"?"+params.Encode(), audio)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Api-Key "+c.apiKey)
	req.Header.Set("Content-Type", "audio/ogg")
	log.Printf("stt request: url=%s apiKeyLen=%d folderID=%s", req.URL.String(), len(c.apiKey), c.folderID)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("yandex stt: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("yandex stt %d: %s", resp.StatusCode, string(raw))
	}

	var result struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("yandex stt decode: %w", err)
	}
	return result.Result, nil
}
