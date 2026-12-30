function escapeHtml(value: string): string {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
}

function safeHref(href: string): string | null {
  try {
    const url = new URL(href, 'https://example.invalid')
    if (url.protocol === 'http:' || url.protocol === 'https:') return href
  } catch {
    return null
  }
  return null
}

function renderInline(text: string): string {
  let out = escapeHtml(text)
  out = out.replace(/`([^`]+)`/g, '<code>$1</code>')
  out = out.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  out = out.replace(/(^|[^*])\*([^*]+)\*/g, '$1<em>$2</em>')
  out = out.replace(/\[([^\]]+)\]\(([^)]+)\)/g, (_match, label: string, href: string) => {
    const safe = safeHref(href)
    if (!safe) return label
    return `<a href="${escapeHtml(safe)}" target="_blank" rel="noopener noreferrer">${label}</a>`
  })
  return out
}

export function renderMarkdown(source: string): string {
  const fences = source.split(/```/)
  const html: string[] = []

  for (let i = 0; i < fences.length; i++) {
    const chunk = fences[i] ?? ''
    if (i % 2 === 1) {
      const newline = chunk.indexOf('\n')
      const lang = newline === -1 ? '' : chunk.slice(0, newline).trim()
      const code = newline === -1 ? chunk : chunk.slice(newline + 1)
      const langClass = lang ? ` class="lang-${escapeHtml(lang)}"` : ''
      html.push(`<pre><code${langClass}>${escapeHtml(code.replace(/\n$/, ''))}</code></pre>`)
      continue
    }

    const blocks = chunk.split(/\n{2,}/)
    for (const block of blocks) {
      const trimmed = block.trim()
      if (!trimmed) continue

      const heading = /^(#{1,3})\s+(.+)$/.exec(trimmed)
      if (heading?.[1] && heading[2] && !trimmed.includes('\n')) {
        const level = heading[1].length
        html.push(`<h${level}>${renderInline(heading[2])}</h${level}>`)
        continue
      }

      const lines = trimmed.split('\n')
      const isList = lines.every((line) => /^[-*]\s+/.test(line.trim()) || line.trim() === '')
      if (isList) {
        const items = lines
          .map((line) => line.trim())
          .filter(Boolean)
          .map((line) => `<li>${renderInline(line.replace(/^[-*]\s+/, ''))}</li>`)
          .join('')
        html.push(`<ul>${items}</ul>`)
        continue
      }

      html.push(`<p>${lines.map((line) => renderInline(line)).join('<br>')}</p>`)
    }
  }

  return html.join('')
}
