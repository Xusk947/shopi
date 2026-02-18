'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import { usePathname } from 'next/navigation'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { getChatWsUrl, type IncomingEvent, type ChatTurn } from '@/lib/chat-ws'

const CHAT_STORAGE_KEY = 'shopi_floating_chats'
const MAX_TITLE_LEN = 40

type ChatMessage = {
  id: string
  role: 'user' | 'assistant'
  content: string
  createdAt: number
}

type StoredChat = {
  id: string
  sessionId: string
  title: string
  messages: ChatMessage[]
  updatedAt: number
}

function generateId () {
  return Math.random().toString(36).slice(2) + Date.now().toString(36)
}

function loadChats (): StoredChat[] {
  if (typeof window === 'undefined') return []
  try {
    const raw = localStorage.getItem(CHAT_STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw) as StoredChat[]
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function saveChats (chats: StoredChat[]) {
  if (typeof window === 'undefined') return
  try {
    localStorage.setItem(CHAT_STORAGE_KEY, JSON.stringify(chats))
  } catch {}
}

function truncateTitle (text: string): string {
  const t = text.trim()
  if (t.length <= MAX_TITLE_LEN) return t || 'Новый чат'
  return t.slice(0, MAX_TITLE_LEN).trim() + '…'
}

/** Renders assistant message with Markdown: lists, code, bold, headings. */
function AssistantMessage ({ content, className }: { content: string; className?: string }) {
  return (
    <div className={cn('text-sm leading-relaxed', className)}>
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          p: ({ children }) => <p className="mb-3 last:mb-0">{children}</p>,
          ul: ({ children }) => (
            <ul className="my-3 list-disc pl-5 space-y-1.5 [&>li]:leading-relaxed">
              {children}
            </ul>
          ),
          ol: ({ children }) => (
            <ol className="my-3 list-decimal pl-5 space-y-1.5 [&>li]:leading-relaxed">
              {children}
            </ol>
          ),
          li: ({ children }) => <li className="pl-0.5">{children}</li>,
          code: ({ className, children }) => {
            const isBlock = className?.includes('language-')
            if (isBlock) {
              return (
                <pre className="my-3 overflow-x-auto rounded-lg bg-muted/80 px-4 py-3 text-xs font-mono border border-border leading-relaxed">
                  <code>{children}</code>
                </pre>
              )
            }
            return (
              <code className="rounded-md bg-muted/90 px-1.5 py-0.5 font-mono text-xs border border-border/80 font-medium">
                {children}
              </code>
            )
          },
          strong: ({ children }) => <strong className="font-semibold">{children}</strong>,
          h1: ({ children }) => <h1 className="mt-3 mb-2 text-base font-semibold">{children}</h1>,
          h2: ({ children }) => <h2 className="mt-3 mb-1.5 text-sm font-semibold">{children}</h2>,
          h3: ({ children }) => <h3 className="mt-2 mb-1 text-sm font-medium">{children}</h3>
        }}
      >
        {content}
      </ReactMarkdown>
    </div>
  )
}

