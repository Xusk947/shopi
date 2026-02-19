'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import type { ChangeEvent } from 'react'
import { getChatWsUrl } from '@/lib/chat-ws'
import type { IncomingEvent, ChatTurn } from '@/lib/chat-ws'
import Client, { Local } from '@/lib/client'
import {
  loadChats,
  saveChatsToStorage,
  generateId,
  truncateTitle,
  MAX_CHAT_IMAGES,
  MAX_TITLE_LEN,
} from './storage'
import type { StoredChat, ChatMessage, ToolCall } from './types'

function getTokenFromCookie(): string {
  if (typeof document === 'undefined') return ''
  const m = document.cookie.match(/encore_token=([^;]+)/)
  return m ? decodeURIComponent(m[1].trim()) : ''
}

/** Derive page context from pathname for AI (e.g. product page → product_id). */
function getPageContext (pathname: string): { pageType: string; pageProductId?: string } {
  if (!pathname) return { pageType: '' }
  const productMatch = pathname.match(/\/dashboard\/[^/]+\/products\/([^/]+)/)
  if (productMatch) return { pageType: 'product', pageProductId: productMatch[1] }
  if (/\/dashboard\/[^/]+\/products\/?$/.test(pathname)) return { pageType: 'products' }
  return { pageType: '' }
}

