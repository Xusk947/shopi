export type ToolCall = {
  name: string
  input?: string
  result?: string
  agent?: 'design' | 'product' | 'general' | 'unknown'
}

export type ChatMessage = {
  id: string
  role: 'user' | 'assistant'
  content: string
  imageIds?: string[]
  /** Shown as a block above tool calls and content when present. */
  plan?: string
  toolCalls?: ToolCall[]
  createdAt: number
}

export type StoredChat = {
  id: string
  sessionId: string
  title: string
  messages: ChatMessage[]
  updatedAt: number
}
