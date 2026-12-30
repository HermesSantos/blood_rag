export type SseEvent = {
  event: string
  data: string
}

export async function* readSse(
  body: ReadableStream<Uint8Array>,
  signal?: AbortSignal,
): AsyncGenerator<SseEvent> {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  try {
    while (true) {
      if (signal?.aborted) {
        await reader.cancel()
        break
      }
      const { value, done } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      buffer = buffer.replace(/\r\n/g, '\n')

      let splitAt = buffer.indexOf('\n\n')
      while (splitAt !== -1) {
        const raw = buffer.slice(0, splitAt)
        buffer = buffer.slice(splitAt + 2)
        const parsed = parseSseBlock(raw)
        if (parsed) yield parsed
        splitAt = buffer.indexOf('\n\n')
      }
    }

    buffer += decoder.decode()
    const tail = parseSseBlock(buffer.replace(/\r\n/g, '\n'))
    if (tail) yield tail
  } finally {
    reader.releaseLock()
  }
}

function parseSseBlock(raw: string): SseEvent | null {
  const lines = raw.split('\n')
  let event = 'message'
  const data: string[] = []

  for (const line of lines) {
    if (!line || line.startsWith(':')) continue
    if (line.startsWith('event:')) {
      event = line.slice(6).trim()
      continue
    }
    if (line.startsWith('data:')) {
      data.push(line.slice(5).replace(/^ /, ''))
    }
  }

  if (data.length === 0) return null
  return { event, data: data.join('\n') }
}
