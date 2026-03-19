package conversation

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Conversation struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	AgentID   *string   `json:"agent_id"`
	Title     string    `json:"title"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, userID string, agentID *string, title, model string) (*Conversation, error) {
	c := &Conversation{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO conversations (user_id, agent_id, title, model)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, agent_id, title, model, created_at, updated_at`,
		userID, agentID, title, model,
	).Scan(&c.ID, &c.UserID, &c.AgentID, &c.Title, &c.Model, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("conversation create: %w", err)
	}
	return c, nil
}

func (r *Repository) List(ctx context.Context, userID string, limit, offset int) ([]Conversation, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, agent_id, title, model, created_at, updated_at
		 FROM conversations WHERE user_id = $1
		 ORDER BY updated_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("conversation list: %w", err)
	}
	defer rows.Close()

	var convs []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.UserID, &c.AgentID, &c.Title, &c.Model, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		convs = append(convs, c)
	}
	return convs, nil
}

func (r *Repository) GetByID(ctx context.Context, id, userID string) (*Conversation, error) {
	c := &Conversation{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, agent_id, title, model, created_at, updated_at
		 FROM conversations WHERE id = $1 AND user_id = $2`,
		id, userID,
	).Scan(&c.ID, &c.UserID, &c.AgentID, &c.Title, &c.Model, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("conversation get: %w", err)
	}
	return c, nil
}

func (r *Repository) UpdateTitle(ctx context.Context, id, userID, title string) (*Conversation, error) {
	c := &Conversation{}
	err := r.db.QueryRow(ctx,
		`UPDATE conversations SET title=$1, updated_at=NOW()
		 WHERE id=$2 AND user_id=$3
		 RETURNING id, user_id, agent_id, title, model, created_at, updated_at`,
		title, id, userID,
	).Scan(&c.ID, &c.UserID, &c.AgentID, &c.Title, &c.Model, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("conversation update: %w", err)
	}
	return c, nil
}

func (r *Repository) TouchUpdatedAt(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE conversations SET updated_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *Repository) Delete(ctx context.Context, id, userID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM conversations WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return fmt.Errorf("conversation delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}
