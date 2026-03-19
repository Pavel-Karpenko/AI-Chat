package ticket

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Ticket struct {
	ID             string     `json:"id"`
	UserID         string     `json:"user_id"`
	ConversationID string     `json:"conversation_id"`
	Status         string     `json:"status"`
	Category       string     `json:"category"`
	AgentID        *string    `json:"agent_id"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, userID, conversationID, category string, agentID *string) (*Ticket, error) {
	t := &Ticket{}
	err := r.db.QueryRow(ctx, `
		INSERT INTO tickets (user_id, conversation_id, category, agent_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, conversation_id, status, category, agent_id, created_at, updated_at
	`, userID, conversationID, category, agentID).Scan(
		&t.ID, &t.UserID, &t.ConversationID, &t.Status, &t.Category,
		&t.AgentID, &t.CreatedAt, &t.UpdatedAt,
	)
	return t, err
}

func (r *Repository) List(ctx context.Context, userID string) ([]Ticket, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, conversation_id, status, category, agent_id, created_at, updated_at
		FROM tickets WHERE user_id = $1
		ORDER BY created_at DESC LIMIT 100
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []Ticket
	for rows.Next() {
		var t Ticket
		if err := rows.Scan(&t.ID, &t.UserID, &t.ConversationID, &t.Status, &t.Category,
			&t.AgentID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, rows.Err()
}
