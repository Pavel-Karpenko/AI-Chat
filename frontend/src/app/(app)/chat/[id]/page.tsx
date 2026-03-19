'use client'
import { useEffect, useState } from 'react'
import { useParams } from 'next/navigation'
import { useChatStore } from '@/store/chatStore'
import { useChat } from '@/hooks/useChat'
import { useTTS } from '@/hooks/useTTS'
import { usePageContext } from '@/hooks/usePageContext'
import { apiFetch } from '@/lib/api'
import { Message } from '@/types'
import { MessageList } from '@/components/chat/MessageList'
import { MessageInput } from '@/components/chat/MessageInput'
import { ModelSelector } from '@/components/chat/ModelSelector'
import { AgentSelector } from '@/components/chat/AgentSelector'
import { VoiceButton } from '@/components/chat/VoiceButton'
import { ToolCallCard } from '@/components/chat/ToolCallCard'
import { AgentMessageCard } from '@/components/chat/AgentMessageCard'

export default function ConversationPage() {
  const { id } = useParams<{ id: string }>()
  const { messages, setMessages, reset, activeTools, lastError, setError, agentSwitchNotice, activeTicket, agentMessages } = useChatStore()
  const tts = useTTS()
  const pageCtx = usePageContext()
  const [pageContextEnabled, setPageContextEnabled] = useState(false)
  const [pageUrl, setPageUrl] = useState('')
  const [fetchedContext, setFetchedContext] = useState('')
  const [fetching, setFetching] = useState(false)
  const { sendMessage, isStreaming } = useChat(id, tts.speak)

  const fetchPageUrl = async () => {
    if (!pageUrl) return
    setFetching(true)
    setFetchedContext('')
    try {
      const data = await apiFetch<{ title: string; text: string }>(`/api/v1/fetch-page?url=${encodeURIComponent(pageUrl)}`)
      setFetchedContext(`Заголовок: ${data.title}\n\n${data.text}`)
    } catch {
      setFetchedContext('')
    } finally {
      setFetching(false)
    }
  }

  useEffect(() => {
    reset()
    tts.stop()
    apiFetch<Message[]>(`/api/v1/conversations/${id}/messages`)
      .then(setMessages)
      .catch(() => {})
  }, [id]) // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center gap-3 px-4 py-2 border-b border-gray-700 flex-wrap">
        <ModelSelector />
        <AgentSelector />
        <div className="ml-auto flex items-center gap-2">
          <button
            title={pageContextEnabled ? 'Отключить контекст страницы' : 'Включить контекст страницы'}
            onClick={() => { setPageContextEnabled((v) => !v); setPageUrl(''); setFetchedContext('') }}
            className={`text-sm px-2 py-1 rounded-lg transition-colors ${pageContextEnabled ? 'bg-blue-600 text-white' : 'text-gray-400 hover:text-white'}`}
          >
            📄
          </button>
          <VoiceButton
            enabled={tts.enabled}
            speaking={tts.speaking}
            onToggle={() => tts.setEnabled((v) => !v)}
            onStop={tts.stop}
          />
        </div>
      </div>
      {pageContextEnabled && (
        <div className="flex items-center gap-2 px-4 py-2 bg-blue-950/40 border-b border-blue-900/50">
          <span className="text-xs text-blue-400 shrink-0">URL страницы:</span>
          <input
            type="url"
            placeholder="https://... (пусто = текущая страница)"
            value={pageUrl}
            onChange={(e) => { setPageUrl(e.target.value); setFetchedContext('') }}
            onKeyDown={(e) => e.key === 'Enter' && fetchPageUrl()}
            className="flex-1 bg-transparent text-xs text-blue-200 placeholder-blue-700 outline-none"
          />
          {pageUrl && (
            <button
              onClick={fetchPageUrl}
              disabled={fetching}
              className="text-xs text-blue-400 hover:text-blue-200 disabled:opacity-50 shrink-0"
            >
              {fetching ? 'Загрузка…' : 'Загрузить'}
            </button>
          )}
          {fetchedContext && (
            <span className="text-xs text-green-400 shrink-0">✓ загружено</span>
          )}
        </div>
      )}
      <div className="relative flex-1 min-h-0">
        <MessageList messages={messages} />
        {agentMessages.length > 0 && (
          <div className="absolute bottom-2 left-2 right-2 max-h-56 overflow-y-auto space-y-2 pointer-events-auto">
            <AgentMessageCard messages={agentMessages} />
          </div>
        )}
        {/* Toast notifications — floating, don't affect layout */}
        <div className="absolute bottom-2 right-3 flex flex-col gap-1.5 items-end pointer-events-auto z-10" style={{maxWidth: '320px'}}>
          {agentSwitchNotice && (
            <div className="px-3 py-1.5 bg-indigo-900/90 border border-indigo-700 rounded-xl text-xs text-indigo-200 shadow-lg">
              Switched to <strong>{agentSwitchNotice.to}</strong> (score: {agentSwitchNotice.score.toFixed(2)})
            </div>
          )}
          {activeTicket && (
            <div className="px-3 py-1.5 bg-yellow-900/90 border border-yellow-700 rounded-xl text-xs text-yellow-200 shadow-lg flex items-center gap-2">
              <span>Ticket #{activeTicket.id.slice(0, 8)} — {activeTicket.category}</span>
              <button onClick={() => useChatStore.getState().setActiveTicket(null)} className="text-yellow-500 hover:text-yellow-200">✕</button>
            </div>
          )}
          {lastError && (
            <div className="px-3 py-1.5 bg-red-900/90 border border-red-700 rounded-xl text-xs text-red-200 shadow-lg flex items-center gap-2">
              <span>⚠ {lastError}</span>
              <button onClick={() => setError(null)} className="text-red-400 hover:text-red-200">✕</button>
            </div>
          )}
        </div>
      </div>
      <ToolCallCard calls={activeTools} />
      <MessageInput
        onSend={(c) => {
          let ctx: string | undefined
          if (pageContextEnabled) {
            ctx = fetchedContext || pageCtx.capture() || undefined
          }
          sendMessage(c, ctx)
        }}
        disabled={isStreaming}
      />
    </div>
  )
}
