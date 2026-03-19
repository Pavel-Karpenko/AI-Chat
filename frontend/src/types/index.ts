export interface User {
  id: string
  email: string
  created_at: string
}

export interface Agent {
  id: string
  user_id: string
  name: string
  description: string
  system_prompt: string
  model: string
  is_default: boolean
  tools_enabled: string[]
  created_at: string
  updated_at: string
}

export interface ActiveToolCall {
  id: string
  name: string
  input?: unknown
  done: boolean
}

export interface Conversation {
  id: string
  user_id: string
  agent_id: string | null
  title: string
  model: string
  created_at: string
  updated_at: string
}

export interface Message {
  id: string
  conversation_id: string
  role: 'user' | 'assistant'
  content: string
  tokens_used?: number
  created_at: string
  // UI-only: streaming state
  isStreaming?: boolean
}

export interface TokensResp {
  access_token: string
  refresh_token: string
}

export interface AgentMessage {
  agent_name: string
  content: string
}

export interface Ticket {
  id: string
  user_id: string
  conversation_id: string
  status: 'open' | 'in_progress' | 'resolved' | 'closed'
  category: 'support' | 'technical' | 'general' | 'billing'
  agent_id: string | null
  created_at: string
  updated_at: string
}

// WebSocket frames
export interface WSFrame {
  type: 'message' | 'message_ack' | 'stream_start' | 'stream_delta' | 'stream_end' | 'error' | 'tool_executing' | 'tool_done' | 'agent_switch' | 'ticket_created' | 'agent_message'
  payload: Record<string, unknown>
}

export type ModelID =
  | 'claude-sonnet-4-6'
  | 'claude-opus-4-6'
  | 'claude-haiku-4-5-20251001'
  | 'ollama/llama3.2:3b'
  | 'ollama/llama3.1:8b'
  | 'ollama/mistral:7b'
  | 'ollama/qwen2.5:7b'

export const MODELS: { id: ModelID; label: string; group: string }[] = [
  { id: 'claude-sonnet-4-6',        label: 'Claude Sonnet 4.6',  group: 'Anthropic' },
  { id: 'claude-opus-4-6',          label: 'Claude Opus 4.6',    group: 'Anthropic' },
  { id: 'claude-haiku-4-5-20251001',label: 'Claude Haiku 4.5',   group: 'Anthropic' },
  { id: 'ollama/llama3.2:3b',       label: 'Llama 3.2 3B',       group: 'Ollama (local)' },
  { id: 'ollama/llama3.1:8b',       label: 'Llama 3.1 8B',       group: 'Ollama (local)' },
  { id: 'ollama/mistral:7b',        label: 'Mistral 7B',          group: 'Ollama (local)' },
  { id: 'ollama/qwen2.5:7b',        label: 'Qwen 2.5 7B',        group: 'Ollama (local)' },
]

// Extend JSX for ElevenLabs widget
declare global {
  namespace JSX {
    interface IntrinsicElements {
      'elevenlabs-convai': React.DetailedHTMLProps<
        React.HTMLAttributes<HTMLElement>,
        HTMLElement
      > & { 'agent-id'?: string }
    }
  }
}
