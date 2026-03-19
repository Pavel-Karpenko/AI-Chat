package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type Chunk struct {
	Content    string
	ChunkIndex int
}

type Retriever struct {
	db       *pgxpool.Pool
	embedder *Embedder
}

func NewRetriever(db *pgxpool.Pool, embedder *Embedder) *Retriever {
	return &Retriever{db: db, embedder: embedder}
}

// Search finds the top-k most relevant chunks for the query, scoped to the user.
func (r *Retriever) Search(ctx context.Context, userID, query string, k int) ([]Chunk, error) {
	vec, err := r.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	rows, err := r.db.Query(ctx, `
		SELECT content, chunk_index
		FROM document_chunks
		WHERE user_id = $1 AND embedding IS NOT NULL
		ORDER BY embedding <=> $2
		LIMIT $3
	`, userID, pgvector.NewVector(vec), k)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}
	defer rows.Close()

	var chunks []Chunk
	for rows.Next() {
		var c Chunk
		if err := rows.Scan(&c.Content, &c.ChunkIndex); err != nil {
			return nil, err
		}
		chunks = append(chunks, c)
	}
	return chunks, nil
}

// SearchContent satisfies the chat.RAGRetriever interface.
func (r *Retriever) SearchContent(ctx context.Context, userID, query string, k int) ([]string, error) {
	chunks, err := r.Search(ctx, userID, query, k)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(chunks))
	for i, c := range chunks {
		out[i] = c.Content
	}
	return out, nil
}

// FormatContext formats chunks into a system prompt injection.
func FormatContext(chunks []Chunk) string {
	if len(chunks) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("Используй следующие фрагменты документов как контекст для ответа:\n\n")
	for i, c := range chunks {
		fmt.Fprintf(&sb, "--- Фрагмент %d ---\n%s\n\n", i+1, c.Content)
	}
	sb.WriteString("---\n\n")
	return sb.String()
}
