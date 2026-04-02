'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import type { ChangeEvent } from 'react'
import {
  getChatWsUrl,
  sendEnvelope,
  parseServerEnvelope,
  WS_EVENT,
  WS_SERVER_EVENT,
} from '@/lib/chat-ws'
import type {
  ChatListItem,
  HistoryMessage,
  SendMessagePayload,
  TextChunkPayload,
  AgentStepPayload,
  ToolStartPayload,
  ToolResultPayload,
  ErrorPayload,
} from '@/lib/chat-ws'
import { api } from '@/lib/api'
import {
  loadChats,
  saveChatsToStorage,
  generateId,
  truncateTitle,
  MAX_CHAT_IMAGES,
  MAX_TITLE_LEN,
} from './storage'
import type { StoredChat, ChatMessage, ToolCall } from './types'
import { extractPlanFromContent } from './chat-blocks'

function getTokenFromCookie(): string {
  if (typeof document === 'undefined') return ''
  const m = document.cookie.match(/encore_token=([^;]+)/)
  return m ? decodeURIComponent(m[1].trim()) : ''
}

function chatListItemToStored(item: ChatListItem): StoredChat {
  return {
    id: item.id,
    sessionId: item.id,
    title: item.title,
    messages: [],
    updatedAt: new Date(item.updated_at).getTime(),
  }
}

function historyMessageToChatMessage(m: HistoryMessage): ChatMessage {
  const toolCalls: ToolCall[] | undefined = m.tool_calls?.length
    ? m.tool_calls.map((tc) => ({
        name: tc.name,
        input: tc.input,
        result: tc.result,
        agent: inferAgentFromToolName(tc.name),
      }))
    : undefined
  return {
    id: m.id,
    role: m.role as 'user' | 'assistant',
    content: m.content,
    imageIds: m.image_ids,
    toolCalls,
    createdAt: new Date(m.created_at).getTime(),
  }
}

function inferAgentFromToolName(name: string): ToolCall['agent'] {
  if (!name) return 'unknown'
  const designPrefixes = [
    'theme_',
    'get_theme',
    'update_theme',
    'list_google_fonts',
    'suggest_palette',
    'generate_theme',
  ]
  if (designPrefixes.some((prefix) => name.startsWith(prefix) || name.includes(prefix))) {
    return 'design'
  }
  const productPrefixes = [
    'product',
    'variant',
    'option',
    'inventory',
    'collection',
    'category',
    'create_product',
    'update_product',
    'delete_product',
  ]
  if (productPrefixes.some((prefix) => name.includes(prefix))) return 'product'
  const generalPrefixes = ['shop_', 'media_', 'search_', 'knowledge', 'rag', 'get_upload_url']
  if (generalPrefixes.some((prefix) => name.includes(prefix))) return 'general'
  return 'unknown'
}

