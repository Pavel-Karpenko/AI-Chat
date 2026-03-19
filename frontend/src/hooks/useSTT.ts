'use client'
import { useCallback, useRef, useState } from 'react'

type Status = 'idle' | 'recording' | 'processing'

// Конвертирует Float32Array (диапазон -1..1) в Int16Array (16-бит PCM)
function float32ToInt16(input: Float32Array): Int16Array {
  const out = new Int16Array(input.length)
  for (let i = 0; i < input.length; i++) {
    const s = Math.max(-1, Math.min(1, input[i]))
    out[i] = s < 0 ? s * 0x8000 : s * 0x7fff
  }
  return out
}

export function useSTT(onResult: (text: string) => void) {
  const [status, setStatus] = useState<Status>('idle')
  const onResultRef = useRef(onResult)
  onResultRef.current = onResult

  const ctxRef = useRef<AudioContext | null>(null)
  const processorRef = useRef<ScriptProcessorNode | null>(null)
  const chunksRef = useRef<Int16Array[]>([])
  const streamRef = useRef<MediaStream | null>(null)

  const start = useCallback(async () => {
    let stream: MediaStream
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    } catch {
      alert('Нет доступа к микрофону')
      return
    }
    streamRef.current = stream

    // Захватываем PCM 16 kHz — формат принимается Yandex STT (format=lpcm)
    const ctx = new AudioContext({ sampleRate: 16000 })
    ctxRef.current = ctx

    const source = ctx.createMediaStreamSource(stream)
    // eslint-disable-next-line @typescript-eslint/no-deprecated
    const processor = ctx.createScriptProcessor(4096, 1, 1)
    processorRef.current = processor
    chunksRef.current = []

    processor.onaudioprocess = (e) => {
      const f32 = e.inputBuffer.getChannelData(0)
      chunksRef.current.push(float32ToInt16(new Float32Array(f32)))
    }

    source.connect(processor)
    processor.connect(ctx.destination)

    setStatus('recording')
  }, [])

  const stop = useCallback(async () => {
    const processor = processorRef.current
    const ctx = ctxRef.current
    const stream = streamRef.current
    processorRef.current = null
    ctxRef.current = null
    streamRef.current = null

    processor?.disconnect()
    stream?.getTracks().forEach((t) => t.stop())
    await ctx?.close()

    const chunks = chunksRef.current
    chunksRef.current = []
    if (chunks.length === 0) {
      setStatus('idle')
      return
    }

    // Склеиваем все Int16Array чанки в один буфер
    const totalLen = chunks.reduce((s, c) => s + c.length, 0)
    const pcm = new Int16Array(totalLen)
    let offset = 0
    for (const c of chunks) {
      pcm.set(c, offset)
      offset += c.length
    }

    setStatus('processing')
    try {
      const { tokenStore } = await import('@/lib/auth')
      const res = await fetch(
        (process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080') +
          '/api/v1/stt?lang=ru-RU',
        {
          method: 'POST',
          headers: {
            'Content-Type': 'audio/x-pcm',
            Authorization: `Bearer ${tokenStore.get()}`,
          },
          body: pcm.buffer,
        }
      )
      if (res.ok) {
        const data = await res.json()
        if (data.text) onResultRef.current(data.text)
      } else {
        const err = await res.json().catch(() => ({}))
        console.error('STT error:', err)
      }
    } catch (e) {
      console.error('STT fetch error:', e)
    } finally {
      setStatus('idle')
    }
  }, [])

  const toggle = useCallback(() => {
    if (status === 'recording') stop()
    else if (status === 'idle') start()
  }, [status, start, stop])

  return { status, toggle }
}
