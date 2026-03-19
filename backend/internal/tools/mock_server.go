package tools

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// StartMockZapierServer запускает встроенный mock Zapier MCP сервер на указанном порту.
// Используется для разработки вместо реального Zapier MCP.
func StartMockZapierServer(port string) string {
	addr := ":" + port
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleMockZapier)

	go func() {
		log.Printf("mock zapier mcp listening on %s", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("mock zapier mcp: %v", err)
		}
	}()

	return "http://localhost:" + port
}

func handleMockZapier(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Tool  string          `json:"tool"`
		Input json.RawMessage `json:"input"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	log.Printf("mock zapier: tool=%s input=%s", req.Tool, string(req.Input))

	output := mockToolOutput(req.Tool, req.Input)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"output": output})
}

func mockToolOutput(tool string, input json.RawMessage) string {
	var params map[string]any
	_ = json.Unmarshal(input, &params)

	switch tool {
	case "google_sheets_append":
		sheet := strParam(params, "spreadsheet_id", "unknown-sheet")
		values := strParam(params, "values", "[]")
		return fmt.Sprintf("Строка добавлена в таблицу %s: %s", sheet, values)

	case "google_sheets_read":
		sheet := strParam(params, "spreadsheet_id", "unknown-sheet")
		return fmt.Sprintf(`Данные из таблицы %s:
| ID | Имя         | Дата       |
|----|-------------|------------|
| 1  | Иван Петров | 2026-03-19 |
| 2  | Анна Сидорова | 2026-03-18 |`, sheet)

	case "google_drive_list":
		folder := strParam(params, "folder_id", "root")
		return fmt.Sprintf("Файлы в папке %s:\n- report_2026.xlsx\n- notes.docx\n- photo.png", folder)

	case "google_drive_read":
		fileID := strParam(params, "file_id", "unknown")
		return fmt.Sprintf("Содержимое файла %s:\n\nЭто mock-данные из Google Drive. В реальной интеграции здесь будет текст документа.", fileID)

	default:
		return fmt.Sprintf("Mock: инструмент %q выполнен успешно (нет реальной интеграции)", tool)
	}
}

func strParam(params map[string]any, key, fallback string) string {
	if v, ok := params[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return fallback
}
