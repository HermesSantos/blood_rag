export type Hit = {
  id: number
  source_path: string
  source_url: string
  title: string
  heading: string
  content: string
  score: number
}

export type ChatTurn = {
  role: 'user' | 'assistant' | string
  content: string
}

export type ChatMessage = {
  id: string
  role: 'user' | 'assistant'
  content: string
  sources: Hit[]
  pending: boolean
  error?: string
}
