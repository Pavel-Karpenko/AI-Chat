package llm

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

var AnthropicModels = []string{
	"claude-sonnet-4-6",
	"claude-opus-4-6",
	"claude-haiku-4-5-20251001",
}

// SupportedModels — полный список (заполняется в main после инициализации)
var SupportedModels []string

type Client struct {
	client anthropic.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		client: anthropic.NewClient(option.WithAPIKey(apiKey)),
	}
}

// Stream sends messages to Claude and calls onDelta for each text chunk.
// Returns total output tokens used.
func (c *Client) Stream(ctx context.Context, model, systemPrompt string, history []anthropic.MessageParam, onDelta func(string)) (int, error) {
	_, tokens, err := c.StreamWithTools(ctx, model, systemPrompt, history, nil, onDelta, nil)
	return tokens, err
}

// StreamWithTools is like Stream but supports tool_use.
// onToolUse is called when the LLM wants to invoke a tool.
// Returns (stopReason, outputTokens, error).
func (c *Client) StreamWithTools(
	ctx context.Context,
	model, systemPrompt string,
	history []anthropic.MessageParam,
	tools []anthropic.ToolUnionParam,
	onDelta func(string),
	onToolUse func(id, name string, input []byte),
) (string, int, error) {
	if !isValidModel(model) {
		model = "claude-sonnet-4-6"
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: 4096,
		Messages:  history,
	}
	if systemPrompt != "" {
		params.System = []anthropic.TextBlockParam{{Text: systemPrompt}}
	}
	if len(tools) > 0 {
		params.Tools = tools
	}

	stream := c.client.Messages.NewStreaming(ctx, params)
	var outputTokens int
	var stopReason string

	// Track tool_use blocks being assembled
	type toolBlock struct {
		id    string
		name  string
		input []byte
	}
	toolBlocks := map[int]*toolBlock{}

	for stream.Next() {
		ev := stream.Current()
		switch ev.Type {
		case "content_block_start":
			cb := ev.AsContentBlockStart()
			if cb.ContentBlock.Type == "tool_use" {
				toolBlocks[int(cb.Index)] = &toolBlock{
					id:   cb.ContentBlock.ID,
					name: cb.ContentBlock.Name,
				}
			}
		case "content_block_delta":
			delta := ev.AsContentBlockDelta()
			idx := int(delta.Index)
			if tb, ok := toolBlocks[idx]; ok {
				// Accumulate tool input JSON
				if d := delta.Delta.AsInputJSONDelta(); d.PartialJSON != "" {
					tb.input = append(tb.input, []byte(d.PartialJSON)...)
				}
			} else {
				if textDelta := delta.Delta.AsTextDelta(); textDelta.Text != "" {
					if onDelta != nil {
						onDelta(textDelta.Text)
					}
				}
			}
		case "message_delta":
			msgDelta := ev.AsMessageDelta()
			outputTokens = int(msgDelta.Usage.OutputTokens)
			stopReason = string(msgDelta.Delta.StopReason)
		case "content_block_stop":
			idx := int(ev.AsContentBlockStop().Index)
			if tb, ok := toolBlocks[idx]; ok {
				if onToolUse != nil && tb.id != "" {
					onToolUse(tb.id, tb.name, tb.input)
				}
				delete(toolBlocks, idx)
			}
		}
	}
	if err := stream.Err(); err != nil {
		return "", 0, fmt.Errorf("anthropic stream: %w", err)
	}
	return stopReason, outputTokens, nil
}

func isValidModel(model string) bool {
	for _, m := range AnthropicModels {
		if m == model {
			return true
		}
	}
	return false
}
