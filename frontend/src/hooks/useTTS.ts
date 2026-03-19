'use client'
import { useCallback, useEffect, useRef, useState } from 'react'

export function useTTS() {
  const [enabled, setEnabled] = useState(false)
  const [speaking, setSpeaking] = useState(false)
  const audioRef = useRef<HTMLAudioElement | null>(null)
  // Ref чтобы speak всегда видел актуальный enabled без пересоздания
  const enabledRef = useRef(enabled)
  useEffect(() => { enabledRef.current = enabled }, [enabled])

  const speak = useCallback(async (text: string) => {
    if (!enabledRef.current || !text.trim()) return

    // Остановить предыдущий
    if (audioRef.current) {
      audioRef.current.pause()
      audioRef.current = null
    }

    setSpeaking(true)
    try {
      const { tokenStore } = await import('@/lib/auth')
      const res = await fetch(
        (process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080') + '/api/v1/tts',
        {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            Authorization: `Bearer ${tokenStore.get()}`,
          },
          body: JSON.stringify({ text, voice: 'alena', lang: 'ru-RU' }),
        }
      )
      if (!res.ok) {
        setSpeaking(false)
        return
      }

      const blob = await res.blob()
      const url = URL.createObjectURL(blob)
      const audio = new Audio(url)
      audioRef.current = audio
      audio.onended = () => {
        setSpeaking(false)
        URL.revokeObjectURL(url)
      }
      audio.onerror = () => setSpeaking(false)
      await audio.play()
    } catch {
      setSpeaking(false)
    }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const stop = useCallback(() => {
    if (audioRef.current) {
      audioRef.current.pause()
      audioRef.current = null
    }
    setSpeaking(false)
  }, [])

  return { enabled, setEnabled, speaking, speak, stop }
}
