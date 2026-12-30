import type { ChatTurn, Hit } from '@/types'
import { apiUrl, parseError } from './http'
import { readSse } from './sse'

export type ChatStreamHandlers = {
  onSources?: (hits: Hit[]) => void
  onToken?: (text: string) => void
  onDone?: () => void
}

export async function chatStream(
  message: string,
  history: ChatTurn[],
  handlers: ChatStreamHandlers,
  signal?: AbortSignal,
): Promise<void> {
  const res = await fetch(apiUrl('/api/chat'), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ message, history, stream: true }),
    signal,
  })

  if (!res.ok) throw await parseError(res)
  if (!res.body) throw new Error('resposta sem stream')

  for await (const event of readSse(res.body, signal)) {
    if (event.event === 'sources') {
      handlers.onSources?.(JSON.parse(event.data) as Hit[])
      continue
    }
    if (event.event === 'token') {
      const payload = JSON.parse(event.data) as { text?: string }
      if (payload.text) handlers.onToken?.(payload.text)
      continue
    }
    if (event.event === 'error') {
      const payload = JSON.parse(event.data) as { error?: string }
      throw new Error(payload.error || 'erro no chat')
    }
    if (event.event === 'done') {
      handlers.onDone?.()
      return
    }
  }
}
