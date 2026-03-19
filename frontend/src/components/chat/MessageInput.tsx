'use client'
import { useState, useRef, KeyboardEvent } from 'react'
import { useSTT } from '@/hooks/useSTT'

interface Props {
  onSend: (content: string) => void
  disabled?: boolean
}

export function MessageInput({ onSend, disabled }: Props) {
  const [value, setValue] = useState('')
  const ref = useRef<HTMLTextAreaElement>(null)

  const { status: sttStatus, toggle: sttToggle } = useSTT((text) => {
    setValue((v) => (v ? v + ' ' + text : text))
    ref.current?.focus()
  })

  const submit = () => {
    const text = value.trim()
    if (!text || disabled) return
    onSend(text)
    setValue('')
    ref.current?.focus()
  }

  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      submit()
    }
  }

  const micLabel =
    sttStatus === 'recording' ? '⏹' : sttStatus === 'processing' ? '⏳' : '🎤'

  const micClass =
    sttStatus === 'recording'
      ? 'bg-red-600 hover:bg-red-500 text-white animate-pulse'
      : sttStatus === 'processing'
      ? 'text-gray-500 cursor-wait'
      : 'text-gray-400 hover:text-white hover:bg-gray-700'

  return (
    <div className="border-t border-gray-700 p-4">
      <div className="flex gap-2 items-end">
        <button
          type="button"
          onClick={sttToggle}
          disabled={sttStatus === 'processing' || disabled}
          title={sttStatus === 'recording' ? 'Остановить запись' : 'Голосовой ввод'}
          className={`p-2 rounded-xl transition-colors flex-shrink-0 ${micClass} disabled:opacity-40`}
        >
          {micLabel}
        </button>
        <textarea
          ref={ref}
          value={value}
          onChange={(e) => setValue(e.target.value)}
          onKeyDown={onKeyDown}
          disabled={disabled}
          placeholder="Напишите сообщение… (Enter — отправить, Shift+Enter — новая строка)"
          rows={1}
          className="flex-1 resize-none bg-gray-800 text-gray-100 rounded-xl px-4 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500 disabled:opacity-50 max-h-40 overflow-y-auto"
          style={{ minHeight: '40px' }}
          onInput={(e) => {
            const el = e.currentTarget
            el.style.height = 'auto'
            el.style.height = Math.min(el.scrollHeight, 160) + 'px'
          }}
        />
        <button
          onClick={submit}
          disabled={disabled || !value.trim()}
          className="bg-blue-600 hover:bg-blue-500 disabled:opacity-40 text-white rounded-xl px-4 py-2 text-sm font-medium transition-colors"
        >
          Send
        </button>
      </div>
    </div>
  )
}
