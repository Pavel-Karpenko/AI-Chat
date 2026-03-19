package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"

	"github.com/cto/ai-chat/internal/auth"
	pdfpkg "github.com/cto/ai-chat/internal/pdf"
)

type Handler struct {
	db       *pgxpool.Pool
	embedder *Embedder
}

func NewHandler(db *pgxpool.Pool, embedder *Embedder) *Handler {
	return &Handler{db: db, embedder: embedder}
}

type Document struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	TotalChunks int       `json:"total_chunks"`
	CreatedAt   time.Time `json:"created_at"`
}

// Upload handles POST /api/v1/documents (multipart: file + title).
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseMultipartForm(64 << 20); err != nil { // 64 MB
		jsonError(w, "failed to parse form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	if title == "" {
		title = "Document"
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		jsonError(w, "file required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read PDF bytes
	pdfBytes, err := io.ReadAll(file)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Extract text from PDF bytes
	text, err := pdfpkg.ExtractTextFromBytes(pdfBytes)
	if err != nil {
		log.Printf("pdf extract error: %v", err)
		jsonError(w, "failed to extract PDF text", http.StatusUnprocessableEntity)
		return
	}

	// Chunk text
	chunks := ChunkText(text)
	if len(chunks) == 0 {
		jsonError(w, "no text found in PDF", http.StatusUnprocessableEntity)
		return
	}

	// Create document record
	var docID string
	if err := h.db.QueryRow(r.Context(),
		`INSERT INTO documents (user_id, title, total_chunks) VALUES ($1, $2, $3) RETURNING id`,
		userID, title, len(chunks),
	).Scan(&docID); err != nil {
		log.Printf("create document: %v", err)
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Embed and store chunks in background
	go func() {
		ctx := context.Background()
		stored := 0
		for i, chunk := range chunks {
			vec, err := h.embedder.Embed(ctx, chunk)
			if err != nil {
				log.Printf("embed chunk %d: %v", i, err)
				continue
			}
			_, err = h.db.Exec(ctx,
				`INSERT INTO document_chunks (document_id, user_id, chunk_index, content, embedding)
				 VALUES ($1, $2, $3, $4, $5)`,
				docID, userID, i, chunk, pgvector.NewVector(vec),
			)
			if err != nil {
				log.Printf("store chunk %d: %v", i, err)
				continue
			}
			stored++
		}
		// Update actual stored count
		_, _ = h.db.Exec(ctx, `UPDATE documents SET total_chunks = $1 WHERE id = $2`, stored, docID)
		log.Printf("rag: document %s indexed %d/%d chunks", docID, stored, len(chunks))
	}()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":           docID,
		"title":        title,
		"total_chunks": len(chunks),
		"status":       "indexing",
	})
}

// List handles GET /api/v1/documents.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := h.db.Query(r.Context(),
		`SELECT id, title, total_chunks, created_at FROM documents WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		jsonError(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.ID, &d.Title, &d.TotalChunks, &d.CreatedAt); err != nil {
			continue
		}
		docs = append(docs, d)
	}
	if docs == nil {
		docs = []Document{}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(docs)
}

// Delete handles DELETE /api/v1/documents/{id}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		jsonError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	docID := chi.URLParam(r, "id")
	tag, err := h.db.Exec(r.Context(),
		`DELETE FROM documents WHERE id = $1 AND user_id = $2`, docID, userID,
	)
	if err != nil || tag.RowsAffected() == 0 {
		jsonError(w, "not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func jsonError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprintf("%s", msg)})
}
