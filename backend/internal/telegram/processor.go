package telegram

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cto/ai-chat/internal/conversation"
	"github.com/cto/ai-chat/internal/llm"
	"github.com/cto/ai-chat/internal/message"
	"github.com/cto/ai-chat/internal/user"
)

const defaultModel = "ollama/llama3.2:3b"

type Processor struct {
	llm      *llm.Router
	convRepo *conversation.Repository
	msgRepo  *message.Repository
	userRepo *user.Repository
	db       *pgxpool.Pool
}

func NewProcessor(router *llm.Router, convRepo *conversation.Repository, msgRepo *message.Repository, userRepo *user.Repository, db *pgxpool.Pool) *Processor {
	return &Processor{
		llm:      router,
		convRepo: convRepo,
		msgRepo:  msgRepo,
		userRepo: userRepo,
		db:       db,
	}
}

// Process handles a Telegram message: ensure user + conversation exist, call LLM, return reply.
func (p *Processor) Process(ctx context.Context, msg *tgbotapi.Message) (string, error) {
	// 1. Ensure shadow user exists
	userID, err := p.ensureUser(ctx, msg.From)
	if err != nil {
		return "", fmt.Errorf("ensure user: %w", err)
	}

	// 2. Ensure conversation exists for this chat
	convID, err := p.ensureConversation(ctx, msg.Chat.ID, userID, msg.From)
	if err != nil {
		return "", fmt.Errorf("ensure conversation: %w", err)
	}

	// 3. Save user message
	if _, err := p.msgRepo.Create(ctx, convID, "user", msg.Text, nil); err != nil {
		return "", fmt.Errorf("save user message: %w", err)
	}

	// 4. Load history for LLM context
	history, err := p.msgRepo.ListForContext(ctx, convID, 40)
	if err != nil {
		log.Printf("telegram load history: %v", err)
	}
	params := make([]anthropic.MessageParam, 0, len(history))
	for _, m := range history {
		if m.Role == "user" {
			params = append(params, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Content)))
		} else {
			params = append(params, anthropic.NewAssistantMessage(anthropic.NewTextBlock(m.Content)))
		}
	}

	// 5. Stream LLM (collect full response — Telegram doesn't support streaming)
	var sb strings.Builder
	tokens, err := p.llm.Stream(ctx, defaultModel, "", params, func(delta string) {
		sb.WriteString(delta)
	})
	if err != nil {
		return "", fmt.Errorf("llm stream: %w", err)
	}
	reply := sb.String()

	// 6. Save assistant message
	if _, err := p.msgRepo.Create(ctx, convID, "assistant", reply, &tokens); err != nil {
		log.Printf("telegram save assistant message: %v", err)
	}
	_ = p.convRepo.TouchUpdatedAt(ctx, convID)

	return reply, nil
}

// ResetConversation creates a new conversation for this chat (old one stays in DB).
func (p *Processor) ResetConversation(ctx context.Context, chatID int64) error {
	_, err := p.db.Exec(ctx,
		`DELETE FROM telegram_conversations WHERE telegram_chat_id = $1`, chatID)
	return err
}

// ensureUser finds or creates a shadow user for a Telegram user.
func (p *Processor) ensureUser(ctx context.Context, from *tgbotapi.User) (string, error) {
	if from == nil {
		return "", errors.New("no sender")
	}
	var userID string
	err := p.db.QueryRow(ctx,
		`SELECT user_id FROM telegram_users WHERE telegram_id = $1`, from.ID,
	).Scan(&userID)
	if err == nil {
		return userID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("telegram user lookup: %w", err)
	}

	// Create shadow user
	email := fmt.Sprintf("telegram:%d@bot.local", from.ID)
	randomPass, _ := randomHex(16)
	u, err := p.userRepo.Create(ctx, email, randomPass)
	if err != nil {
		// Race condition: another goroutine created it
		_ = p.db.QueryRow(ctx,
			`SELECT user_id FROM telegram_users WHERE telegram_id = $1`, from.ID,
		).Scan(&userID)
		if userID != "" {
			return userID, nil
		}
		return "", fmt.Errorf("create shadow user: %w", err)
	}

	username := from.UserName
	_, err = p.db.Exec(ctx,
		`INSERT INTO telegram_users (telegram_id, user_id, username) VALUES ($1, $2, $3)`,
		from.ID, u.ID, username,
	)
	if err != nil {
		return "", fmt.Errorf("insert telegram user: %w", err)
	}
	return u.ID, nil
}

// ensureConversation finds active conversation for chat or creates a new one.
func (p *Processor) ensureConversation(ctx context.Context, chatID int64, userID string, from *tgbotapi.User) (string, error) {
	var convID string
	err := p.db.QueryRow(ctx,
		`SELECT conversation_id FROM telegram_conversations WHERE telegram_chat_id = $1`, chatID,
	).Scan(&convID)
	if err == nil {
		return convID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("telegram conv lookup: %w", err)
	}

	// Create conversation
	name := "Telegram"
	if from != nil && from.UserName != "" {
		name = "@" + from.UserName
	}
	conv, err := p.convRepo.Create(ctx, userID, nil, name, defaultModel)
	if err != nil {
		return "", fmt.Errorf("create conversation: %w", err)
	}

	_, err = p.db.Exec(ctx,
		`INSERT INTO telegram_conversations (telegram_chat_id, conversation_id) VALUES ($1, $2)`,
		chatID, conv.ID,
	)
	if err != nil {
		return "", fmt.Errorf("insert telegram conversation: %w", err)
	}
	return conv.ID, nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
