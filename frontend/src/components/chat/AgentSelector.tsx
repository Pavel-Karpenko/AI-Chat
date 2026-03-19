'use client'
import { useEffect } from 'react'
import { useAgents } from '@/hooks/useAgents'
import { useChatStore } from '@/store/chatStore'

export function AgentSelector() {
  const { agents } = useAgents()
  const { activeAgentId, setActiveAgent } = useChatStore()

  // Clear stale activeAgentId if the agent was deleted
  useEffect(() => {
    if (activeAgentId && agents.length > 0 && !agents.find((a) => a.id === activeAgentId)) {
      setActiveAgent(null)
    }
  }, [agents, activeAgentId, setActiveAgent])

  return (
    <select
      value={activeAgentId || ''}
      onChange={(e) => setActiveAgent(e.target.value || null)}
      className="text-sm bg-gray-800 text-gray-200 border border-gray-600 rounded px-2 py-1 focus:outline-none"
    >
      <option value="">No agent</option>
      {agents.map((a) => (
        <option key={a.id} value={a.id}>{a.name}</option>
      ))}
    </select>
  )
}
