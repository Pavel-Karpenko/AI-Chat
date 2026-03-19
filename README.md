# Universal AI Chat

A self-hosted, multi-model AI chat platform with RAG, voice, multi-agent orchestration, tool integrations, and intent-based routing — all in a single Docker Compose stack.

## Features

- **Multi-model LLM** — Claude (Sonnet / Opus / Haiku) and local Ollama models (Llama, Mistral, Qwen)
- **Streaming responses** — real-time token-by-token output via WebSocket
- **Agent management** — create custom agents with system prompts, model selection, and tool access
- **RAG (Retrieval-Augmented Generation)** — upload PDFs, search via pgvector embeddings
- **Tool use** — Zapier MCP integration (Google Drive, Sheets); built-in mock server for development
- **Intent routing** — automatically switches to the most relevant agent based on message embedding similarity
- **Support tickets** — auto-classifies messages and creates tickets (support / technical / billing)
- **Multi-agent teams** — `@team` prefix triggers an AutoGen Planner → Researcher → Critic pipeline (Ollama)
- **Page context** — inject current page DOM or any URL's content into the system prompt
- **Voice** — Yandex SpeechKit TTS/STT, ElevenLabs widget
- **Telegram bot** — same streaming backend, shadow user accounts
- **JWT auth** — email + password, access token in memory, refresh token in localStorage

## Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.22, Chi, gorilla/websocket |
| LLM | Anthropic SDK + Ollama |
| Database | PostgreSQL 16 + pgvector |
| Cache / Auth | Redis 7 |
| Frontend | Next.js 14, Tailwind CSS, Zustand |
| Multi-agent | Python 3.12, FastAPI, AutoGen 0.4 |
| Voice | Yandex SpeechKit, ElevenLabs |

## Ollama Setup (Local Models)

Ollama is required for local models (Llama, Mistral, Qwen) and for RAG / intent routing embeddings.

**Install Ollama:**

```bash
# macOS
brew install ollama

# Linux
curl -fsSL https://ollama.com/install.sh | sh
```

Or download from https://ollama.com/download.

**Pull models:**

```bash
# Chat models (pick one or more)
ollama pull llama3.2:3b       # lightweight, fast
ollama pull llama3.1:8b       # better quality
ollama pull mistral:7b
ollama pull qwen2.5:7b

# Embedding model — required for RAG and intent routing
ollama pull nomic-embed-text
```

**Start the Ollama server:**

```bash
ollama serve   # runs on http://localhost:11434 by default
```

> Ollama is **optional** if you only use Claude (Anthropic) models. Set `ANTHROPIC_API_KEY` and you can skip local model setup. RAG and intent routing will be unavailable without `nomic-embed-text`.

## Quick Start

```bash
git clone https://github.com/Pavel-Karpenko/ai-chat.git
cd ai-chat
cp .env.example .env
```

Edit `.env` — at minimum set:

```bash
ANTHROPIC_API_KEY=sk-ant-...
JWT_SECRET=$(openssl rand -hex 32)
JWT_REFRESH_SECRET=$(openssl rand -hex 32)
```

Start everything:

```bash
docker compose up --build
```

| Service | URL |
|---|---|
| Frontend | http://localhost:3000 |
| Backend API | http://localhost:8080 |
| Multi-agent | http://localhost:8090 |

For local development (backend + frontend without Docker):

```bash
# Start only infrastructure
docker compose up postgres redis -d

# Backend
cd backend && go run ./cmd/server

# Frontend
cd frontend && npm install && npm run dev

# Multi-agent (optional)
cd multiagent && python -m venv .venv && .venv/bin/pip install -r requirements.txt
OLLAMA_URL=http://localhost:11434 .venv/bin/uvicorn main:app --port 8090
```

## Configuration

All configuration is via environment variables. See `.env.example` for a full list.

| Variable | Description | Default |
|---|---|---|
| `ANTHROPIC_API_KEY` | Anthropic API key | — |
| `OLLAMA_URL` | Ollama server URL | `http://localhost:11434` |
| `OLLAMA_EMBED_MODEL` | Embedding model for RAG | `nomic-embed-text` |
| `ZAPIER_MCP_URL` | Zapier MCP endpoint (`mock` = built-in dev server) | `mock` |
| `INTENT_ROUTING` | Enable embedding-based agent switching | `false` |
| `TICKETS_ENABLED` | Auto-create support tickets | `true` |
| `MULTIAGENT_URL` | Python AutoGen service URL | — |
| `TELEGRAM_BOT_TOKEN` | Telegram bot token (optional) | — |

## WebSocket Protocol

Connect to `/ws/chat/{conversationID}?token=<access_jwt>`.

**Send a message:**

```json
{
  "type": "message",
  "payload": {
    "content": "Hello!",
    "model": "claude-sonnet-4-6",
    "agent_id": "uuid-or-null",
    "page_context": "optional page text"
  }
}
```

**Receive events:**

```json
{ "type": "message_ack",    "payload": { "message_id": "uuid", "created_at": "..." } }
{ "type": "stream_start",   "payload": {} }
{ "type": "stream_delta",   "payload": { "delta": "token" } }
{ "type": "stream_end",     "payload": { "message_id": "uuid", "tokens_used": 142 } }
{ "type": "tool_executing", "payload": { "id": "t1", "name": "google_drive_list", "input": {} } }
{ "type": "tool_done",      "payload": { "id": "t1", "ok": true } }
{ "type": "agent_switch",   "payload": { "from": "General", "to": "Tech Support", "score": 0.87 } }
{ "type": "ticket_created", "payload": { "id": "uuid", "category": "technical", "status": "open" } }
{ "type": "agent_message",  "payload": { "agent_name": "Researcher", "delta": "text" } }
{ "type": "error",          "payload": { "code": "llm_error", "message": "..." } }
```

