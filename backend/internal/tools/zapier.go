package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ZapierExecutor calls the Zapier MCP webhook to execute tools.
type ZapierExecutor struct {
	mcpURL string
}

func NewZapierExecutor(mcpURL string) *ZapierExecutor {
	return &ZapierExecutor{mcpURL: mcpURL}
}

type zapierMCPRequest struct {
	Tool  string          `json:"tool"`
	Input json.RawMessage `json:"input"`
}

type zapierMCPResponse struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

// Execute runs a single tool call via Zapier MCP and returns the result.
func (z *ZapierExecutor) Execute(ctx context.Context, call ToolCall) ToolResult {
	body, _ := json.Marshal(zapierMCPRequest{
		Tool:  call.Name,
		Input: call.Input,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", z.mcpURL, bytes.NewReader(body))
	if err != nil {
		return ToolResult{ID: call.ID, Content: fmt.Sprintf("error: %v", err), IsError: true}
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ToolResult{ID: call.ID, Content: fmt.Sprintf("network error: %v", err), IsError: true}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return ToolResult{ID: call.ID, Content: fmt.Sprintf("zapier error %d: %s", resp.StatusCode, string(raw)), IsError: true}
	}

	var result zapierMCPResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		// Return raw response as text
		return ToolResult{ID: call.ID, Content: string(raw)}
	}
	if result.Error != "" {
		return ToolResult{ID: call.ID, Content: result.Error, IsError: true}
	}
	return ToolResult{ID: call.ID, Content: result.Output}
}

// ExecuteAll runs all tool calls concurrently and returns results.
func (z *ZapierExecutor) ExecuteAll(ctx context.Context, calls []ToolCall) []ToolResult {
	results := make([]ToolResult, len(calls))
	for i, call := range calls {
		results[i] = z.Execute(ctx, call)
	}
	return results
}
