'use client'
import { useRef, useState } from 'react'
import { useDocuments } from '@/hooks/useDocuments'

export default function DocumentsPage() {
  const { documents, loading, upload, remove } = useDocuments()
  const [uploading, setUploading] = useState(false)
  const [error, setError] = useState('')
  const fileRef = useRef<HTMLInputElement>(null)

  const handleUpload = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const form = e.currentTarget
    const file = (form.elements.namedItem('file') as HTMLInputElement).files?.[0]
    const title = (form.elements.namedItem('title') as HTMLInputElement).value
    if (!file) return

    setUploading(true)
    setError('')
    try {
      await upload(file, title)
      form.reset()
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Upload failed')
    } finally {
      setUploading(false)
    }
  }

  return (
    <div className="p-6 max-w-2xl mx-auto">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-xl font-semibold">Documents (RAG)</h1>
      </div>

      <form onSubmit={handleUpload} className="bg-gray-900 rounded-2xl p-5 mb-6 space-y-3">
        <h2 className="text-sm font-medium">Загрузить PDF</h2>
        <input
          name="title"
          placeholder="Название (необязательно)"
          className="w-full bg-gray-800 rounded-xl px-4 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500"
        />
        <input
          ref={fileRef}
          name="file"
          type="file"
          accept=".pdf"
          className="w-full text-sm text-gray-400 file:mr-3 file:py-1 file:px-3 file:rounded-lg file:border-0 file:bg-gray-700 file:text-white file:text-sm hover:file:bg-gray-600"
        />
        {error && <p className="text-red-400 text-xs">{error}</p>}
        <button
          type="submit"
          disabled={uploading}
          className="bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white rounded-xl px-4 py-2 text-sm font-medium"
        >
          {uploading ? 'Загрузка и индексация…' : 'Загрузить'}
        </button>
        <p className="text-xs text-gray-500">
          Документ будет проиндексирован в фоне. После этого AI будет использовать его как контекст в чате.
        </p>
      </form>

      {loading ? (
        <p className="text-gray-500 text-sm">Загрузка…</p>
      ) : documents.length === 0 ? (
        <p className="text-gray-500 text-sm">Нет загруженных документов.</p>
      ) : (
        <div className="space-y-3">
          {documents.map((d) => (
            <div key={d.id} className="bg-gray-900 rounded-2xl p-4 flex items-start justify-between">
              <div>
                <p className="font-medium text-sm">{d.title}</p>
                <p className="text-xs text-gray-500 mt-0.5">{d.total_chunks} фрагментов</p>
                <p className="text-xs text-gray-600 mt-0.5">
                  {new Date(d.created_at).toLocaleDateString('ru-RU')}
                </p>
              </div>
              <button
                onClick={() => remove(d.id)}
                className="text-xs text-red-400 hover:text-red-300 ml-4"
              >
                Удалить
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
