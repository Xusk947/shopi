/**
 * Chat WebSocket client for chatbot service.
 *
 * Connects to GET /chatbot/ws. Auth via cookie (encore_token) or same-origin.
 * All messages are envelopes: { event: string, payload: unknown }.
 *
 * Client → server: list_chats, load_chat, send_message, ping
 * Server → client: chat_list, chat_created, history, text_chunk, done, tool_start, tool_result, error
 */

export function getApiBase(): string {
  if (typeof window === 'undefined') return 'http://localhost:4000'
  return process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:4000'
}

function getWsBase(): string {
  return getApiBase().replace(/^http/, 'ws')
}

/** WebSocket URL for chatbot. No query params; auth via cookie (same-origin). */
export function getChatWsUrl(): string {
  return `${getWsBase()}/chatbot/ws`
}

export function getChatImageUrl(mediaId: string): string {
  return `${getApiBase()}/cdn/${mediaId}`
}

/** CDN URL with size/fit params -  backend serves resized image (smaller file). */
export function getCdnImageUrl(
  mediaId: string,
  options?: { w?: number; h?: number; fit?: 'cover' | 'contain' | 'fill' }
): string {
  const base = `${getApiBase()}/cdn/${mediaId}`
  if (!options?.w && !options?.h) return base
  const params = new URLSearchParams()
  if (options.w) params.set('w', String(options.w))
  if (options.h) params.set('h', String(options.h))
  if (options.fit) params.set('fit', options.fit)
  return `${base}?${params.toString()}`
}

//   Client → Server events & payloads  - 

export const WS_EVENT = {
  LIST_CHATS: 'list_chats',
  CREATE_CHAT: 'create_chat',
  LOAD_CHAT: 'load_chat',
  SEND_MESSAGE: 'send_message',
  PING: 'ping',
} as const

export type ListChatsPayload = { shop_id: string }
export type CreateChatPayload = { shop_id: string; title?: string }
export type LoadChatPayload = { chat_id: string }
export type SendMessagePayload = {
  chat_id: string
  content: string
  shop_id?: string
  image_ids?: string[]
  page_context?: {
    type: 'theme_editor' | 'product_editor'
    route?: string // for theme editor
    product_id?: string // for product editor
  }
}

export type ClientEnvelope =
  | { event: 'list_chats'; payload: ListChatsPayload }
  | { event: 'load_chat'; payload: LoadChatPayload }
  | { event: 'send_message'; payload: SendMessagePayload }
  | { event: 'ping'; payload?: unknown }

//   Server → Client events & payloads  - 

export const WS_SERVER_EVENT = {
  CHAT_LIST: 'chat_list',
  CHAT_CREATED: 'chat_created',
  HISTORY: 'history',
  TEXT_CHUNK: 'text_chunk',
  DONE: 'done',
  AGENT_STEP: 'agent_step',
  TOOL_START: 'tool_start',
  TOOL_RESULT: 'tool_result',
  ERROR: 'error',
} as const

export type ChatListItem = {
  id: string
  shop_id: string
  title: string
  updated_at: string
}

export type ChatListPayload = { chats: ChatListItem[] }
export type ChatCreatedPayload = { id: string; shop_id: string; title: string }

export type HistoryToolCall = {
  name: string
  input?: string
  result?: string
}

export type HistoryMessage = {
  id: string
  role: string
  content: string
  image_ids?: string[]
  tool_calls?: HistoryToolCall[]
  created_at: string
}

export type HistoryPayload = { messages: HistoryMessage[] }
export type TextChunkPayload = { text: string }
export type DonePayload = { tasks_completed?: number }
export type AgentStepPayload = { agent: string; task: string }
export type ToolStartPayload = {
  tool_name: string
  input?: string
  agent_type?: 'design' | 'product' | 'general' | 'unknown'
}
export type ToolResultPayload = {
  tool_name: string
  output?: string
  agent_type?: 'design' | 'product' | 'general' | 'unknown'
}
export type ErrorPayload = { message: string }

export type ServerEnvelope = {
  event: string
  payload: unknown
}

/** Parse incoming WebSocket message as server envelope. */
export function parseServerEnvelope(data: string): ServerEnvelope | null {
  try {
    const raw = JSON.parse(data) as { event?: string; payload?: unknown }
    if (typeof raw?.event !== 'string') return null
    return { event: raw.event, payload: raw.payload ?? null }
  } catch {
    return null
  }
}

/** Build and send client envelope. */
export function sendEnvelope(
  ws: WebSocket,
  event: ClientEnvelope['event'],
  payload: unknown
): void {
  if (ws.readyState !== WebSocket.OPEN) return
  ws.send(JSON.stringify({ event, payload: payload ?? {} }))
}
