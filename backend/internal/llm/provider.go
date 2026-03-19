package llm

import (
	"context"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/cto/ai-chat/internal/tools"
)

// Router выбирает провайдера по префиксу имени модели:
//   - "ollama/..." → Ollama
//   - всё остальное → Anthropic
type Router struct {
	anthropic *Client
	ollama    *OllamaClient
}

func NewRouter(anthropicClient *Client, ollamaClient *OllamaClient) *Router {
	return &Router{anthropic: anthropicClient, ollama: ollamaClient}
}

func (r *Router) Stream(ctx context.Context, model, systemPrompt string, history []anthropic.MessageParam, onDelta func(string)) (int, error) {
	if strings.HasPrefix(model, "ollama/") {
		ollamaModel := strings.TrimPrefix(model, "ollama/")
		return r.ollama.Stream(ctx, ollamaModel, systemPrompt, history, onDelta)
	}
	return r.anthropic.Stream(ctx, model, systemPrompt, history, onDelta)
}

// StreamWithTools routes to the appropriate provider.
// toolDefs is provider-agnostic; each client converts to its native format.
func (r *Router) StreamWithTools(
	ctx context.Context,
	model, systemPrompt string,
	history []anthropic.MessageParam,
	toolDefs []tools.Definition,
	onDelta func(string),
	onToolUse func(id, name string, input []byte),
) (string, int, error) {
	if strings.HasPrefix(model, "ollama/") {
		ollamaModel := strings.TrimPrefix(model, "ollama/")
		return r.ollama.StreamWithTools(ctx, ollamaModel, systemPrompt, history, toolDefs, onDelta, onToolUse)
	}
	// Convert definitions to Anthropic ToolUnionParam
	anthropicTools := make([]anthropic.ToolUnionParam, 0, len(toolDefs))
	for _, def := range toolDefs {
		anthropicTools = append(anthropicTools, def.ToAnthropicTool())
	}
	return r.anthropic.StreamWithTools(ctx, model, systemPrompt, history, anthropicTools, onDelta, onToolUse)
}
