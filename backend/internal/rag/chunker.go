package rag

import "strings"

const (
	chunkSize    = 400 // words per chunk
	chunkOverlap = 50  // words overlap between chunks
)

// ChunkText splits text into overlapping word-based chunks.
func ChunkText(text string) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	var chunks []string
	step := chunkSize - chunkOverlap
	if step <= 0 {
		step = chunkSize
	}

	for start := 0; start < len(words); start += step {
		end := start + chunkSize
		if end > len(words) {
			end = len(words)
		}
		chunk := strings.Join(words[start:end], " ")
		if strings.TrimSpace(chunk) != "" {
			chunks = append(chunks, chunk)
		}
		if end == len(words) {
			break
		}
	}
	return chunks
}
