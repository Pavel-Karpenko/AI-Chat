package tools

import "github.com/anthropics/anthropic-sdk-go"

// ToolCall represents a tool invocation from the LLM.
type ToolCall struct {
	ID    string
	Name  string
	Input []byte // raw JSON
}

// ToolResult is the response we send back to the LLM.
type ToolResult struct {
	ID      string
	Content string
	IsError bool
}

// Definition is a tool definition for the LLM.
type Definition struct {
	Name        string
	Description string
	InputSchema map[string]any
}

// ToAnthropicTool converts a Definition to anthropic.ToolUnionParam.
func (d Definition) ToAnthropicTool() anthropic.ToolUnionParam {
	tool := anthropic.ToolParam{
		Name:        d.Name,
		Description: anthropic.String(d.Description),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: d.InputSchema["properties"],
		},
	}
	return anthropic.ToolUnionParam{OfTool: &tool}
}

// ZapierTools returns the list of Zapier-backed tool definitions.
var ZapierTools = []Definition{
	{
		Name:        "google_drive_list",
		Description: "Список файлов Google Drive в папке или поиск по имени",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":     map[string]any{"type": "string", "description": "Поисковый запрос или имя папки"},
				"folder_id": map[string]any{"type": "string", "description": "ID папки (необязательно)"},
			},
			"required": []string{"query"},
		},
	},
	{
		Name:        "google_drive_read",
		Description: "Прочитать содержимое файла Google Drive по его ID",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"file_id": map[string]any{"type": "string", "description": "ID файла Google Drive"},
			},
			"required": []string{"file_id"},
		},
	},
	{
		Name:        "google_sheets_read",
		Description: "Прочитать строки из Google таблицы",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"spreadsheet_id": map[string]any{"type": "string", "description": "ID Google таблицы"},
				"range":          map[string]any{"type": "string", "description": "Диапазон, например Sheet1!A1:Z100"},
			},
			"required": []string{"spreadsheet_id", "range"},
		},
	},
	{
		Name:        "google_sheets_append",
		Description: "Добавить строку в Google таблицу",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"spreadsheet_id": map[string]any{"type": "string", "description": "ID Google таблицы"},
				"sheet_name":     map[string]any{"type": "string", "description": "Название листа"},
				"values":         map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Список значений для строки"},
			},
			"required": []string{"spreadsheet_id", "values"},
		},
	},
}

// FindByName returns a tool definition by name.
func FindByName(name string) *Definition {
	for _, t := range ZapierTools {
		t := t
		if t.Name == name {
			return &t
		}
	}
	return nil
}
