package message

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Message struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	Role           string    `json:"role"`
	Content        string    `json:"content"`
	TokensUsed     *int      `json:"tokens_used,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, conversationID, role, content string, tokensUsed *int) (*Message, error) {
	m := &Message{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO messages (conversation_id, role, content, tokens_used)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, conversation_id, role, content, tokens_used, created_at`,
		conversationID, role, content, tokensUsed,
	).Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.TokensUsed, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("message create: %w", err)
	}
	return m, nil
}

func (r *Repository) List(ctx context.Context, conversationID string, limit, offset int) ([]Message, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, conversation_id, role, content, tokens_used, created_at
		 FROM messages WHERE conversation_id = $1
		 ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
		conversationID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("message list: %w", err)
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.TokensUsed, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}

// ListForContext loads the last N messages for LLM context building.
func (r *Repository) ListForContext(ctx context.Context, conversationID string, n int) ([]Message, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, conversation_id, role, content, tokens_used, created_at
		 FROM (
		   SELECT * FROM messages WHERE conversation_id = $1
		   ORDER BY created_at DESC LIMIT $2
		 ) sub ORDER BY created_at ASC`,
		conversationID, n,
	)
	if err != nil {
		return nil, fmt.Errorf("message list for context: %w", err)
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.TokensUsed, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}
