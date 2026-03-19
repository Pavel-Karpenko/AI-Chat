package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/cto/ai-chat/internal/tools"
)

var OllamaModels = []string{
	"ollama/llama3.2:3b",
	"ollama/llama3.1:8b",
	"ollama/mistral:7b",
	"ollama/qwen2.5:7b",
}

type OllamaClient struct {
	baseURL string
}

func NewOllamaClient(baseURL string) *OllamaClient {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	return &OllamaClient{baseURL: baseURL}
}

// --- Message types ---

type ollamaMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
}

// --- Tool definition types (OpenAI-compatible) ---

type ollamaToolFn struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type ollamaToolParam struct {
	Type     string       `json:"type"` // "function"
	Function ollamaToolFn `json:"function"`
}

// --- Tool call types (from model response) ---

type ollamaToolCallFn struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type ollamaToolCall struct {
	Function ollamaToolCallFn `json:"function"`
}

// --- Request / chunk ---

type ollamaChatRequest struct {
	Model    string            `json:"model"`
	Messages []ollamaMessage   `json:"messages"`
	Tools    []ollamaToolParam `json:"tools,omitempty"`
	Stream   bool              `json:"stream"`
}

type ollamaChunk struct {
	Message struct {
		Content   string           `json:"content"`
		ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
	} `json:"message"`
	Done       bool   `json:"done"`
	DoneReason string `json:"done_reason"`
}

// --- Public methods ---

func (c *OllamaClient) Stream(ctx context.Context, model, systemPrompt string, history []anthropic.MessageParam, onDelta func(string)) (int, error) {
	msgs := buildOllamaMessages(systemPrompt, history)
	_, tokens, err := c.doStream(ctx, model, msgs, nil, onDelta, nil)
	return tokens, err
}

// StreamWithTools supports Ollama's function calling (OpenAI-compatible format).
// onToolUse is called for each tool call in the model's final response.
// Returns (stopReason, outputTokens≈chars/4, error).
func (c *OllamaClient) StreamWithTools(
	ctx context.Context,
	model, systemPrompt string,
	history []anthropic.MessageParam,
	toolDefs []tools.Definition,
	onDelta func(string),
	onToolUse func(id, name string, input []byte),
) (string, int, error) {
	msgs := buildOllamaMessages(systemPrompt, history)

	ollamaTools := make([]ollamaToolParam, 0, len(toolDefs))
	for _, def := range toolDefs {
		ollamaTools = append(ollamaTools, ollamaToolParam{
			Type: "function",
			Function: ollamaToolFn{
				Name:        def.Name,
				Description: def.Description,
				Parameters:  def.InputSchema,
			},
		})
	}

	return c.doStream(ctx, model, msgs, ollamaTools, onDelta, onToolUse)
}

