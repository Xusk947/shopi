/**
 * WebSocket chat API (orchestrator).
 *
 * Encore gen client exposes /ai/chat/ws as GET → Promise<Response> (fetch), not a real WebSocket.
 * For streaming we use native WebSocket; this module builds the WS URL from the same base as the API.
 * Base URL: NEXT_PUBLIC_API_URL or http://localhost:4000 (must match Client target, e.g. Local in client.ts).
 *
 * Raw endpoint: GET /ai/chat/ws?shop_id=&session_id=
 * Client sends: { message, shop_id?, session_id?, provider?, model?, history? }
 * Server sends: session | text_chunk | response | tool_start | tool_result | error
 */

import { Local } from "./client"

function getApiBase (): string {
  return typeof window !== 'undefined'
    ? (process.env.NEXT_PUBLIC_API_URL || 'http://localhost:4000')
    : 'http://localhost:4000'
}

function getWsBase (): string {
  return getApiBase().replace(/^http/, 'ws')
}

export function getChatImageUrl (mediaId: string): string {
  return `${getApiBase()}/cdn/${mediaId}`
}

export function getChatWsUrl (params: { shopId?: string, sessionId?: string }): string {
  const u = new URL('/ai/chat/ws', getWsBase())
  if (params.shopId) u.searchParams.set('shop_id', params.shopId)
  if (params.sessionId) u.searchParams.set('session_id', params.sessionId)
  return u.toString()
}

export type ChatTurn = { role: 'user' | 'assistant'; content: string }

export type OutgoingEvent = {
  message: string
  image_ids?: string[]
  shop_id?: string
  session_id?: string
  provider?: string
  model?: string
  history?: ChatTurn[]
  page_type?: string
  page_product_id?: string
}

export type IncomingEvent = {
  type: 'session' | 'text_chunk' | 'response' | 'tool_start' | 'tool_result' | 'entity_updated' | 'error'
  message?: string
  success?: boolean
  payload?: { session_id?: string; shop_id?: string; entity?: string; id?: string; [key: string]: unknown }
}
