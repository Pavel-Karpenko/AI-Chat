package chat

import (
	"context"
	"log"

	"github.com/cto/ai-chat/internal/multiagent"
)

// MultiAgentRunner is the interface stream.go uses to delegate to the Python microservice.
type MultiAgentRunner interface {
	Run(ctx context.Context, message, model string, onChunk func(multiagent.Chunk)) error
}

func (p *Processor) processMultiAgent(c *Client, ctx context.Context, payload messagePayload, model string) {
	c.sendFrame("stream_start", map[string]string{"message_id": ""})

	err := p.maRunner.Run(ctx, payload.Content, model, func(chunk multiagent.Chunk) {
		if chunk.Finished {
			return
		}
		if chunk.AgentName != "" && chunk.Delta != "" {
			c.sendFrame("agent_message", map[string]any{
				"agent_name": chunk.AgentName,
				"delta":      chunk.Delta,
			})
		}
	})

	if err != nil {
		log.Printf("multiagent run: %v", err)
		c.sendFrame("error", map[string]string{"code": "multiagent_error", "message": err.Error()})
		return
	}

	c.sendFrame("stream_end", map[string]any{
		"message_id":  "",
		"tokens_used": 0,
	})
}
