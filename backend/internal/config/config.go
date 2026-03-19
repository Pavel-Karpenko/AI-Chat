package config

import (
	"os"
	"time"
)

type Config struct {
	Port             string
	DatabaseURL      string
	RedisURL         string
	JWTSecret        string
	JWTRefreshSecret string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration
	AnthropicAPIKey  string
	OllamaURL        string
	YandexAPIKey     string
	YandexFolderID   string
	TelegramToken    string
	OllamaEmbedModel string
	ZapierMCPURL     string
	IntentRouting    bool
	TicketsEnabled   bool
	MultiAgentURL    string
}

func Load() *Config {
	accessTTL, err := time.ParseDuration(getEnv("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		accessTTL = 15 * time.Minute
	}
	refreshTTL, err := time.ParseDuration(getEnv("JWT_REFRESH_TTL", "168h"))
	if err != nil {
		refreshTTL = 168 * time.Hour
	}
	return &Config{
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		RedisURL:         getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:        getEnv("JWT_SECRET", ""),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", ""),
		JWTAccessTTL:     accessTTL,
		JWTRefreshTTL:    refreshTTL,
		AnthropicAPIKey:  getEnv("ANTHROPIC_API_KEY", ""),
		OllamaURL:        getEnv("OLLAMA_URL", "http://localhost:11434"),
		YandexAPIKey:     getEnv("YANDEX_API_KEY", ""),
		YandexFolderID:   getEnv("YANDEX_FOLDER_ID", ""),
		TelegramToken:    getEnv("TELEGRAM_BOT_TOKEN", ""),
		OllamaEmbedModel: getEnv("OLLAMA_EMBED_MODEL", "nomic-embed-text"),
		ZapierMCPURL:     getEnv("ZAPIER_MCP_URL", "mock"),
		IntentRouting:    getEnv("INTENT_ROUTING", "false") == "true",
		TicketsEnabled:   getEnv("TICKETS_ENABLED", "true") == "true",
		MultiAgentURL:    getEnv("MULTIAGENT_URL", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
