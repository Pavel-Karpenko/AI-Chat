'use client'
import { useState, useEffect, useCallback } from 'react'
import { apiFetch } from '@/lib/api'
import { Agent } from '@/types'

export function useAgents() {
  const [agents, setAgents] = useState<Agent[]>([])
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    try {
      const data = await apiFetch<Agent[]>('/api/v1/agents')
      setAgents(data)
    } catch {
      // ignore
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  const create = useCallback(async (name: string, description: string, systemPrompt: string, model: string, toolsEnabled?: string[]): Promise<Agent> => {
    const a = await apiFetch<Agent>('/api/v1/agents', {
      method: 'POST',
      body: JSON.stringify({ name, description, system_prompt: systemPrompt, model, tools_enabled: toolsEnabled ?? [] }),
    })
    setAgents((prev) => [a, ...prev])
    return a
  }, [])

  const update = useCallback(async (id: string, data: Partial<Pick<Agent, 'name' | 'system_prompt' | 'model' | 'is_default' | 'tools_enabled'>>): Promise<Agent> => {
    const a = await apiFetch<Agent>(`/api/v1/agents/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    })
    setAgents((prev) => prev.map((ag) => ag.id === id ? a : ag))
    return a
  }, [])

  const remove = useCallback(async (id: string) => {
    await apiFetch(`/api/v1/agents/${id}`, { method: 'DELETE' })
    setAgents((prev) => prev.filter((a) => a.id !== id))
  }, [])

  return { agents, loading, create, update, remove, refresh: load }
}
