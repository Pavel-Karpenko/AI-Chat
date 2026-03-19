'use client'
import { useCallback } from 'react'

export function usePageContext() {
  const capture = useCallback((): string => {
    if (typeof window === 'undefined') return ''

    const parts: string[] = []

    // Title
    if (document.title) parts.push(`Заголовок: ${document.title}`)

    // Meta description
    const metaDesc = document.querySelector<HTMLMetaElement>('meta[name="description"]')
    if (metaDesc?.content) parts.push(`Описание: ${metaDesc.content}`)

    // H1–H3 headings
    const headings = Array.from(document.querySelectorAll('h1, h2, h3'))
      .map((h) => h.textContent?.trim())
      .filter(Boolean)
    if (headings.length > 0) parts.push(`Заголовки: ${headings.join(' | ')}`)

    // Main text (truncated)
    const bodyText = (document.body.innerText || '').replace(/\s+/g, ' ').trim().slice(0, 2000)
    if (bodyText) parts.push(`Текст страницы:\n${bodyText}`)

    return parts.join('\n')
  }, [])

  return { capture }
}
