import { AgentMessage } from '@/types'

const AGENT_COLORS: Record<string, string> = {
  Planner:    'border-purple-700 bg-purple-900/30 text-purple-200',
  Researcher: 'border-blue-700   bg-blue-900/30   text-blue-200',
  Critic:     'border-orange-700 bg-orange-900/30 text-orange-200',
}

const DEFAULT_COLOR = 'border-gray-700 bg-gray-800/50 text-gray-300'

interface Props {
  messages: AgentMessage[]
}

export function AgentMessageCard({ messages }: Props) {
  if (messages.length === 0) return null

  return (
    <div className="mx-4 mb-2 space-y-2">
      {messages.map((m, i) => {
        const color = AGENT_COLORS[m.agent_name] ?? DEFAULT_COLOR
        return (
          <div key={i} className={`rounded-xl border px-4 py-2 text-xs ${color}`}>
            <p className="font-semibold mb-1 opacity-70">{m.agent_name}</p>
            <p className="whitespace-pre-wrap leading-relaxed">{m.content}</p>
          </div>
        )
      })}
    </div>
  )
}
