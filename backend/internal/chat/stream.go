package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/cto/ai-chat/internal/agent"
	"github.com/cto/ai-chat/internal/conversation"
	"github.com/cto/ai-chat/internal/llm"
	"github.com/cto/ai-chat/internal/message"
	"github.com/cto/ai-chat/internal/tools"
)

type incomingFrame struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type messagePayload struct {
	Content     string  `json:"content"`
	Model       string  `json:"model"`
	AgentID     *string `json:"agent_id"`
	PageContext string  `json:"page_context"`
}

// RAGRetriever is the interface stream.go uses for document context injection.
// Returns a slice of relevant text chunks.
type RAGRetriever interface {
	SearchContent(ctx context.Context, userID, query string, k int) ([]string, error)
}

// ToolExecutor executes tool calls on behalf of the LLM.
type ToolExecutor interface {
	ExecuteAll(ctx context.Context, calls []tools.ToolCall) []tools.ToolResult
}

// TicketCreator creates a support ticket.
type TicketCreator interface {
	CreateTicket(ctx context.Context, userID, conversationID, category string, agentID *string) (ticketID string, err error)
}

type Processor struct {
	llm            *llm.Router
	msgRepo        *message.Repository
	convRepo       *conversation.Repository
	agentRepo      *agent.Repository
	rag            RAGRetriever
	executor       ToolExecutor
	intentEmbedder IntentEmbedder // Feature 11: embedding-based agent routing
	intentRouting  bool
	ticketCreator  TicketCreator // Feature 10: ticket routing
	ticketsEnabled bool
	maRunner       MultiAgentRunner // Feature 9: multi-agent AutoGen
}

func NewProcessor(llmRouter *llm.Router, msgRepo *message.Repository, convRepo *conversation.Repository, agentRepo *agent.Repository) *Processor {
	return &Processor{
		llm:       llmRouter,
		msgRepo:   msgRepo,
		convRepo:  convRepo,
		agentRepo: agentRepo,
	}
}

func (p *Processor) SetRAG(r RAGRetriever) {
	p.rag = r
}

func (p *Processor) SetToolExecutor(e ToolExecutor) {
	p.executor = e
}

// SetEmbedder sets the embedder for ticket classification only (does not enable intent routing).
func (p *Processor) SetEmbedder(e IntentEmbedder) {
	p.intentEmbedder = e
}

// SetIntentEmbedder sets the embedder AND enables intent-based agent routing.
func (p *Processor) SetIntentEmbedder(e IntentEmbedder) {
	p.intentEmbedder = e
	p.intentRouting = true
}

func (p *Processor) SetTicketCreator(tc TicketCreator) {
	p.ticketCreator = tc
	p.ticketsEnabled = true
}

func (p *Processor) SetMultiAgentRunner(r MultiAgentRunner) {
	p.maRunner = r
}

