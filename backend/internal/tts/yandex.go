package tts

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const ttsURL = "https://tts.api.cloud.yandex.net/speech/v1/tts:synthesize"

type Client struct {
	apiKey   string
	folderID string
}

func NewClient(apiKey, folderID string) *Client {
	return &Client{apiKey: apiKey, folderID: folderID}
}

type SynthesizeParams struct {
	Text   string
	Voice  string // alena, filipp, ermil, jane, omazh, zahar
	Lang   string // ru-RU, en-US
	Speed  string // 0.1–3.0, default "1.0"
	Format string // mp3, oggopus, lpcm
}

func (c *Client) Synthesize(p SynthesizeParams) ([]byte, error) {
	if p.Voice == "" {
		p.Voice = "alena"
	}
	if p.Lang == "" {
		p.Lang = "ru-RU"
	}
	if p.Speed == "" {
		p.Speed = "1.0"
	}
	if p.Format == "" {
		p.Format = "mp3"
	}

	form := url.Values{}
	form.Set("text", p.Text)
	form.Set("voice", p.Voice)
	form.Set("lang", p.Lang)
	form.Set("speed", p.Speed)
	form.Set("format", p.Format)
	form.Set("folderId", c.folderID)

	req, err := http.NewRequest("POST", ttsURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Api-Key "+c.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("yandex tts: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var body struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return nil, fmt.Errorf("yandex tts %d: %s", resp.StatusCode, body.Message)
	}

	return io.ReadAll(resp.Body)
}
