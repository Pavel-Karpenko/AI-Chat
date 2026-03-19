package fetchpage

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var (
	reScriptStyle = regexp.MustCompile(`(?si)<(script|style)[^>]*>.*?</(script|style)>`)
	reTags        = regexp.MustCompile(`<[^>]+>`)
	reSpaces      = regexp.MustCompile(`[ \t]+`)
	reNewlines    = regexp.MustCompile(`\n{3,}`)
	reTitle       = regexp.MustCompile(`(?si)<title[^>]*>(.*?)</title>`)

	httpClient = &http.Client{Timeout: 10 * time.Second}
)

type Result struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

func Handler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "url required", http.StatusBadRequest)
		return
	}
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		http.Error(w, "url must start with http:// or https://", http.StatusBadRequest)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, url, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid url: %v", err), http.StatusBadRequest)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; AI-Chat/1.0)")

	resp, err := httpClient.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("fetch error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024)) // max 512KB
	if err != nil {
		http.Error(w, "read error", http.StatusBadGateway)
		return
	}

	html := string(body)

	// Extract title
	title := ""
	if m := reTitle.FindStringSubmatch(html); len(m) > 1 {
		title = strings.TrimSpace(reTags.ReplaceAllString(m[1], ""))
	}

	// Strip script/style blocks, then all tags
	text := reScriptStyle.ReplaceAllString(html, " ")
	text = reTags.ReplaceAllString(text, " ")
	text = reSpaces.ReplaceAllString(text, " ")

	// Normalize newlines and trim
	lines := strings.Split(text, "\n")
	var cleaned []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			cleaned = append(cleaned, l)
		}
	}
	text = strings.Join(cleaned, "\n")
	text = reNewlines.ReplaceAllString(text, "\n\n")

	// Truncate to 4000 chars
	runes := []rune(text)
	if len(runes) > 4000 {
		text = string(runes[:4000]) + "…"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Result{Title: title, Text: text})
}