export function useChat(shopId: string, pathname?: string) {
  const [open, setOpen] = useState(false)
  const [chats, setChats] = useState<StoredChat[]>(() => loadChats(shopId))
  const [activeId, setActiveId] = useState<string | null>(null)
  const [input, setInput] = useState('')
  const [pendingImageIds, setPendingImageIds] = useState<string[]>([])
  const [uploadingImages, setUploadingImages] = useState(false)
  const [streaming, setStreaming] = useState(false)
  const [streamingContent, setStreamingContent] = useState('')
  const [streamingToolCalls, setStreamingToolCalls] = useState<Array<{ name: string; input?: string; result?: string }>>([])

  const wsRef = useRef<WebSocket | null>(null)
  const streamMsgIdRef = useRef<string | null>(null)
  const toolCallsRef = useRef<ToolCall[]>([])
  const scrollContainerRef = useRef<HTMLDivElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)

  // Keep a stable ref to chats for effects that shouldn't re-run on every chat change
  const chatsRef = useRef(chats)
  useEffect(() => { chatsRef.current = chats }, [chats])

  const activeChat = activeId ? (chats.find(c => c.id === activeId) ?? null) : null

  const prevOpenRef = useRef(false)

  // Reload chats when shop context changes
  useEffect(() => {
    setChats(loadChats(shopId))
    setActiveId(null)
  }, [shopId])

  // When panel opens, re-read chats from localStorage so old chats are shown
  useEffect(() => {
    if (open) {
      const stored = loadChats(shopId)
      setChats(stored)
      chatsRef.current = stored
    }
  }, [open, shopId])

  // Auto-select most recent chat only when panel first opens (not when user clicks "new chat")
  useEffect(() => {
    const justOpened = open && !prevOpenRef.current
    prevOpenRef.current = open
    if (!justOpened || activeId != null) return
    const latest = chatsRef.current
    if (latest.length > 0) {
      setActiveId(latest[0].id)
    }
  }, [open, activeId])

  // Scroll messages to bottom on new content
  useEffect(() => {
    const el = scrollContainerRef.current
    if (!el) return
    el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
  }, [activeChat?.messages?.length, streamingContent])

  const persistChats = useCallback((next: StoredChat[]) => {
    setChats(next)
    saveChatsToStorage(shopId, next)
  }, [shopId])

  const ensureWs = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) return wsRef.current
    const sessionId = activeChat?.sessionId ?? ''
    const url = getChatWsUrl({ shopId: shopId || undefined, sessionId: sessionId || undefined })
    const ws = new WebSocket(url)
    wsRef.current = ws
    return ws
  }, [shopId, activeChat?.sessionId])

  // Reconnect WebSocket when switching chats
  useEffect(() => {
    if (!open || !activeId) return
    const chat = chats.find(c => c.id === activeId)
    if (!chat?.sessionId) return
    const url = getChatWsUrl({ shopId: shopId || undefined, sessionId: chat.sessionId })
    const ws = new WebSocket(url)
    wsRef.current = ws
    return () => {
      ws.close()
      wsRef.current = null
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, activeId, shopId])

  const uploadChatImages = useCallback(async (files: File[]): Promise<string[]> => {
    if (!shopId || files.length === 0) return []
    const token = getTokenFromCookie()
    if (!token) return []
    const client = new Client(Local, { auth: token })
    const ids: string[] = []
    const maxTotal = MAX_CHAT_IMAGES - pendingImageIds.length
    const toUpload = files.slice(0, Math.min(maxTotal, 10))
    setUploadingImages(true)
    for (const file of toUpload) {
      if (!file.type.startsWith('image/')) continue
      try {
        const { upload_url: uploadUrl, session_id: sessionId } = await client.media.CreateUploadURL({
          shop_id: shopId,
          filename: file.name,
          mime_type: file.type,
          file_size: file.size,
        })
        const putRes = await fetch(uploadUrl, { method: 'PUT', body: file, headers: { 'Content-Type': file.type } })
        if (!putRes.ok) continue
        const { media } = await client.media.CompleteUpload({
          session_id: sessionId,
          original_filename: file.name,
          alt_text: file.name,
        })
        if (media?.id) ids.push(media.id)
      } catch {
        // skip failed uploads
      }
    }
    setUploadingImages(false)
    return ids
  }, [shopId, pendingImageIds.length])

  const addImagesToChat = useCallback((e: ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(e.target.files ?? [])
    e.target.value = ''
    if (files.length === 0) return
    uploadChatImages(files).then(ids => {
      setPendingImageIds(prev => prev.concat(ids).slice(0, MAX_CHAT_IMAGES))
    })
  }, [uploadChatImages])

  const removePendingImage = useCallback((mediaId: string) => {
    setPendingImageIds(prev => prev.filter(id => id !== mediaId))
  }, [])

  const sendMessage = useCallback(() => {
    const text = input.trim()
    const hasImages = pendingImageIds.length > 0
    if ((!text && !hasImages) || streaming) return

    let chat: StoredChat
    let isNew = false
    if (activeId) {
      const existing = chats.find(c => c.id === activeId)
      if (existing) {
        // Spread messages array to avoid mutating stored state
        chat = { ...existing, messages: [...existing.messages] }
      } else {
        isNew = true
        chat = { id: generateId(), sessionId: generateId(), title: text ? truncateTitle(text) : 'Изображения', messages: [], updatedAt: Date.now() }
      }
    } else {
      isNew = true
      chat = { id: generateId(), sessionId: generateId(), title: text ? truncateTitle(text) : 'Изображения', messages: [], updatedAt: Date.now() }
    }

    const imageIdsToSend = [...pendingImageIds]
    setPendingImageIds([])

    const userMsg: ChatMessage = {
      id: generateId(),
      role: 'user',
      content: text || '',
      imageIds: imageIdsToSend.length > 0 ? imageIdsToSend : undefined,
      createdAt: Date.now(),
    }
    chat.messages.push(userMsg)
    chat.updatedAt = Date.now()

    if (isNew) {
      persistChats([chat, ...chats])
      setActiveId(chat.id)
    } else {
      persistChats(chats.map(c => c.id === chat.id ? chat : c))
    }

    setInput('')
    setStreaming(true)
    setStreamingContent('')
    toolCallsRef.current = []
    setStreamingToolCalls([])

    const ws = ensureWs()
    const history: ChatTurn[] = chat.messages
      .slice(0, -1)
      .map(m => ({ role: m.role, content: m.content }))

    const pageCtx = getPageContext(pathname ?? '')
    const handleOpen = () => {
      ws.send(JSON.stringify({
        message: text,
        image_ids: imageIdsToSend.length > 0 ? imageIdsToSend : undefined,
        shop_id: shopId || undefined,
        session_id: chat.sessionId,
        provider: 'gemini',
        history: history.length > 0 ? history : undefined,
        page_type: pageCtx.pageType || undefined,
        page_product_id: pageCtx.pageProductId || undefined,
      }))
    }

    if (ws.readyState === WebSocket.OPEN) {
      handleOpen()
    } else {
      ws.addEventListener('open', handleOpen, { once: true })
    }

    const fullChunks: string[] = []
    const chatIdForResponse = chat.id

    const onMessage = (e: MessageEvent) => {
      try {
        const data = JSON.parse(e.data) as IncomingEvent

        if (data.type === 'session' && data.payload?.session_id) {
          setChats(prev => {
            const next = prev.map(c =>
              c.id === chatIdForResponse ? { ...c, sessionId: data.payload!.session_id as string } : c
            )
            saveChatsToStorage(shopId, next)
            return next
          })
        }

        if (data.type === 'text_chunk' && data.message) {
          fullChunks.push(data.message)
          setStreamingContent(fullChunks.join(''))
        }

        if (data.type === 'tool_start') {
          const name = (data.message ?? data.payload?.tool ?? '').toString()
          const input = typeof data.payload?.input === 'string' ? data.payload.input : undefined
          toolCallsRef.current = [...toolCallsRef.current, { name, input }]
          setStreamingToolCalls([...toolCallsRef.current])
        }

        if (data.type === 'tool_result') {
          const result = (data.message ?? data.payload?.result ?? '').toString()
          if (toolCallsRef.current.length) {
            toolCallsRef.current[toolCallsRef.current.length - 1] = {
              ...toolCallsRef.current[toolCallsRef.current.length - 1],
              result,
            }
            setStreamingToolCalls([...toolCallsRef.current])
          }
        }

        if (data.type === 'entity_updated' && data.payload?.entity && data.payload?.id) {
          if (typeof window !== 'undefined') {
            window.dispatchEvent(new CustomEvent('chat-entity-updated', {
              detail: { entity: data.payload.entity as string, id: data.payload.id as string },
            }))
          }
        }

        if (data.type === 'response') {
          ws.removeEventListener('message', onMessage)
          setStreaming(false)
          const full = (data.message ?? fullChunks.join('')).trim()
          const savedToolCalls = toolCallsRef.current.length ? [...toolCallsRef.current] : undefined
          toolCallsRef.current = []
          setStreamingToolCalls([])
          if (full || savedToolCalls?.length) {
            const assistantMsg: ChatMessage = {
              id: streamMsgIdRef.current ?? generateId(),
              role: 'assistant',
              content: full,
              toolCalls: savedToolCalls,
              createdAt: Date.now(),
            }
            setChats(prev => {
              const updated = prev.map(c => {
                if (c.id !== chatIdForResponse) return c
                const msgs = [...c.messages, assistantMsg]
                let title = c.title
                if (c.messages.length === 1 && c.messages[0].role === 'user') {
                  const firstLine = full.split('\n')[0]?.trim()
                  if (firstLine && firstLine.length <= MAX_TITLE_LEN) title = firstLine
                  else if (firstLine) title = firstLine.slice(0, MAX_TITLE_LEN) + '…'
                }
                return { ...c, messages: msgs, title, updatedAt: Date.now() }
              })
              saveChatsToStorage(shopId, updated)
              return updated
            })
          } else {
            setStreamingToolCalls([])
          }
          setStreamingContent('')
        }

        if (data.type === 'error') {
          ws.removeEventListener('message', onMessage)
          setStreaming(false)
          toolCallsRef.current = []
          setStreamingToolCalls([])
          const errMsg: ChatMessage = {
            id: generateId(),
            role: 'assistant',
            content: `Ошибка: ${data.message ?? 'Unknown'}`,
            createdAt: Date.now(),
          }
          setChats(prev => {
            const updated = prev.map(c =>
              c.id === chatIdForResponse
                ? { ...c, messages: [...c.messages, errMsg], updatedAt: Date.now() }
                : c
            )
            saveChatsToStorage(shopId, updated)
            return updated
          })
          setStreamingContent('')
        }
      } catch {}
    }

    streamMsgIdRef.current = generateId()
    ws.addEventListener('message', onMessage)
  }, [input, streaming, activeId, chats, shopId, pendingImageIds, pathname, persistChats, ensureWs])

  const switchChat = useCallback((id: string | null) => {
    setActiveId(id)
    setStreamingContent('')
    setStreaming(false)
    toolCallsRef.current = []
    setStreamingToolCalls([])
  }, [])

  const newChat = useCallback(() => {
    setActiveId(null)
    setInput('')
    setPendingImageIds([])
    setStreamingContent('')
    setStreaming(false)
  }, [])

  return {
    open,
    setOpen,
    chats,
    activeChat,
    activeId,
    input,
    setInput,
    pendingImageIds,
    uploadingImages,
    streaming,
    streamingContent,
    streamingToolCalls,
    scrollContainerRef,
    fileInputRef,
    sendMessage,
    newChat,
    switchChat,
    addImagesToChat,
    removePendingImage,
  }
}
