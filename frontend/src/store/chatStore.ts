'use client'
import { create } from 'zustand'
import { ActiveToolCall, AgentMessage, Message, ModelID, Ticket } from '@/types'

interface AgentSwitchNotice {
  from: string
  to: string
  score: number
}

interface ChatStore {
  model: ModelID
  activeAgentId: string | null
  messages: Message[]
  isStreaming: boolean
  streamingMsgId: string | null
  activeTools: ActiveToolCall[]
  agentSwitchNotice: AgentSwitchNotice | null
  activeTicket: Ticket | null
  agentMessages: AgentMessage[]

  setModel: (m: ModelID) => void
  setActiveAgent: (id: string | null) => void
  setMessages: (msgs: Message[]) => void
  addMessage: (msg: Message) => void
  startStream: (msgId: string) => void
  appendDelta: (delta: string) => void
  endStream: (msgId: string, tokens: number) => void
  addToolCall: (call: ActiveToolCall) => void
  markToolDone: (id: string) => void
  clearTools: () => void
  setAgentSwitchNotice: (n: AgentSwitchNotice | null) => void
  setActiveTicket: (t: Ticket | null) => void
  addAgentMessage: (m: AgentMessage) => void
  clearAgentMessages: () => void
  lastError: string | null
  setError: (msg: string | null) => void
  reset: () => void
}

export const useChatStore = create<ChatStore>((set) => ({
  model: 'ollama/llama3.2:3b',
  activeAgentId: null,
  messages: [],
  isStreaming: false,
  streamingMsgId: null,
  activeTools: [],
  agentSwitchNotice: null,
  activeTicket: null,
  agentMessages: [],
  lastError: null,

  setModel: (model) => set({ model }),
  setActiveAgent: (id) => set({ activeAgentId: id }),
  setMessages: (messages) => set({ messages }),
  addMessage: (msg) => set((s) => ({ messages: [...s.messages, msg] })),
  addToolCall: (call) => set((s) => ({ activeTools: [...s.activeTools, call] })),
  markToolDone: (id) => set((s) => ({
    activeTools: s.activeTools.map((t) => t.id === id ? { ...t, done: true } : t),
  })),
  clearTools: () => set({ activeTools: [] }),
  setAgentSwitchNotice: (n) => set({ agentSwitchNotice: n }),
  setActiveTicket: (t) => set({ activeTicket: t }),
  addAgentMessage: (m) => set((s) => ({ agentMessages: [...s.agentMessages, m] })),
  clearAgentMessages: () => set({ agentMessages: [] }),
  setError: (msg) => set({ lastError: msg }),

  startStream: (msgId) =>
    set((s) => ({
      isStreaming: true,
      streamingMsgId: msgId,
      messages: [
        ...s.messages,
        {
          id: msgId,
          conversation_id: '',
          role: 'assistant',
          content: '',
          created_at: new Date().toISOString(),
          isStreaming: true,
        },
      ],
    })),

  appendDelta: (delta) =>
    set((s) => ({
      messages: s.messages.map((m) =>
        m.isStreaming ? { ...m, content: m.content + delta } : m
      ),
    })),

  endStream: (msgId, tokens) =>
    set((s) => ({
      isStreaming: false,
      streamingMsgId: null,
      messages: s.messages.map((m) =>
        m.isStreaming ? { ...m, id: msgId, isStreaming: false, tokens_used: tokens } : m
      ),
    })),

  reset: () => set({ messages: [], isStreaming: false, streamingMsgId: null, activeTools: [], agentSwitchNotice: null, activeTicket: null, agentMessages: [], lastError: null }),
}))