export function FloatingChat () {
  const pathname = usePathname()
  const shopId = pathname?.match(/\/dashboard\/([^/]+)/)?.[1] ?? ''

  const [open, setOpen] = useState(false)
  const [chats, setChats] = useState<StoredChat[]>(loadChats)
  const [activeId, setActiveId] = useState<string | null>(null)
  const [input, setInput] = useState('')
  const [streaming, setStreaming] = useState(false)
  const [streamingContent, setStreamingContent] = useState('')
  const wsRef = useRef<WebSocket | null>(null)
  const streamMsgIdRef = useRef<string | null>(null)
  const messagesEndRef = useRef<HTMLDivElement>(null)

  const activeChat = activeId ? chats.find(c => c.id === activeId) : null

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [activeChat?.messages?.length, streamingContent])

  const persistChats = useCallback((next: StoredChat[]) => {
    setChats(next)
    saveChats(next)
  }, [])

  const ensureWs = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) return wsRef.current
    const sessionId = activeChat?.sessionId ?? ''
    const url = getChatWsUrl({ shopId: shopId || undefined, sessionId: sessionId || undefined })
    const ws = new WebSocket(url)
    wsRef.current = ws
    return ws
  }, [shopId, activeChat?.sessionId])

  const sendMessage = useCallback(() => {
    const text = input.trim()
    if (!text || streaming) return

    let chat: StoredChat
    let isNew = false
    if (activeId) {
      const existing = chats.find(c => c.id === activeId)
      if (existing) {
        chat = { ...existing }
      } else {
        isNew = true
        chat = {
          id: generateId(),
          sessionId: generateId(),
          title: truncateTitle(text),
          messages: [],
          updatedAt: Date.now()
        }
      }
    } else {
      isNew = true
      chat = {
        id: generateId(),
        sessionId: generateId(),
        title: truncateTitle(text),
        messages: [],
        updatedAt: Date.now()
      }
    }

    const userMsg: ChatMessage = {
      id: generateId(),
      role: 'user',
      content: text,
      createdAt: Date.now()
    }
    chat.messages.push(userMsg)
    chat.updatedAt = Date.now()
    if (isNew) {
      const next = [chat, ...chats]
      persistChats(next)
      setActiveId(chat.id)
    } else {
      const next = chats.map(c => c.id === chat.id ? chat : c)
      persistChats(next)
    }
    setInput('')
    setStreaming(true)
    setStreamingContent('')

    const ws = ensureWs()
    // Previous turns so the model keeps dialogue context (last 50k chars handled on backend)
    const history: ChatTurn[] = chat.messages
      .slice(0, -1)
      .map(m => ({ role: m.role, content: m.content }))

    const handleOpen = () => {
      ws.send(JSON.stringify({
        message: text,
        shop_id: shopId || undefined,
        session_id: chat.sessionId,
        provider: 'gemini',
        history: history.length > 0 ? history : undefined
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
            const next = prev.map(c => c.id === chatIdForResponse ? { ...c, sessionId: data.payload!.session_id as string } : c)
            saveChats(next)
            return next
          })
        }
        if (data.type === 'text_chunk' && data.message) {
          fullChunks.push(data.message)
          setStreamingContent(fullChunks.join(''))
        }
        if (data.type === 'response') {
          ws.removeEventListener('message', onMessage)
          setStreaming(false)
          const full = (data.message ?? fullChunks.join('')).trim()
          if (full) {
            const assistantMsg: ChatMessage = {
              id: streamMsgIdRef.current ?? generateId(),
              role: 'assistant',
              content: full,
              createdAt: Date.now()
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
              saveChats(updated)
              return updated
            })
          }
          setStreamingContent('')
        }
        if (data.type === 'error') {
          ws.removeEventListener('message', onMessage)
          setStreaming(false)
          const errMsg: ChatMessage = {
            id: generateId(),
            role: 'assistant',
            content: `Ошибка: ${data.message ?? 'Unknown'}`,
            createdAt: Date.now()
          }
          setChats(prev => {
            const updated = prev.map(c =>
              c.id === chatIdForResponse ? { ...c, messages: [...c.messages, errMsg], updatedAt: Date.now() } : c
            )
            saveChats(updated)
            return updated
          })
          setStreamingContent('')
        }
      } catch {}
    }
    streamMsgIdRef.current = generateId()
    ws.addEventListener('message', onMessage)
  }, [input, streaming, activeId, chats, shopId, persistChats, ensureWs])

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
    // Reconnect only when open/activeId/shopId change; chat.sessionId is derived from activeId
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, activeId, shopId])

  const switchChat = useCallback((id: string | null) => {
    setActiveId(id)
    setStreamingContent('')
    setStreaming(false)
  }, [])

  const newChat = useCallback(() => {
    setActiveId(null)
    setInput('')
    setStreamingContent('')
    setStreaming(false)
  }, [])

  return (
    <>
      <div
        className={cn(
          'fixed bottom-6 left-1/2 z-50 flex -translate-x-1/2 transition-all duration-200',
          open ? 'w-[min(720px,calc(100vw-2rem))] rounded-xl border border-border bg-card shadow-lg' : 'w-auto'
        )}
      >
        {open ? (
          <div className="flex h-[min(75vh,800px)] min-h-[420px] flex-col">
            <div className="flex items-center justify-between border-b border-border px-3 py-2">
              <span className="text-sm font-medium text-foreground">Чат с ассистентом</span>
              <div className="flex gap-1">
                <Button variant="ghost" size="icon-xs" onClick={newChat} aria-label="Новый чат">
                  +
                </Button>
                <Button variant="ghost" size="icon-xs" onClick={() => setOpen(false)} aria-label="Свернуть">
                  −
                </Button>
              </div>
            </div>
            <div className="flex flex-1 min-h-0">
              <div className="w-52 shrink-0 border-r border-border flex flex-col bg-muted/30">
                <div className="p-2.5 text-xs font-medium text-muted-foreground uppercase tracking-wider">
                  Чаты
                </div>
                <ScrollArea className="flex-1">
                  <div className="space-y-0.5 p-2 pb-3">
                    {chats.map((c) => (
                      <button
                        key={c.id}
                        type="button"
                        onClick={() => switchChat(c.id)}
                        className={cn(
                          'w-full rounded-lg px-2.5 py-2 text-left text-xs break-words line-clamp-2 min-h-[2.5rem]',
                          activeId === c.id
                            ? 'bg-accent text-accent-foreground'
                            : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                        )}
                        title={c.title || 'Без названия'}
                      >
                        {c.title || 'Без названия'}
                      </button>
                    ))}
                  </div>
                </ScrollArea>
              </div>
              <div className="flex flex-1 flex-col min-w-0">
                <ScrollArea className="flex-1">
                  <div className="p-4 space-y-4">
                    {activeChat
                      ? activeChat.messages.map((m) => (
                          <div
                            key={m.id}
                            className={cn(
                              'rounded-xl px-4 py-3 text-sm break-words min-w-0 max-w-full shadow-sm',
                              m.role === 'user'
                                ? 'ml-8 bg-primary text-primary-foreground'
                                : 'mr-8 bg-muted text-foreground border border-border/60'
                            )}
                          >
                            {m.role === 'user' ? (
                              <span className="whitespace-pre-wrap break-words leading-relaxed">
                                {m.content}
                              </span>
                            ) : (
                              <AssistantMessage content={m.content} className="text-foreground" />
                            )}
                          </div>
                        ))
                      : !chats.length && (
                          <p className="text-center text-sm text-muted-foreground py-8">
                            Напишите сообщение — оркестратор направит запрос нужному агенту.
                          </p>
                        )}
                    {streaming && streamingContent && (
                      <div className="mr-8 rounded-xl bg-muted px-4 py-3 text-sm text-foreground break-words min-w-0 border border-border/60 shadow-sm">
                        <AssistantMessage content={streamingContent} className="text-foreground" />
                      </div>
                    )}
                    <div ref={messagesEndRef} aria-hidden />
                  </div>
                </ScrollArea>
                <div className="border-t border-border p-2">
                  <form
                    onSubmit={(e) => {
                      e.preventDefault()
                      sendMessage()
                    }}
                    className="flex gap-2"
                  >
                    <Input
                      value={input}
                      onChange={(e) => setInput(e.target.value)}
                      placeholder="Сообщение..."
                      disabled={streaming}
                      className="flex-1 min-w-0"
                    />
                    <Button type="submit" size="sm" disabled={streaming || !input.trim()}>
                      Отправить
                    </Button>
                  </form>
                </div>
              </div>
            </div>
          </div>
        ) : (
          <Button
            size="lg"
            className="rounded-full shadow-md"
            onClick={() => setOpen(true)}
            aria-label="Открыть чат"
          >
            Чат
          </Button>
        )}
      </div>
    </>
  )
}
