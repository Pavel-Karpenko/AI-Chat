package telegram

import (
	"context"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cto/ai-chat/internal/conversation"
	"github.com/cto/ai-chat/internal/llm"
	"github.com/cto/ai-chat/internal/message"
	"github.com/cto/ai-chat/internal/user"
)

type Bot struct {
	api       *tgbotapi.BotAPI
	processor *Processor
	db        *pgxpool.Pool
}

func NewBot(token string, router *llm.Router, convRepo *conversation.Repository, msgRepo *message.Repository, userRepo *user.Repository, db *pgxpool.Pool) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("telegram bot init: %w", err)
	}
	log.Printf("telegram: authorized as @%s", api.Self.UserName)
	return &Bot{
		api:       api,
		processor: NewProcessor(router, convRepo, msgRepo, userRepo, db),
		db:        db,
	}, nil
}

func (b *Bot) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			b.api.StopReceivingUpdates()
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			if update.Message == nil {
				continue
			}
			go b.handleMessage(ctx, update.Message)
		}
	}
}

func (b *Bot) handleMessage(ctx context.Context, msg *tgbotapi.Message) {
	switch msg.Command() {
	case "start":
		b.send(msg.Chat.ID, "Привет! Я AI-ассистент. Просто напиши мне сообщение.\n\n/new — начать новый чат")
		return
	case "new":
		if err := b.processor.ResetConversation(ctx, msg.Chat.ID); err != nil {
			log.Printf("telegram reset conversation: %v", err)
		}
		b.send(msg.Chat.ID, "Начат новый чат.")
		return
	}

	if msg.Text == "" {
		b.send(msg.Chat.ID, "Пока поддерживаю только текстовые сообщения.")
		return
	}

	// Показываем что печатаем
	typing := tgbotapi.NewChatAction(msg.Chat.ID, tgbotapi.ChatTyping)
	_, _ = b.api.Send(typing)

	reply, err := b.processor.Process(ctx, msg)
	if err != nil {
		log.Printf("telegram process: %v", err)
		b.send(msg.Chat.ID, "Ошибка при обработке сообщения. Попробуй ещё раз.")
		return
	}

	b.send(msg.Chat.ID, reply)
}

func (b *Bot) send(chatID int64, text string) {
	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = tgbotapi.ModeMarkdown
	if _, err := b.api.Send(m); err != nil {
		// Если Markdown не прошёл — отправить plain text
		m.ParseMode = ""
		_, _ = b.api.Send(m)
	}
}