## REST API

All routes are prefixed with `/api/v1`. Protected routes require `Authorization: Bearer <access_token>`.

```
POST   /auth/register
POST   /auth/login
POST   /auth/refresh
POST   /auth/logout              (protected)

GET    /models                   (protected)

GET    /agents                   (protected)
POST   /agents                   (protected)
PUT    /agents/{id}              (protected)
DELETE /agents/{id}              (protected)

GET    /conversations            (protected)
POST   /conversations            (protected)
PATCH  /conversations/{id}       (protected)
DELETE /conversations/{id}       (protected)
GET    /conversations/{id}/messages (protected)

POST   /documents                (protected) — upload PDF for RAG
GET    /documents                (protected)
DELETE /documents/{id}           (protected)

GET    /tickets                  (protected)
GET    /fetch-page?url=<url>     (protected) — extract text from any URL

POST   /tts                      (protected) — Yandex TTS
POST   /stt                      (protected) — Yandex STT
```

## Code Examples

### Send a message via WebSocket (JavaScript)

```javascript
const token = localStorage.getItem('access_token')
const ws = new WebSocket(`ws://localhost:8080/ws/chat/${conversationId}?token=${token}`)

ws.onopen = () => {
  ws.send(JSON.stringify({
    type: 'message',
    payload: {
      content: 'Explain quantum entanglement',
      model: 'ollama/llama3.2:3b',
      agent_id: null,
    }
  }))
}

ws.onmessage = (event) => {
  const frame = JSON.parse(event.data)

  if (frame.type === 'stream_delta') {
    process.stdout.write(frame.payload.delta)
  }

  if (frame.type === 'stream_end') {
    console.log(`\nDone. Tokens used: ${frame.payload.tokens_used}`)
    ws.close()
  }

  if (frame.type === 'error') {
    console.error('Error:', frame.payload.message)
  }
}
```

### Trigger multi-agent team (Python)

```python
import websocket, json, threading

WS_URL = "ws://localhost:8080/ws/chat/{conversation_id}?token={token}"

def on_message(ws, message):
    frame = json.loads(message)
    if frame["type"] == "agent_message":
        agent = frame["payload"]["agent_name"]
        delta = frame["payload"]["delta"]
        print(f"[{agent}] {delta}")
    elif frame["type"] == "stream_end":
        ws.close()

ws = websocket.WebSocketApp(WS_URL, on_message=on_message)
ws.on_open = lambda ws: ws.send(json.dumps({
    "type": "message",
    "payload": {"content": "@team analyze the pros and cons of microservices"}
}))
ws.run_forever()
```

### Upload a PDF document for RAG (curl)

```bash
# Authenticate
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret"}' \
  | jq -r '.access_token')

# Upload PDF
curl -X POST http://localhost:8080/api/v1/documents \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@/path/to/document.pdf"

# Now ask about the document
# The backend automatically retrieves relevant chunks and injects them
# into the system prompt before sending to the LLM
```

### Create an agent via REST API (Go)

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

func createAgent(token, name, description, systemPrompt, model string) error {
    body, _ := json.Marshal(map[string]any{
        "name":          name,
        "description":   description,
        "system_prompt": systemPrompt,
        "model":         model,
        "tools_enabled": []string{},
    })

    req, _ := http.NewRequest("POST", "http://localhost:8080/api/v1/agents", bytes.NewReader(body))
    req.Header.Set("Authorization", "Bearer "+token)
    req.Header.Set("Content-Type", "application/json")

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    fmt.Println("Agent created, status:", resp.Status)
    return nil
}
```

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                     Browser / Telegram               │
└──────────────────┬──────────────────────────────────┘
                   │ REST + WebSocket
┌──────────────────▼──────────────────────────────────┐
│                  Go Backend (port 8080)              │
│                                                      │
│  auth ── agents ── conversations ── messages         │
│     │                                                │
│  chat/stream.go ◄── RAG ◄── pgvector                │
│     │           ◄── tools (Zapier MCP)              │
│     │           ◄── intent routing (embeddings)     │
│     │           ◄── ticket classifier               │
│     │                                               │
│     └──────────────────────────► multiagent:8090    │
└──────────────────────────────────────────────────────┘
         │                                │
    PostgreSQL                          Redis
    + pgvector                       (JWT cache)
```

**Message flow through `chat/stream.go`:**

1. Receive WS frame → persist user message → `message_ack`
2. *(F10)* Classify message by embedding → create ticket if support/technical/billing
3. *(F11)* Find best matching agent via cosine similarity → `agent_switch` if changed
4. Load agent system prompt + enabled tools
5. *(F12)* Inject page context (if provided); skip RAG when page context is set
6. Inject RAG chunks from pgvector search
7. Load last 40 messages as history
8. `stream_start` → LLM tool loop → `stream_end`

## Database Migrations

Migrations are applied automatically on first Docker run. To apply manually:

```bash
docker exec -i ai-chat-postgres-1 psql -U aichat -d aichat < backend/internal/db/migrations/001_init.sql
```

Migration files: `001_init.sql` through `006_tickets.sql`.

## License

[MIT](LICENSE)