export function useChat(shopId: string) {
  const [open, setOpen] = useState(false)
  const [chats, setChats] = useState<StoredChat[]>(() => loadChats(shopId))
  const [activeId, setActiveId] = useState<string | null>(null)
  const [input, setInput] = useState('')
  const [pendingImageIds, setPendingImageIds] = useState<string[]>([])
  const [uploadingImages, setUploadingImages] = useState(false)
  const [streaming, setStreaming] = useState(false)
  const [thinking, setThinking] = useState(false)
  const [streamingContent, setStreamingContent] = useState('')
  const [streamingToolCalls, setStreamingToolCalls] = useState<
    Array<{ name: string; input?: string; result?: string; agent?: ToolCall['agent'] }>
  >([])
  const [streamingAgentSteps, setStreamingAgentSteps] = useState<
    Array<{ agent: string; task: string }>
  >([])
  const [loadingHistoryId, setLoadingHistoryId] = useState<string | null>(null)
  const [pageContext, setPageContext] = useState<SendMessagePayload['page_context']>()
  const [reconnectAttempt, setReconnectAttempt] = useState(0)
  const pendingHistoryChatIdRef = useRef<string | null>(null)

  const wsRef = useRef<WebSocket | null>(null)
  const closingRef = useRef(false)
  const reconnectTimeoutRef = useRef<number | null>(null)
  const streamMsgIdRef = useRef<string | null>(null)
  const toolCallsRef = useRef<ToolCall[]>([])
  const thinkingTimeoutRef = useRef<NodeJS.Timeout | null>(null)
  const scrollContainerRef = useRef<HTMLDivElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const chatsRef = useRef(chats)
  useEffect(() => {
    chatsRef.current = chats
  }, [chats])

  const activeChat = activeId ? chats.find((c) => c.id === activeId) ?? null : null
  const prevOpenRef = useRef(false)

  useEffect(() => {
    const stored = loadChats(shopId)
    queueMicrotask(() => {
      setChats(stored)
      setActiveId(null)
    })
  }, [shopId])

  useEffect(() => {
    if (open) {
      const stored = loadChats(shopId)
      chatsRef.current = stored
      queueMicrotask(() => setChats(stored))
    }
  }, [open, shopId])

  useEffect(() => {
    prevOpenRef.current = open
    // By default no chat is selected -  the new chat state is shown
  }, [open])

  useEffect(() => {
    const el = scrollContainerRef.current
    if (!el) return
    el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
  }, [activeChat?.messages?.length, streamingContent])

  const persistChats = useCallback(
    (next: StoredChat[]) => {
      setChats(next)
      saveChatsToStorage(shopId, next)
    },
    [shopId]
  )

  // Single WebSocket when panel is open; reconnect when connection drops (e.g. after HMR/refresh)
  useEffect(() => {
    if (!open || !shopId) return
    closingRef.current = false
    const url = getChatWsUrl()
    const ws = new WebSocket(url)
    wsRef.current = ws

    ws.onopen = () => {
      sendEnvelope(ws, WS_EVENT.LIST_CHATS, { shop_id: shopId })
    }

    ws.onclose = () => {
      wsRef.current = null
      if (!closingRef.current) {
        reconnectTimeoutRef.current = window.setTimeout(
          () => setReconnectAttempt((r) => r + 1),
          2000
        )
      }
    }

    return () => {
      closingRef.current = true
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current)
        reconnectTimeoutRef.current = null
      }
      if (thinkingTimeoutRef.current) {
        clearTimeout(thinkingTimeoutRef.current)
        thinkingTimeoutRef.current = null
      }
      ws.close()
      wsRef.current = null
    }
  }, [open, shopId, reconnectAttempt])

  // When chat list arrives, replace state with server data
  const handleChatList = useCallback(
    (items: ChatListItem[]) => {
      const next = items.map(chatListItemToStored)
      setChats(next)
      saveChatsToStorage(shopId, next)
    },
    [shopId]
  )

  // When user selects a chat, request history
  useEffect(() => {
    if (!open || !activeId || !wsRef.current || wsRef.current.readyState !== WebSocket.OPEN)
      return
    const chat = chats.find((c) => c.id === activeId)
    if (chat?.messages && chat.messages.length > 0) return // already loaded
    pendingHistoryChatIdRef.current = activeId
    sendEnvelope(wsRef.current, WS_EVENT.LOAD_CHAT, { chat_id: activeId })
    queueMicrotask(() => setLoadingHistoryId(activeId))
  }, [open, activeId, chats])

  const handleHistory = useCallback(
    (chatId: string, messages: HistoryMessage[]) => {
      setLoadingHistoryId((id) => (id === chatId ? null : id))
      pendingHistoryChatIdRef.current = null
      const msgs = messages.map(historyMessageToChatMessage)
      setChats((prev) =>
        prev.map((c) => (c.id === chatId ? { ...c, messages: msgs } : c))
      )
      saveChatsToStorage(
        shopId,
        chatsRef.current.map((c) =>
          c.id === chatId ? { ...c, messages: msgs } : c
        )
      )
    },
    [shopId]
  )

  const uploadChatImages = useCallback(
    async (files: File[]): Promise<string[]> => {
      if (!shopId || files.length === 0) return []
      const ids: string[] = []
      const maxTotal = MAX_CHAT_IMAGES - pendingImageIds.length
      const toUpload = files.slice(0, Math.min(maxTotal, 10))
      setUploadingImages(true)
      for (const file of toUpload) {
        if (!file.type.startsWith('image/')) continue
        try {
          const { upload_url: uploadUrl, session_id: sessionId } =
            await api.media.CreateUploadURL({
              shop_id: shopId,
              filename: file.name,
              mime_type: file.type,
              file_size: file.size,
            })
          const putRes = await fetch(uploadUrl, {
            method: 'PUT',
            body: file,
            headers: { 'Content-Type': file.type },
          })
          if (!putRes.ok) continue
          const { media } = await api.media.CompleteUpload({
            session_id: sessionId,
            original_filename: file.name,
            alt_text: file.name,
          })
          if (media?.id) ids.push(media.id)
        } catch {
          // skip
        }
      }
      setUploadingImages(false)
      return ids
    },
    [shopId, pendingImageIds.length]
  )

  const addImagesToChat = useCallback(
    (e: ChangeEvent<HTMLInputElement>) => {
      const files = Array.from(e.target.files ?? [])
      e.target.value = ''
      if (files.length === 0) return
      uploadChatImages(files).then((ids) => {
        setPendingImageIds((prev) => prev.concat(ids).slice(0, MAX_CHAT_IMAGES))
      })
    },
    [uploadChatImages]
  )

  const removePendingImage = useCallback((mediaId: string) => {
    setPendingImageIds((prev) => prev.filter((id) => id !== mediaId))
  }, [])

  useEffect(() => {
    const onContextUpdate = (e: CustomEvent<SendMessagePayload['page_context']>) => {
      setPageContext(e.detail)
    }
    window.addEventListener('chat-context-update', onContextUpdate as EventListener)
    return () => window.removeEventListener('chat-context-update', onContextUpdate as EventListener)
  }, [])

  const sendMessage = useCallback(() => {
    const text = input.trim()
    const hasImages = pendingImageIds.length > 0
    if ((!text && !hasImages) || streaming) return

    const ws = wsRef.current
    if (!ws || ws.readyState !== WebSocket.OPEN) return

    const imageIdsToSend = [...pendingImageIds]
    setPendingImageIds([])

    let chatIdForRequest: string
    let isNew = !activeId
    let optimisticChat: StoredChat

    if (activeId) {
      const existing = chats.find((c) => c.id === activeId)
      if (existing) {
        optimisticChat = { ...existing, messages: [...existing.messages] }
        chatIdForRequest = activeId
      } else {
        isNew = true
        optimisticChat = {
          id: generateId(),
          sessionId: generateId(),
          title: text ? truncateTitle(text) : 'Images',
          messages: [],
          updatedAt: Date.now(),
        }
        chatIdForRequest = 'new'
      }
    } else {
      optimisticChat = {
        id: generateId(),
        sessionId: generateId(),
        title: text ? truncateTitle(text) : 'Images',
        messages: [],
        updatedAt: Date.now(),
      }
      chatIdForRequest = 'new'
    }

    const userMsg: ChatMessage = {
      id: generateId(),
      role: 'user',
      content: text || '',
      imageIds: imageIdsToSend.length > 0 ? imageIdsToSend : undefined,
      createdAt: Date.now(),
    }
    optimisticChat.messages.push(userMsg)
    optimisticChat.updatedAt = Date.now()

    if (isNew) {
      persistChats([optimisticChat, ...chats])
      setActiveId(optimisticChat.id)
    } else {
      persistChats(
        chats.map((c) => (c.id === optimisticChat.id ? optimisticChat : c))
      )
    }

    setInput('')
    setStreaming(true)
    setThinking(true)
    if (typeof window !== 'undefined' && shopId) {
      window.dispatchEvent(new CustomEvent('chat-stream-start', { detail: { shopId } }))
    }
    setStreamingContent('')
    toolCallsRef.current = []
    setStreamingToolCalls([])
    setStreamingAgentSteps([])
    streamMsgIdRef.current = generateId()
    const chatIdForResponse = optimisticChat.id
    const streamingForChatIdRef = { current: chatIdForResponse }

    const payload: SendMessagePayload = {
      chat_id: chatIdForRequest,
      content: text || '',
      image_ids: imageIdsToSend.length > 0 ? imageIdsToSend : undefined,
      page_context: pageContext,
    }
    if (shopId) payload.shop_id = shopId
    sendEnvelope(ws, WS_EVENT.SEND_MESSAGE, payload)

    const fullChunks: string[] = []

    const onMessage = (e: MessageEvent) => {
      const env = parseServerEnvelope(e.data as string)
      if (!env) return

      switch (env.event) {
        case WS_SERVER_EVENT.CHAT_CREATED: {
          const p = env.payload as { id?: string; shop_id?: string; title?: string }
          const serverId = p?.id
          if (serverId) {
            streamingForChatIdRef.current = serverId
            setChats((prev) => {
              const next = prev.map((c) =>
                c.id === chatIdForResponse
                  ? {
                      ...c,
                      id: serverId,
                      sessionId: serverId,
                      title: p.title ?? c.title,
                    }
                  : c
              )
              saveChatsToStorage(shopId, next)
              return next
            })
            setActiveId(serverId)
          }
          break
        }

        case WS_SERVER_EVENT.AGENT_STEP: {
          const p = env.payload as AgentStepPayload
          if (p?.agent != null && p?.task != null) {
            setStreamingAgentSteps((prev) => [...prev, { agent: p.agent, task: p.task }])
          }
          break
        }

        case WS_SERVER_EVENT.TEXT_CHUNK: {
          const p = env.payload as TextChunkPayload
          const t = p?.text ?? ''
          if (t) {
            setThinking(false)
            if (thinkingTimeoutRef.current) {
              clearTimeout(thinkingTimeoutRef.current)
              thinkingTimeoutRef.current = null
            }
            fullChunks.push(t)
            setStreamingContent(fullChunks.join(''))
          }
          break
        }

        case WS_SERVER_EVENT.TOOL_START: {
          setThinking(false)
          if (thinkingTimeoutRef.current) {
            clearTimeout(thinkingTimeoutRef.current)
            thinkingTimeoutRef.current = null
          }
          const p = env.payload as ToolStartPayload
          const name = p?.tool_name ?? ''
          const inputVal = p?.input
          const agent = p?.agent_type ?? inferAgentFromToolName(name)
          toolCallsRef.current = [
            ...toolCallsRef.current,
            { name, input: inputVal, agent },
          ]
          setStreamingToolCalls([...toolCallsRef.current])
          break
        }

        case WS_SERVER_EVENT.TOOL_RESULT: {
          const p = env.payload as ToolResultPayload
          const result = p?.output ?? ''
          if (toolCallsRef.current.length) {
            toolCallsRef.current[toolCallsRef.current.length - 1] = {
              ...toolCallsRef.current[toolCallsRef.current.length - 1],
              result,
              agent:
                p?.agent_type ??
                toolCallsRef.current[toolCallsRef.current.length - 1].agent,
            }
            setStreamingToolCalls([...toolCallsRef.current])
          }
          break
        }

        case WS_SERVER_EVENT.DONE: {
          if (thinkingTimeoutRef.current) {
            clearTimeout(thinkingTimeoutRef.current)
            thinkingTimeoutRef.current = null
          }
          ws.removeEventListener('message', onMessage)
          setStreaming(false)
          setThinking(false)
          const full = fullChunks.join('').trim()
          const savedToolCalls =
            toolCallsRef.current.length ? [...toolCallsRef.current] : undefined
          toolCallsRef.current = []
          setStreamingToolCalls([])
          setStreamingAgentSteps([])

          const { plan: savedPlan, content: savedContent } = extractPlanFromContent(full)
          const targetChatId = streamingForChatIdRef.current ?? chatIdForResponse
          if (full || savedToolCalls?.length) {
            const assistantMsg: ChatMessage = {
              id: streamMsgIdRef.current ?? generateId(),
              role: 'assistant',
              content: savedContent,
              plan: savedPlan,
              toolCalls: savedToolCalls,
              createdAt: Date.now(),
            }
            setChats((prev) => {
              const updated = prev.map((c) => {
                if (c.id !== targetChatId) return c
                const msgs = [...c.messages, assistantMsg]
                let title = c.title
                if (c.messages.length === 1 && c.messages[0].role === 'user') {
                  const firstLine = (savedPlan || savedContent).split('\n')[0]?.trim()
                  if (firstLine && firstLine.length <= MAX_TITLE_LEN)
                    title = firstLine
                  else if (firstLine)
                    title = firstLine.slice(0, MAX_TITLE_LEN) + '…'
                }
                return { ...c, messages: msgs, title, updatedAt: Date.now() }
              })
              saveChatsToStorage(shopId, updated)
              return updated
            })
          }
          setStreamingContent('')
          // Notify pages (e.g. /products) to refresh list after creation via chat
          if (typeof window !== 'undefined' && shopId) {
            window.dispatchEvent(
              new CustomEvent('chat-stream-done', { detail: { shopId } })
            )
          }
          break
        }

        case WS_SERVER_EVENT.ERROR: {
          const p = env.payload as ErrorPayload
          const errText = p?.message ?? 'Unknown error'
          if (thinkingTimeoutRef.current) {
            clearTimeout(thinkingTimeoutRef.current)
            thinkingTimeoutRef.current = null
          }
          setThinking(false)
          ws.removeEventListener('message', onMessage)
          setStreaming(false)
          toolCallsRef.current = []
          setStreamingToolCalls([])
          setStreamingAgentSteps([])
          const errMsg: ChatMessage = {
            id: generateId(),
            role: 'assistant',
            content: `Error: ${errText}`,
            createdAt: Date.now(),
          }
          const targetChatId = streamingForChatIdRef.current ?? chatIdForResponse
          setChats((prev) => {
            const updated = prev.map((c) =>
              c.id === targetChatId
                ? {
                    ...c,
                    messages: [...c.messages, errMsg],
                    updatedAt: Date.now(),
                  }
                : c
            )
            saveChatsToStorage(shopId, updated)
            return updated
          })
          setStreamingContent('')
          if (typeof window !== 'undefined' && shopId) {
            window.dispatchEvent(new CustomEvent('chat-stream-done', { detail: { shopId } }))
          }
          break
        }

        default:
          break
      }
    }

    ws.addEventListener('message', onMessage)
  }, [
    input,
    streaming,
    activeId,
    chats,
    shopId,
    pendingImageIds,
    persistChats,
    pageContext,
  ])

  const switchChat = useCallback((id: string | null) => {
    if (thinkingTimeoutRef.current) {
      clearTimeout(thinkingTimeoutRef.current)
      thinkingTimeoutRef.current = null
    }
    setActiveId(id)
    setStreamingContent('')
    setStreaming(false)
    setThinking(false)
    toolCallsRef.current = []
    setStreamingToolCalls([])
    setStreamingAgentSteps([])
  }, [])

  const newChat = useCallback(() => {
    if (thinkingTimeoutRef.current) {
      clearTimeout(thinkingTimeoutRef.current)
      thinkingTimeoutRef.current = null
    }
    setActiveId(null)
    setInput('')
    setPendingImageIds([])
    setStreamingContent('')
    setStreaming(false)
    setThinking(false)
    setStreamingAgentSteps([])
  }, [])

  // Handle incoming WS messages (chat_list, history, stream events)
  useEffect(() => {
    const ws = wsRef.current
    if (!ws || !open) return

    const onMessage = (e: MessageEvent) => {
      const env = parseServerEnvelope(e.data as string)
      if (!env) return

      switch (env.event) {
        case WS_SERVER_EVENT.CHAT_LIST: {
          const p = env.payload as { chats?: ChatListItem[] }
          const list = p?.chats ?? []
          handleChatList(list)
          break
        }
        case WS_SERVER_EVENT.HISTORY: {
          const p = env.payload as { messages?: HistoryMessage[] }
          const messages = p?.messages ?? []
          const chatId = pendingHistoryChatIdRef.current
          if (chatId) handleHistory(chatId, messages)
          break
        }
        default:
          break
      }
    }

    ws.addEventListener('message', onMessage)
    return () => ws.removeEventListener('message', onMessage)
  }, [open, loadingHistoryId, handleChatList, handleHistory])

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
    thinking,
    streamingContent,
    streamingToolCalls,
    streamingAgentSteps,
    loadingHistoryId,
    scrollContainerRef,
    fileInputRef,
    sendMessage,
    newChat,
    switchChat,
    addImagesToChat,
    removePendingImage,
    pageContext,
  }
}
