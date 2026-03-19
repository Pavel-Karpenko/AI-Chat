'use client'
import { ActiveToolCall } from '@/types'

const TOOL_LABELS: Record<string, string> = {
  google_drive_list: 'Google Drive: поиск файлов',
  google_drive_read: 'Google Drive: чтение файла',
  google_sheets_read: 'Google Sheets: чтение',
  google_sheets_append: 'Google Sheets: запись',
}

interface Props {
  calls: ActiveToolCall[]
}

export function ToolCallCard({ calls }: Props) {
  if (calls.length === 0) return null

  return (
    <div className="flex justify-start px-4">
      <div className="max-w-[80%] bg-gray-800 border border-gray-700 rounded-2xl px-4 py-2 space-y-1.5">
        {calls.map((tc) => (
          <div key={tc.id} className="flex items-center gap-2 text-xs text-gray-400">
            {tc.done ? (
              <span className="text-green-400">✓</span>
            ) : (
              <span className="inline-block w-3 h-3 rounded-full border-2 border-blue-400 border-t-transparent animate-spin" />
            )}
            <span>{TOOL_LABELS[tc.name] ?? tc.name}</span>
          </div>
        ))}
      </div>
    </div>
  )
}
