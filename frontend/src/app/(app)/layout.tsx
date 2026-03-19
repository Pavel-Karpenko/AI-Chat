'use client'
import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import { tokenStore } from '@/lib/auth'
import { apiFetch } from '@/lib/api'
import { TokensResp } from '@/types'
import { Sidebar } from '@/components/layout/Sidebar'

// Глобальный флаг — чтобы не делать двойной refresh при StrictMode
let refreshing: Promise<void> | null = null

export default function AppLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter()
  const [ready, setReady] = useState(false)

  useEffect(() => {
    const refresh = localStorage.getItem('refresh_token')

    // Если токен уже в памяти (SPA-навигация без перезагрузки) — сразу готово
    if (tokenStore.get()) {
      setReady(true)
      return
    }

    // Нет refresh токена — на логин
    if (!refresh) {
      router.push('/login')
      return
    }

    // Один refresh на всю вкладку
    if (!refreshing) {
      refreshing = apiFetch<TokensResp>('/api/v1/auth/refresh', {
        method: 'POST',
        body: JSON.stringify({ refresh_token: refresh }),
      })
        .then((data) => {
          tokenStore.set(data.access_token)
          localStorage.setItem('refresh_token', data.refresh_token)
        })
        .catch(() => {
          tokenStore.clear()
          localStorage.removeItem('refresh_token')
          router.push('/login')
        })
        .finally(() => { refreshing = null })
    }

    refreshing.then(() => {
      if (tokenStore.get()) setReady(true)
    })
  }, [router])

  useEffect(() => {
    const agentId = process.env.NEXT_PUBLIC_ELEVENLABS_AGENT_ID
    if (!agentId) return
    const s = document.createElement('script')
    s.src = 'https://elevenlabs.io/convai-widget/index.js'
    s.async = true
    document.body.appendChild(s)
    return () => { document.body.removeChild(s) }
  }, [])

  if (!ready) {
    return (
      <div className="flex h-screen items-center justify-center bg-gray-900 text-gray-400">
        Загрузка...
      </div>
    )
  }

  return (
    <div className="flex h-screen">
      <Sidebar />
      <main className="flex-1 flex flex-col overflow-hidden">
        {children}
      </main>
      {process.env.NEXT_PUBLIC_ELEVENLABS_AGENT_ID && (
        <elevenlabs-convai agent-id={process.env.NEXT_PUBLIC_ELEVENLABS_AGENT_ID} />
      )}
    </div>
  )
}
