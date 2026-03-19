'use client'
import { useEffect, useRef, useCallback } from 'react'
import { ChatSocket } from '@/lib/websocket'
import { wsURL } from '@/lib/api'
import { useChatStore } from '@/store/chatStore'
import { Message } from '@/types'

export function useChat(conversationId: string | null, onAssistantMessage?: (text: string) => void) {
  const socketRef = useRef<ChatSocket | null>(null)
  const store = useChatStore()

  useEffect(() => {
    if (!conversationId) return

    const socket = new ChatSocket(() => wsURL(conversationId))
    socketRef.current = socket

    socket.onMessage((frame) => {
      const p = frame.payload as Record<string, unknown>
      switch (frame.type) {
        case 'message_ack': {
          useChatStore.setState((s) => ({
            messages: s.messages.map((m) =>
              m.role === 'user' && m.id === 'optimistic'
                ? { ...m, id: p.message_id as string, created_at: p.created_at as string }
                : m
            ),
          }))
          break
        }
        case 'stream_start': {
          store.startStream('streaming-' + Date.now())
          break
        }
        case 'stream_delta': {
          store.appendDelta(p.delta as string)
          break
        }
        case 'stream_end': {
          store.endStream(p.message_id as string, p.tokens_used as number)
          store.clearTools()
          store.clearAgentMessages()
          // Озвучить ответ ассистента
          const finalText = useChatStore.getState().messages.findLast((m) => m.role === 'assistant')?.content
          if (finalText) onAssistantMessage?.(finalText)
          break
        }
        case 'tool_executing': {
          store.addToolCall({ id: p.id as string, name: p.name as string, input: p.input, done: false })
          break
        }
        case 'tool_done': {
          store.markToolDone(p.id as string)
          break
        }
        case 'agent_message': {
          useChatStore.getState().addAgentMessage({
            agent_name: p.agent_name as string,
            content: p.delta as string,
          })
          break
        }
        case 'ticket_created': {
          useChatStore.getState().setActiveTicket({
            id: p.id as string,
            user_id: '',
            conversation_id: '',
            status: p.status as 'open',
            category: p.category as 'support',
            agent_id: null,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString(),
          })
          break
        }
        case 'agent_switch': {
          useChatStore.getState().setAgentSwitchNotice({
            from: p.from as string,
            to: p.to as string,
            score: p.score as number,
          })
          setTimeout(() => useChatStore.getState().setAgentSwitchNotice(null), 4000)
          break
        }
        case 'error': {
          // Remove the empty streaming message, show error instead
          useChatStore.setState((s) => ({
            isStreaming: false,
            streamingMsgId: null,
            activeTools: [],
            messages: s.messages.filter((m) => !m.isStreaming),
            lastError: (p.message as string) || 'Ошибка LLM',
          }))
          break
        }
      }
    })

    socket.connect()
    return () => socket.close()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [conversationId])

  const sendMessage = useCallback((content: string, pageContext?: string) => {
    if (!socketRef.current || store.isStreaming) return

    const optimistic: Message = {
      id: 'optimistic',
      conversation_id: conversationId || '',
      role: 'user',
      content,
      created_at: new Date().toISOString(),
    }
    store.addMessage(optimistic)

    socketRef.current.send({
      type: 'message',
      payload: {
        content,
        model: store.model,
        agent_id: store.activeAgentId,
        page_context: pageContext || undefined,
      },
    })
  }, [conversationId, store])

  return { sendMessage, isStreaming: store.isStreaming }
}
