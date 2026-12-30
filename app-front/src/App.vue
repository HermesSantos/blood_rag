<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { chatStream } from '@/api/client'
import { renderMarkdown } from '@/markdown'
import type { ChatMessage, ChatTurn, Hit } from '@/types'

const draft = ref('')
const sending = ref(false)
const messages = ref<ChatMessage[]>([])
const scroller = ref<HTMLElement | null>(null)
const abort = ref<AbortController | null>(null)

const history = computed<ChatTurn[]>(() =>
  messages.value
    .filter((msg) => !msg.pending && !msg.error && msg.content.trim())
    .map((msg) => ({ role: msg.role, content: msg.content })),
)

function uid(): string {
  return `${Date.now()}-${Math.random().toString(16).slice(2)}`
}

function sourceLabel(hit: Hit): string {
  if (hit.heading) return hit.heading
  if (hit.title) return hit.title
  return hit.source_path
}

function uniqueSources(hits: Hit[]): Hit[] {
  const seen = new Set<string>()
  const out: Hit[] = []
  for (const hit of hits) {
    const key = `${hit.source_path}::${hit.heading || hit.title}`
    if (seen.has(key)) continue
    seen.add(key)
    out.push(hit)
  }
  return out
}

async function scrollToEnd() {
  await nextTick()
  const el = scroller.value
  if (el) el.scrollTop = el.scrollHeight
}

async function send() {
  const message = draft.value.trim()
  if (!message || sending.value) return

  draft.value = ''
  sending.value = true
  const prior = history.value

  messages.value.push(
    {
      id: uid(),
      role: 'user',
      content: message,
      sources: [],
      pending: false,
    },
    {
      id: uid(),
      role: 'assistant',
      content: '',
      sources: [],
      pending: true,
    },
  )
  const current = messages.value[messages.value.length - 1]
  if (!current) return
  await scrollToEnd()

  const controller = new AbortController()
  abort.value = controller

  try {
    await chatStream(
      message,
      prior,
      {
        onSources(hits) {
          current.sources = uniqueSources(hits)
        },
        onToken(token) {
          current.content += token
          void scrollToEnd()
        },
      },
      controller.signal,
    )
    if (!current.content.trim()) {
      current.content = 'Não encontrei uma resposta para isso.'
    }
  } catch {
    if (controller.signal.aborted) {
      current.content = current.content || 'Resposta interrompida.'
    } else {
      current.error = 'Não foi possível responder agora.'
    }
  } finally {
    current.pending = false
    sending.value = false
    abort.value = null
    await scrollToEnd()
  }
}

function stop() {
  abort.value?.abort()
}

function onKey(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    void send()
  }
}

watch(
  () => messages.value.length,
  () => {
    void scrollToEnd()
  },
)
</script>

<template>
  <div class="shell">
    <header class="top">
      <div class="brand">
        <span class="mark" />
        <strong>Blood</strong>
      </div>
    </header>

    <main>
      <div ref="scroller" class="messages">
        <div v-if="messages.length === 0" class="empty">
          <h1>Pergunte sobre a linguagem Blood.</h1>
        </div>

        <article v-for="msg in messages" :key="msg.id" class="bubble" :class="msg.role">
          <span class="who">{{ msg.role === 'user' ? 'Você' : 'Blood' }}</span>
          <div
            v-if="msg.role === 'assistant' && msg.content"
            class="md"
            v-html="renderMarkdown(msg.content)"
          />
          <p v-else-if="msg.role === 'user'">{{ msg.content }}</p>
          <p v-else-if="msg.pending" class="pending">Respondendo…</p>
          <p v-if="msg.error" class="error">{{ msg.error }}</p>

          <ul v-if="msg.role === 'assistant' && msg.sources.length" class="sources">
            <li v-for="hit in msg.sources" :key="hit.id">
              <a
                v-if="hit.source_url"
                :href="hit.source_url"
                target="_blank"
                rel="noopener noreferrer"
              >
                {{ sourceLabel(hit) }}
              </a>
              <span v-else>{{ sourceLabel(hit) }}</span>
              <small>{{ hit.source_path }}</small>
            </li>
          </ul>
        </article>
      </div>

      <form class="composer" @submit.prevent="send">
        <textarea
          v-model="draft"
          rows="2"
          placeholder="Escreva sua pergunta…"
          :disabled="sending"
          @keydown="onKey"
        />
        <button v-if="sending" type="button" class="ghost" @click="stop">Parar</button>
        <button v-else type="submit" :disabled="!draft.trim()">Enviar</button>
      </form>
    </main>
  </div>
</template>

<style scoped>
.shell {
  height: 100%;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
}

.top {
  padding: 0.95rem 1.2rem;
  border-bottom: 1px solid var(--line);
}

.brand {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.mark {
  width: 0.8rem;
  height: 0.8rem;
  background: var(--accent);
}

main {
  min-height: 0;
  display: grid;
  grid-template-rows: minmax(0, 1fr) auto;
}

.messages {
  overflow: auto;
  padding: 1.3rem 1.2rem 0.6rem;
}

.messages:has(.empty) {
  display: flex;
  flex-direction: column;
}

.empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  max-width: 36rem;
  margin: 0 auto;
  text-align: center;
}

.empty h1 {
  margin: 0;
  font-size: clamp(1.5rem, 3vw, 2.1rem);
  font-weight: 560;
  line-height: 1.2;
}

.bubble {
  margin: 0 auto 1.15rem;
  max-width: 46rem;
}

.bubble.user {
  margin-left: auto;
}

.who {
  display: block;
  margin-bottom: 0.3rem;
  font-size: 0.72rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--muted);
}

.bubble p,
.md {
  margin: 0;
  line-height: 1.6;
}

.bubble.user p {
  background: var(--user);
  padding: 0.7rem 0.85rem;
}

.pending,
.error {
  color: var(--muted);
}

.error {
  color: #f0a3a3;
}

.sources {
  list-style: none;
  margin: 0.85rem 0 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
}

.sources li {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
}

.sources a,
.sources span {
  color: var(--accent);
  text-decoration: none;
  font-size: 0.92rem;
}

.sources small {
  color: var(--muted);
  font-family: var(--mono);
  font-size: 0.72rem;
}

.composer {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 0.7rem;
  max-width: 46rem;
  width: calc(100% - 2.4rem);
  margin: 0 auto 1.1rem;
}

textarea {
  resize: none;
  border: 1px solid var(--line);
  background: var(--surface);
  color: var(--text);
  padding: 0.75rem 0.85rem;
  font: inherit;
  min-height: 3.4rem;
}

.composer button {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: #fff;
  min-width: 6rem;
  padding: 0.5rem 0.8rem;
  cursor: pointer;
}

.composer button.ghost {
  background: transparent;
  color: var(--text);
  border-color: var(--line);
}

.composer button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.md :deep(p),
.md :deep(ul),
.md :deep(pre),
.md :deep(h1),
.md :deep(h2),
.md :deep(h3) {
  margin: 0 0 0.75rem;
}

.md :deep(pre) {
  background: #0a0909;
  border: 1px solid var(--line);
  padding: 0.75rem 0.85rem;
  overflow: auto;
  font-family: var(--mono);
  font-size: 0.82rem;
}

.md :deep(code) {
  font-family: var(--mono);
  font-size: 0.86em;
}

.md :deep(a) {
  color: var(--accent);
}

@media (max-width: 720px) {
  .composer {
    grid-template-columns: 1fr;
  }
}
</style>
