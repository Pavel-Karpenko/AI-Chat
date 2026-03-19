'use client'
import { MODELS, ModelID } from '@/types'
import { useChatStore } from '@/store/chatStore'

export function ModelSelector() {
  const { model, setModel } = useChatStore()

  const groups = Array.from(new Set(MODELS.map((m) => m.group)))

  return (
    <select
      value={model}
      onChange={(e) => setModel(e.target.value as ModelID)}
      className="text-sm bg-gray-800 text-gray-200 border border-gray-600 rounded px-2 py-1 focus:outline-none"
    >
      {groups.map((group) => (
        <optgroup key={group} label={group}>
          {MODELS.filter((m) => m.group === group).map((m) => (
            <option key={m.id} value={m.id}>{m.label}</option>
          ))}
        </optgroup>
      ))}
    </select>
  )
}
