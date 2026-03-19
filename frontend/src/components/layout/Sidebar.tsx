'use client'
import Link from 'next/link'
import { useRouter } from 'next/navigation'
import { useConversations } from '@/hooks/useConversations'
import { useChatStore } from '@/store/chatStore'

interface Props {
  activeId?: string
}

export function Sidebar({ activeId }: Props) {
  const router = useRouter()
  const { conversations, create, remove } = useConversations()
  const { model, activeAgentId, reset } = useChatStore()

  const handleNew = async () => {
    const conv = await create(activeAgentId || undefined, model)
    reset()
    router.push(`/chat/${conv.id}`)
  }

  return (
    <aside className="w-64 bg-gray-900 flex flex-col border-r border-gray-700">
      <div className="p-4">
        <button
          onClick={handleNew}
          className="w-full bg-blue-600 hover:bg-blue-500 text-white rounded-xl py-2 text-sm font-medium transition-colors"
        >
          + New Chat
        </button>
      </div>

      <nav className="flex-1 overflow-y-auto px-2 space-y-1">
        {conversations.map((c) => (
          <div
            key={c.id}
            className={`group flex items-center justify-between rounded-lg px-3 py-2 cursor-pointer text-sm ${
              c.id === activeId ? 'bg-gray-700 text-white' : 'text-gray-400 hover:bg-gray-800 hover:text-white'
            }`}
          >
            <Link href={`/chat/${c.id}`} className="flex-1 truncate">
              {c.title}
            </Link>
            <button
              onClick={() => remove(c.id)}
              className="opacity-0 group-hover:opacity-100 ml-1 text-gray-500 hover:text-red-400 transition-opacity"
              title="Delete"
            >
              ×
            </button>
          </div>
        ))}
      </nav>

      <div className="p-4 border-t border-gray-700 space-y-2">
        <Link href="/agents" className="block text-sm text-gray-400 hover:text-white transition-colors">
          Agents & Prompts
        </Link>
        <Link href="/documents" className="block text-sm text-gray-400 hover:text-white transition-colors">
          Documents (RAG)
        </Link>
        <Link href="/tickets" className="block text-sm text-gray-400 hover:text-white transition-colors">
          Tickets
        </Link>
      </div>
    </aside>
  )
}