func (p *Processor) Process(c *Client, raw []byte) {
	var frame incomingFrame
	if err := json.Unmarshal(raw, &frame); err != nil {
		c.sendFrame("error", map[string]string{"code": "bad_request", "message": "invalid JSON"})
		return
	}
	if frame.Type != "message" {
		return
	}
	var payload messagePayload
	if err := json.Unmarshal(frame.Payload, &payload); err != nil || payload.Content == "" {
		c.sendFrame("error", map[string]string{"code": "bad_request", "message": "content required"})
		return
	}

	ctx := context.Background()

	// Feature 9: dispatch to multi-agent runner if triggered by @team prefix
	if p.maRunner != nil && strings.HasPrefix(payload.Content, "@team") {
		model := payload.Model
		if model == "" {
			if conv, err := p.convRepo.GetByID(ctx, c.conversationID, c.userID); err == nil {
				model = conv.Model
			}
		}
		p.processMultiAgent(c, ctx, payload, model)
		return
	}

	// 1. Load conversation to get model
	conv, err := p.convRepo.GetByID(ctx, c.conversationID, c.userID)
	if err != nil {
		c.sendFrame("error", map[string]string{"code": "not_found", "message": "conversation not found"})
		return
	}

	model := conv.Model
	if payload.Model != "" {
		model = payload.Model
	}

	// 2. Persist user message
	userMsg, err := p.msgRepo.Create(ctx, c.conversationID, "user", payload.Content, nil)
	if err != nil {
		log.Printf("persist user message: %v", err)
		c.sendFrame("error", map[string]string{"code": "internal", "message": "failed to save message"})
		return
	}
	c.sendFrame("message_ack", map[string]any{
		"message_id": userMsg.ID,
		"created_at": userMsg.CreatedAt,
	})

	// Feature 10: classify and auto-create ticket
	if p.ticketsEnabled && p.ticketCreator != nil && p.intentEmbedder != nil {
		category, _, classErr := ClassifyByEmbedding(ctx, p.intentEmbedder, payload.Content)
		if classErr == nil && category != CategoryGeneral {
			resolvedAgentID := payload.AgentID
			if resolvedAgentID == nil {
				resolvedAgentID = conv.AgentID
			}
			if ticketID, err := p.ticketCreator.CreateTicket(ctx, c.userID, c.conversationID, string(category), resolvedAgentID); err == nil {
				c.sendFrame("ticket_created", map[string]any{
					"id":       ticketID,
					"category": category,
					"status":   "open",
				})
			}
		}
	}

	// 3a. Inject RAG context into system prompt if available
	// Skip RAG when page_context is provided — user is asking about the current page, not documents
	ragContext := ""
	if p.rag != nil && payload.PageContext == "" {
		if chunks, err := p.rag.SearchContent(ctx, c.userID, payload.Content, 5); err != nil {
			log.Printf("rag search: %v", err)
		} else if len(chunks) > 0 {
			var sb strings.Builder
			sb.WriteString("Используй следующие фрагменты документов как контекст для ответа:\n\n")
			for i, ch := range chunks {
				fmt.Fprintf(&sb, "--- Фрагмент %d ---\n%s\n\n", i+1, ch)
			}
			sb.WriteString("---\n\n")
			ragContext = sb.String()
		}
	}

	// 3a. Feature 11: intent-based agent routing via embedding similarity
	agentID := payload.AgentID
	if agentID == nil {
		agentID = conv.AgentID
	}
	if p.intentRouting && p.intentEmbedder != nil && agentID != nil {
		allAgents, err := p.agentRepo.List(ctx, c.userID)
		if err == nil && len(allAgents) > 1 {
			currentName := ""
			for _, a := range allAgents {
				if a.ID == *agentID {
					currentName = a.Name
					break
				}
			}
			best, score, _ := RouteByEmbedding(ctx, p.intentEmbedder, allAgents, payload.Content, 0.55)
			if best != nil && best.ID != *agentID {
				log.Printf("intent routing: switching from %q to %q (score=%.4f)", currentName, best.Name, score)
				c.sendFrame("agent_switch", map[string]any{
					"from":  currentName,
					"to":    best.Name,
					"score": score,
				})
				agentID = &best.ID
			} else if best != nil {
				log.Printf("intent routing: already on best agent %q (score=%.4f)", best.Name, score)
			}
		}
	}

	// 3. Resolve system prompt and tools from agent
	systemPrompt := ""
	var agentToolDefs []tools.Definition
	if agentID != nil {
		if ag, err := p.agentRepo.GetByID(ctx, *agentID, c.userID); err == nil {
			systemPrompt = ag.SystemPrompt
			if payload.Model == "" && ag.Model != "" {
				model = ag.Model
			}
			if p.executor != nil {
				for _, toolName := range ag.ToolsEnabled {
					def := tools.FindByName(toolName)
					if def != nil {
						agentToolDefs = append(agentToolDefs, *def)
					}
				}
			}
		}
	}

	// Prepend RAG context before agent system prompt
	if ragContext != "" {
		systemPrompt = ragContext + systemPrompt
	}

	// Feature 12: inject page context if provided
	if payload.PageContext != "" {
		pageSection := "Контекст текущей страницы пользователя:\n" + payload.PageContext + "\n\n"
		systemPrompt = pageSection + systemPrompt
	}

	// 4. Load conversation history for LLM context
	history, err := p.msgRepo.ListForContext(ctx, c.conversationID, 40)
	if err != nil {
		log.Printf("load history: %v", err)
	}
	params := make([]anthropic.MessageParam, 0, len(history))
	for _, m := range history {
		if m.Role == "user" {
			params = append(params, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Content)))
		} else {
			params = append(params, anthropic.NewAssistantMessage(anthropic.NewTextBlock(m.Content)))
		}
	}

	// 5. Send stream_start
	assistantMsgID := ""
	c.sendFrame("stream_start", map[string]string{"message_id": ""})

	// 6. Stream from LLM (with tool loop if tools are configured)
	var fullContent string
	var tokens int
	var lastErr error

	for {
		var iterText string
		var pendingCalls []tools.ToolCall

		streamFn := func(delta string) {
			iterText += delta
			fullContent += delta
			c.sendFrame("stream_delta", map[string]string{"delta": delta, "message_id": assistantMsgID})
		}

		var stopReason string
		if len(agentToolDefs) > 0 {
			stopReason, tokens, lastErr = p.llm.StreamWithTools(ctx, model, systemPrompt, params, agentToolDefs, streamFn, func(id, name string, input []byte) {
				pendingCalls = append(pendingCalls, tools.ToolCall{ID: id, Name: name, Input: input})
			})
		} else {
			tokens, lastErr = p.llm.Stream(ctx, model, systemPrompt, params, streamFn)
			stopReason = "end_turn"
		}

		if lastErr != nil {
			break
		}

		// If no tool_use or no executor, we're done
		if stopReason != "tool_use" || len(pendingCalls) == 0 || p.executor == nil {
			break
		}

		// Build assistant message with accumulated text + tool_use blocks
		assistantBlocks := make([]anthropic.ContentBlockParamUnion, 0, len(pendingCalls)+1)
		if iterText != "" {
			assistantBlocks = append(assistantBlocks, anthropic.NewTextBlock(iterText))
		}
		for _, tc := range pendingCalls {
			assistantBlocks = append(assistantBlocks, anthropic.NewToolUseBlock(tc.ID, json.RawMessage(tc.Input), tc.Name))
		}
		params = append(params, anthropic.NewAssistantMessage(assistantBlocks...))

		// Notify frontend about pending tool executions
		for _, tc := range pendingCalls {
			var inputPreview any
			_ = json.Unmarshal(tc.Input, &inputPreview)
			c.sendFrame("tool_executing", map[string]any{"id": tc.ID, "name": tc.Name, "input": inputPreview})
		}

		// Execute tools concurrently
		results := p.executor.ExecuteAll(ctx, pendingCalls)

		// Build tool_result user message and notify frontend
		toolResultBlocks := make([]anthropic.ContentBlockParamUnion, 0, len(results))
		for _, tr := range results {
			c.sendFrame("tool_done", map[string]any{"id": tr.ID, "ok": !tr.IsError})
			toolResultBlocks = append(toolResultBlocks, anthropic.NewToolResultBlock(tr.ID, tr.Content, tr.IsError))
		}
		params = append(params, anthropic.NewUserMessage(toolResultBlocks...))
	}

	if lastErr != nil {
		log.Printf("llm stream: %v", lastErr)
		c.sendFrame("error", map[string]string{"code": "llm_error", "message": lastErr.Error()})
		return
	}

	// 7. Persist assistant message
	assistantMsg, err := p.msgRepo.Create(ctx, c.conversationID, "assistant", fullContent, &tokens)
	if err != nil {
		log.Printf("persist assistant message: %v", err)
	} else {
		assistantMsgID = assistantMsg.ID
	}

	// 8. Touch conversation updated_at
	_ = p.convRepo.TouchUpdatedAt(ctx, c.conversationID)

	c.sendFrame("stream_end", map[string]any{
		"message_id":  assistantMsgID,
		"tokens_used": tokens,
	})
}

func (c *Client) sendFrame(frameType string, payload any) {
	data, err := json.Marshal(map[string]any{"type": frameType, "payload": payload})
	if err != nil {
		return
	}
	defer func() { recover() }() // guard against send on closed channel
	select {
	case c.send <- data:
	default:
		// channel full, drop
	}
}
