'use client'
import { useState, useEffect, useCallback } from 'react'
import { apiFetch } from '@/lib/api'
import { Conversation } from '@/types'

export function useConversations() {
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    try {
      const data = await apiFetch<Conversation[]>('/api/v1/conversations')
      setConversations(data)
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  const create = useCallback(async (agentId?: string, model?: string): Promise<Conversation> => {
    const c = await apiFetch<Conversation>('/api/v1/conversations', {
      method: 'POST',
      body: JSON.stringify({ agent_id: agentId, model }),
    })
    setConversations((prev) => [c, ...prev])
    return c
  }, [])

  const remove = useCallback(async (id: string) => {
    await apiFetch(`/api/v1/conversations/${id}`, { method: 'DELETE' })
    setConversations((prev) => prev.filter((c) => c.id !== id))
  }, [])

  return { conversations, loading, create, remove, refresh: load }
}
