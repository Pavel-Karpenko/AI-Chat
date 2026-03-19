'use client'
import { useState } from 'react'
import { useAgents } from '@/hooks/useAgents'
import { Agent, ModelID, MODELS } from '@/types'

const AVAILABLE_TOOLS = [
  { id: 'google_drive_list',   label: 'Google Drive: поиск файлов' },
  { id: 'google_drive_read',   label: 'Google Drive: чтение файла' },
  { id: 'google_sheets_read',  label: 'Google Sheets: чтение' },
  { id: 'google_sheets_append',label: 'Google Sheets: запись' },
]

export default function AgentsPage() {
  const { agents, loading, create, update, remove } = useAgents()
  const [editing, setEditing] = useState<Agent | null>(null)
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({
    name: '',
    description: '',
    system_prompt: '',
    model: 'ollama/llama3.2:3b' as ModelID,
    tools_enabled: [] as string[],
  })
  const [saving, setSaving] = useState(false)

  const resetForm = () => {
    setForm({ name: '', description: '', system_prompt: '', model: 'ollama/llama3.2:3b', tools_enabled: [] })
    setEditing(null)
    setShowForm(false)
  }

  const openEdit = (a: Agent) => {
    setEditing(a)
    setForm({
      name: a.name,
      description: a.description ?? '',
      system_prompt: a.system_prompt,
      model: a.model as ModelID,
      tools_enabled: Array.isArray(a.tools_enabled) ? [...a.tools_enabled] : [],
    })
    setShowForm(true)
  }

  const toggleTool = (id: string) => {
    setForm((f) => ({
      ...f,
      tools_enabled: f.tools_enabled.includes(id)
        ? f.tools_enabled.filter((t) => t !== id)
        : [...f.tools_enabled, id],
    }))
  }

  const onSave = async () => {
    if (!form.name) return
    setSaving(true)
    try {
      if (editing) {
        await update(editing.id, form)
      } else {
        await create(form.name, form.description, form.system_prompt, form.model, form.tools_enabled)
      }
      resetForm()
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="p-6 max-w-2xl mx-auto">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-xl font-semibold">Agents & Prompts</h1>
        <button
          onClick={() => setShowForm(true)}
          className="bg-blue-600 hover:bg-blue-500 text-white rounded-xl px-4 py-2 text-sm"
        >
          + New Agent
        </button>
      </div>

      {showForm && (
        <div className="bg-gray-900 rounded-2xl p-5 mb-6 space-y-3">
          <h2 className="text-sm font-medium">{editing ? 'Edit Agent' : 'New Agent'}</h2>
          <input
            placeholder="Name"
            value={form.name}
            onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
            className="w-full bg-gray-800 rounded-xl px-4 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500"
          />
          <input
            placeholder="Description (для автоматического переключения агентов)"
            value={form.description}
            onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
            className="w-full bg-gray-800 rounded-xl px-4 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500"
          />
          <textarea
            placeholder="System prompt"
            value={form.system_prompt}
            onChange={(e) => setForm((f) => ({ ...f, system_prompt: e.target.value }))}
            rows={4}
            className="w-full bg-gray-800 rounded-xl px-4 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500 resize-none"
          />
          <select
            value={form.model}
            onChange={(e) => setForm((f) => ({ ...f, model: e.target.value as ModelID }))}
            className="bg-gray-800 rounded-xl px-3 py-2 text-sm focus:outline-none"
          >
            {MODELS.map((m) => <option key={m.id} value={m.id}>{m.label}</option>)}
          </select>

          <div>
            <p className="text-xs text-gray-400 mb-2">Инструменты (только Claude)</p>
            <div className="space-y-1.5">
              {AVAILABLE_TOOLS.map((t) => (
                <label key={t.id} className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={form.tools_enabled.includes(t.id)}
                    onChange={() => toggleTool(t.id)}
                    className="w-4 h-4 rounded accent-blue-500 cursor-pointer"
                  />
                  <span className="text-xs text-gray-300">{t.label}</span>
                </label>
              ))}
            </div>
          </div>

          <div className="flex gap-2">
            <button
              onClick={onSave}
              disabled={saving}
              className="bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white rounded-xl px-4 py-2 text-sm"
            >
              {saving ? 'Saving…' : 'Save'}
            </button>
            <button onClick={resetForm} className="text-gray-400 hover:text-white text-sm px-4 py-2">
              Cancel
            </button>
          </div>
        </div>
      )}

      {loading ? (
        <p className="text-gray-500 text-sm">Loading…</p>
      ) : agents.length === 0 ? (
        <p className="text-gray-500 text-sm">No agents yet. Create one to get started.</p>
      ) : (
        <div className="space-y-3">
          {agents.map((a) => (
            <div key={a.id} className="bg-gray-900 rounded-2xl p-4">
              <div className="flex items-start justify-between">
                <div>
                  <p className="font-medium text-sm">{a.name}</p>
                  <p className="text-xs text-gray-500 mt-0.5">{a.model}</p>
                  {a.system_prompt && (
                    <p className="text-xs text-gray-400 mt-1 line-clamp-2">{a.system_prompt}</p>
                  )}
                  {a.tools_enabled?.length > 0 && (
                    <p className="text-xs text-blue-400 mt-1">
                      {a.tools_enabled.length} инструм.
                    </p>
                  )}
                </div>
                <div className="flex gap-2 ml-4">
                  <button onClick={() => openEdit(a)} className="text-xs text-gray-400 hover:text-white">Edit</button>
                  <button onClick={() => remove(a.id)} className="text-xs text-red-400 hover:text-red-300">Delete</button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
