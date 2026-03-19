'use client'
import { useState, useEffect, useCallback } from 'react'
import { apiFetch } from '@/lib/api'

export interface Document {
  id: string
  title: string
  total_chunks: number
  created_at: string
}

export function useDocuments() {
  const [documents, setDocuments] = useState<Document[]>([])
  const [loading, setLoading] = useState(true)

  const load = useCallback(() => {
    setLoading(true)
    apiFetch<Document[]>('/api/v1/documents')
      .then(setDocuments)
      .catch(() => setDocuments([]))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => { load() }, [load])

  const upload = useCallback(async (file: File, title: string) => {
    const form = new FormData()
    form.append('file', file)
    form.append('title', title || file.name)

    const { tokenStore } = await import('@/lib/auth')
    const res = await fetch(
      (process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080') + '/api/v1/documents',
      {
        method: 'POST',
        headers: { Authorization: `Bearer ${tokenStore.get()}` },
        body: form,
      }
    )
    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      throw new Error(body.error || `HTTP ${res.status}`)
    }
    const doc = await res.json()
    setDocuments((prev) => [doc, ...prev])
    return doc
  }, [])

  const remove = useCallback(async (id: string) => {
    await apiFetch(`/api/v1/documents/${id}`, { method: 'DELETE' })
    setDocuments((prev) => prev.filter((d) => d.id !== id))
  }, [])

  return { documents, loading, upload, remove, reload: load }
}