// doStream performs the actual streaming request.
func (c *OllamaClient) doStream(
	ctx context.Context,
	model string,
	msgs []ollamaMessage,
	ollamaTools []ollamaToolParam,
	onDelta func(string),
	onToolUse func(id, name string, input []byte),
) (string, int, error) {
	body, _ := json.Marshal(ollamaChatRequest{
		Model:    model,
		Messages: msgs,
		Tools:    ollamaTools,
		Stream:   true,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", 0, fmt.Errorf("ollama request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("ollama do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("ollama status %d (model=%s)", resp.StatusCode, model)
	}

	scanner := bufio.NewScanner(resp.Body)
	var totalChars int
	var stopReason string
	var pendingToolCalls []ollamaToolCall

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var chunk ollamaChunk
		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			continue
		}
		if chunk.Message.Content != "" {
			onDelta(chunk.Message.Content)
			totalChars += len(chunk.Message.Content)
		}
		// Accumulate tool calls (may arrive in final chunk)
		if len(chunk.Message.ToolCalls) > 0 {
			pendingToolCalls = append(pendingToolCalls, chunk.Message.ToolCalls...)
		}
		if chunk.Done {
			stopReason = chunk.DoneReason
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return "", 0, err
	}

	// Dispatch tool calls
	if onToolUse != nil {
		for i, tc := range pendingToolCalls {
			id := fmt.Sprintf("otc-%d", i)
			args := []byte(tc.Function.Arguments)
			if len(args) == 0 {
				args = []byte("{}")
			}
			onToolUse(id, tc.Function.Name, args)
		}
	}

	// Normalize stop reason to Anthropic convention
	if stopReason == "tool_calls" || len(pendingToolCalls) > 0 {
		stopReason = "tool_use"
	} else {
		stopReason = "end_turn"
	}

	return stopReason, totalChars / 4, nil
}

// buildOllamaMessages converts Anthropic-format history to Ollama message format,
// including tool_use (assistant with tool_calls) and tool_result (role: "tool") blocks.
func buildOllamaMessages(systemPrompt string, params []anthropic.MessageParam) []ollamaMessage {
	msgs := make([]ollamaMessage, 0, len(params)+1)
	if systemPrompt != "" {
		msgs = append(msgs, ollamaMessage{Role: "system", Content: systemPrompt})
	}

	type blockHint struct {
		Type string `json:"type"`
	}

	for _, p := range params {
		data, err := json.Marshal(p.Content)
		if err != nil {
			msgs = append(msgs, ollamaMessage{Role: string(p.Role), Content: extractText(p)})
			continue
		}
		var rawBlocks []json.RawMessage
		if err := json.Unmarshal(data, &rawBlocks); err != nil {
			msgs = append(msgs, ollamaMessage{Role: string(p.Role), Content: extractText(p)})
			continue
		}

		var hasToolUse, hasToolResult bool
		for _, b := range rawBlocks {
			var bh blockHint
			json.Unmarshal(b, &bh) //nolint:errcheck
			switch bh.Type {
			case "tool_use":
				hasToolUse = true
			case "tool_result":
				hasToolResult = true
			}
		}

		switch {
		case hasToolUse:
			// Ollama: assistant message with tool_calls array
			var toolCalls []ollamaToolCall
			var textContent string
			for _, b := range rawBlocks {
				var bh blockHint
				json.Unmarshal(b, &bh) //nolint:errcheck
				switch bh.Type {
				case "text":
					var tb struct {
						Text string `json:"text"`
					}
					json.Unmarshal(b, &tb) //nolint:errcheck
					textContent += tb.Text
				case "tool_use":
					var tu struct {
						Name  string          `json:"name"`
						Input json.RawMessage `json:"input"`
					}
					json.Unmarshal(b, &tu) //nolint:errcheck
					toolCalls = append(toolCalls, ollamaToolCall{
						Function: ollamaToolCallFn{Name: tu.Name, Arguments: tu.Input},
					})
				}
			}
			msgs = append(msgs, ollamaMessage{
				Role:      "assistant",
				Content:   textContent,
				ToolCalls: toolCalls,
			})

		case hasToolResult:
			// Ollama: each tool_result → a separate "tool" role message
			for _, b := range rawBlocks {
				var bh blockHint
				json.Unmarshal(b, &bh) //nolint:errcheck
				if bh.Type != "tool_result" {
					continue
				}
				var tr struct {
					Content []struct {
						Type string `json:"type"`
						Text string `json:"text"`
					} `json:"content"`
				}
				json.Unmarshal(b, &tr) //nolint:errcheck
				var content string
				for _, c := range tr.Content {
					if c.Type == "text" {
						content += c.Text
					}
				}
				msgs = append(msgs, ollamaMessage{Role: "tool", Content: content})
			}

		default:
			// Regular user / assistant message
			role := "user"
			if p.Role == "assistant" {
				role = "assistant"
			}
			msgs = append(msgs, ollamaMessage{Role: role, Content: extractText(p)})
		}
	}

	return msgs
}

// extractText вытаскивает текст из anthropic.MessageParam
func extractText(m anthropic.MessageParam) string {
	var parts []string
	for _, block := range m.Content {
		data, err := json.Marshal(block)
		if err != nil {
			continue
		}
		var b struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(data, &b); err == nil && b.Text != "" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "")
}
