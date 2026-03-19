package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/cto/ai-chat/internal/agent"
	"github.com/cto/ai-chat/internal/auth"
	"github.com/cto/ai-chat/internal/cache"
	"github.com/cto/ai-chat/internal/chat"
	"github.com/cto/ai-chat/internal/config"
	"github.com/cto/ai-chat/internal/conversation"
	dbpkg "github.com/cto/ai-chat/internal/db"
	"github.com/cto/ai-chat/internal/llm"
	"github.com/cto/ai-chat/internal/message"
	"github.com/cto/ai-chat/internal/rag"
	"github.com/cto/ai-chat/internal/stt"
	"github.com/cto/ai-chat/internal/telegram"
	"github.com/cto/ai-chat/internal/fetchpage"
	"github.com/cto/ai-chat/internal/multiagent"
	"github.com/cto/ai-chat/internal/ticket"
	"github.com/cto/ai-chat/internal/tools"
	"github.com/cto/ai-chat/internal/tts"
	"github.com/cto/ai-chat/internal/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	db, err := dbpkg.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()

	rdb, err := cache.NewClient(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer rdb.Close()

	// Repositories
	userRepo := user.NewRepository(db)
	agentRepo := agent.NewRepository(db)
	convRepo := conversation.NewRepository(db)
	msgRepo := message.NewRepository(db)

	// Services
	authSvc := auth.NewService(cfg.JWTSecret, cfg.JWTRefreshSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL, rdb)
	anthropicClient := llm.NewClient(cfg.AnthropicAPIKey)
	ollamaClient := llm.NewOllamaClient(cfg.OllamaURL)
	llmRouter := llm.NewRouter(anthropicClient, ollamaClient)
	llm.SupportedModels = append(llm.AnthropicModels, llm.OllamaModels...)

	// TTS / STT
	ttsClient := tts.NewClient(cfg.YandexAPIKey, cfg.YandexFolderID)
	ttsHandler := tts.NewHandler(ttsClient)
	sttClient := stt.NewClient(cfg.YandexAPIKey, cfg.YandexFolderID)
	sttHandler := stt.NewHandler(sttClient)

	// Handlers
	authHandler := auth.NewHandler(authSvc, userRepo)
	agentHandler := agent.NewHandler(agentRepo)
	convHandler := conversation.NewHandler(convRepo, msgRepo)
	ticketRepo := ticket.NewRepository(db)
	ticketHandler := ticket.NewHandler(ticketRepo)

	// Telegram bot (optional)
	if cfg.TelegramToken != "" {
		tgBot, err := telegram.NewBot(cfg.TelegramToken, llmRouter, convRepo, msgRepo, userRepo, db)
		if err != nil {
			log.Printf("telegram bot disabled: %v", err)
		} else {
			go tgBot.Start(ctx)
		}
	}

	// RAG
	ragEmbedder := rag.NewEmbedder(cfg.OllamaURL, cfg.OllamaEmbedModel)
	ragRetriever := rag.NewRetriever(db, ragEmbedder)
	ragHandler := rag.NewHandler(db, ragEmbedder)

	// Tools executor (Zapier MCP)
	zapierURL := cfg.ZapierMCPURL
	if zapierURL == "mock" {
		zapierURL = tools.StartMockZapierServer("9090")
	}
	if zapierURL != "" {
		log.Printf("zapier mcp: %s", zapierURL)
	}

	hub := chat.NewHub()
	go hub.Run()
	processor := chat.NewProcessor(llmRouter, msgRepo, convRepo, agentRepo)
	processor.SetRAG(ragRetriever)
	if cfg.TicketsEnabled {
		processor.SetEmbedder(ragEmbedder) // embedder for ticket classification
		processor.SetTicketCreator(&ticketAdapter{repo: ticketRepo})
		log.Printf("ticket routing enabled")
	}
	if cfg.IntentRouting {
		processor.SetIntentEmbedder(ragEmbedder) // embedder + enables agent routing
		log.Printf("intent routing enabled (embedding-based)")
	}
	if cfg.MultiAgentURL != "" {
		processor.SetMultiAgentRunner(multiagent.NewClient(cfg.MultiAgentURL))
		log.Printf("multi-agent runner: %s", cfg.MultiAgentURL)
	}
	if zapierURL != "" {
		processor.SetToolExecutor(tools.NewZapierExecutor(zapierURL))
	}
	chatHandler := chat.NewHandler(hub, processor, convRepo, authSvc)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Public routes
	r.Post("/api/v1/auth/register", authHandler.Register)
	r.Post("/api/v1/auth/login", authHandler.Login)
	r.Post("/api/v1/auth/refresh", authHandler.Refresh)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(authSvc))

		r.Post("/api/v1/auth/logout", authHandler.Logout)

		r.Get("/api/v1/models", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(llm.SupportedModels)
		})

		// Agents
		r.Get("/api/v1/agents", agentHandler.List)
		r.Post("/api/v1/agents", agentHandler.Create)
		r.Get("/api/v1/agents/{id}", agentHandler.Get)
		r.Put("/api/v1/agents/{id}", agentHandler.Update)
		r.Delete("/api/v1/agents/{id}", agentHandler.Delete)

		// Conversations
		r.Get("/api/v1/conversations", convHandler.List)
		r.Post("/api/v1/conversations", convHandler.Create)
		r.Get("/api/v1/conversations/{id}", convHandler.Get)
		r.Patch("/api/v1/conversations/{id}", convHandler.UpdateTitle)
		r.Delete("/api/v1/conversations/{id}", convHandler.Delete)
		r.Get("/api/v1/conversations/{id}/messages", convHandler.ListMessages)

		// TTS / STT
		r.Post("/api/v1/tts", ttsHandler.Synthesize)
		r.Post("/api/v1/stt", sttHandler.Recognize)

		// RAG Documents
		r.Post("/api/v1/documents", ragHandler.Upload)
		r.Get("/api/v1/documents", ragHandler.List)
		r.Delete("/api/v1/documents/{id}", ragHandler.Delete)

		// Tickets
		r.Get("/api/v1/tickets", ticketHandler.List)

		// Fetch external page for page context
		r.Get("/api/v1/fetch-page", fetchpage.Handler)

	})

	// WebSocket — auth через ?token= query param (браузер не поддерживает заголовки при WS upgrade)
	r.Get("/ws/chat/{conversationID}", chatHandler.ServeWS)

	log.Printf("server listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// ticketAdapter adapts ticket.Repository to chat.TicketCreator
type ticketAdapter struct {
	repo *ticket.Repository
}

func (a *ticketAdapter) CreateTicket(ctx context.Context, userID, conversationID, category string, agentID *string) (string, error) {
	t, err := a.repo.Create(ctx, userID, conversationID, category, agentID)
	if err != nil {
		return "", err
	}
	return t.ID, nil
}
