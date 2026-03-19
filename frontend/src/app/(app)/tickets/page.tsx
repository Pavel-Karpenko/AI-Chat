'use client'
import { useEffect, useState } from 'react'
import { apiFetch } from '@/lib/api'
import { Ticket } from '@/types'

const CATEGORY_LABELS: Record<string, string> = {
  support: 'Support',
  technical: 'Technical',
  billing: 'Billing',
  general: 'General',
}

const STATUS_COLORS: Record<string, string> = {
  open: 'text-yellow-400',
  in_progress: 'text-blue-400',
  resolved: 'text-green-400',
  closed: 'text-gray-500',
}

export default function TicketsPage() {
  const [tickets, setTickets] = useState<Ticket[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    apiFetch<Ticket[]>('/api/v1/tickets')
      .then(setTickets)
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  return (
    <div className="p-6 max-w-2xl mx-auto">
      <h1 className="text-xl font-semibold mb-6">Support Tickets</h1>

      {loading ? (
        <p className="text-gray-500 text-sm">Loading…</p>
      ) : tickets.length === 0 ? (
        <p className="text-gray-500 text-sm">No tickets yet.</p>
      ) : (
        <div className="space-y-3">
          {tickets.map((t) => (
            <div key={t.id} className="bg-gray-900 rounded-2xl p-4">
              <div className="flex items-start justify-between">
                <div>
                  <p className="font-medium text-sm font-mono text-gray-300">#{t.id.slice(0, 8)}</p>
                  <p className="text-xs text-gray-400 mt-0.5">
                    {CATEGORY_LABELS[t.category] ?? t.category}
                  </p>
                </div>
                <span className={`text-xs font-medium ${STATUS_COLORS[t.status] ?? 'text-gray-400'}`}>
                  {t.status}
                </span>
              </div>
              <p className="text-xs text-gray-600 mt-2">
                {new Date(t.created_at).toLocaleString()}
              </p>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
