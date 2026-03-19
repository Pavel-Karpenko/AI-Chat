package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Agent struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	SystemPrompt string    `json:"system_prompt"`
	Model        string    `json:"model"`
	IsDefault    bool      `json:"is_default"`
	ToolsEnabled []string  `json:"tools_enabled"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, userID, name, description, systemPrompt, model string, toolsEnabled []string) (*Agent, error) {
	if toolsEnabled == nil {
		toolsEnabled = []string{}
	}
	a := &Agent{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO agents (user_id, name, description, system_prompt, model, tools_enabled)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, user_id, name, description, system_prompt, model, is_default, tools_enabled, created_at, updated_at`,
		userID, name, description, systemPrompt, model, toolsEnabled,
	).Scan(&a.ID, &a.UserID, &a.Name, &a.Description, &a.SystemPrompt, &a.Model, &a.IsDefault, &a.ToolsEnabled, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("agent create: %w", err)
	}
	if a.ToolsEnabled == nil {
		a.ToolsEnabled = []string{}
	}
	return a, nil
}

func (r *Repository) List(ctx context.Context, userID string) ([]Agent, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, description, system_prompt, model, is_default, tools_enabled, created_at, updated_at
		 FROM agents WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("agent list: %w", err)
	}
	defer rows.Close()

	var agents []Agent
	for rows.Next() {
		var a Agent
		if err := rows.Scan(&a.ID, &a.UserID, &a.Name, &a.Description, &a.SystemPrompt, &a.Model, &a.IsDefault, &a.ToolsEnabled, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		if a.ToolsEnabled == nil {
			a.ToolsEnabled = []string{}
		}
		agents = append(agents, a)
	}
	return agents, nil
}

func (r *Repository) GetByID(ctx context.Context, id, userID string) (*Agent, error) {
	a := &Agent{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, description, system_prompt, model, is_default, tools_enabled, created_at, updated_at
		 FROM agents WHERE id = $1 AND user_id = $2`,
		id, userID,
	).Scan(&a.ID, &a.UserID, &a.Name, &a.Description, &a.SystemPrompt, &a.Model, &a.IsDefault, &a.ToolsEnabled, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("agent get: %w", err)
	}
	if a.ToolsEnabled == nil {
		a.ToolsEnabled = []string{}
	}
	return a, nil
}

func (r *Repository) Update(ctx context.Context, id, userID, name, description, systemPrompt, model string, isDefault bool, toolsEnabled []string) (*Agent, error) {
	if toolsEnabled == nil {
		toolsEnabled = []string{}
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if isDefault {
		_, err = tx.Exec(ctx,
			`UPDATE agents SET is_default = FALSE WHERE user_id = $1 AND id != $2`,
			userID, id,
		)
		if err != nil {
			return nil, fmt.Errorf("unset defaults: %w", err)
		}
	}

	a := &Agent{}
	err = tx.QueryRow(ctx,
		`UPDATE agents SET name=$1, description=$2, system_prompt=$3, model=$4, is_default=$5, tools_enabled=$6, updated_at=NOW()
		 WHERE id=$7 AND user_id=$8
		 RETURNING id, user_id, name, description, system_prompt, model, is_default, tools_enabled, created_at, updated_at`,
		name, description, systemPrompt, model, isDefault, toolsEnabled, id, userID,
	).Scan(&a.ID, &a.UserID, &a.Name, &a.Description, &a.SystemPrompt, &a.Model, &a.IsDefault, &a.ToolsEnabled, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("agent update: %w", err)
	}
	if a.ToolsEnabled == nil {
		a.ToolsEnabled = []string{}
	}

	return a, tx.Commit(ctx)
}

func (r *Repository) Delete(ctx context.Context, id, userID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM agents WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return fmt.Errorf("agent delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}
