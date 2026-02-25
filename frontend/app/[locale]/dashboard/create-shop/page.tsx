'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import { useParams, useRouter } from 'next/navigation'
import Link from 'next/link'
import { ArrowLeft, Store, Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { authClient } from '@/lib/auth-client'
import Client, { Local } from '@/lib/client'
import { cn } from '@/lib/utils'

type ChatMessage = { id: string; role: 'user' | 'assistant'; content: string }

export default function CreateShopPage() {
  const params = useParams()
  const router = useRouter()
  const locale = (params?.locale as string) || 'en'
  const { data: session, isPending } = authClient.useSession()
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [input, setInput] = useState('')
  const [streaming, setStreaming] = useState(false)
  const [streamingContent, setStreamingContent] = useState('')
  const [error, setError] = useState<string | null>(null)
  const scrollRef = useRef<HTMLDivElement>(null)
  const clientRef = useRef<Client | null>(null)

  if (typeof window !== 'undefined' && !clientRef.current) {
    clientRef.current = new Client(Local, {
      auth: () => session?.session?.token ?? '',
    })
  }
  const client = clientRef.current

  useEffect(() => {
    if (!isPending && !session) {
      router.push(`/${locale}`)
    }
  }, [isPending, session, router, locale])

  const scrollToBottom = useCallback(() => {
    scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight, behavior: 'smooth' })
  }, [])

  const sendMessage = useCallback(async () => {
    const text = input.trim()
    if (!text || !client || streaming) return

    const userMsg: ChatMessage = { id: `u-${Date.now()}`, role: 'user', content: text }
    setMessages((prev) => [...prev, userMsg])
    setInput('')
    setStreaming(true)
    setStreamingContent('')
    setError(null)
    scrollToBottom()

    const history = messages.map((m) => ({ role: m.role, content: m.content }))

    try {
      const resp = await client.ai.StreamCreateShop(
        'POST',
        JSON.stringify({ query: text, history })
      )
      if (!resp.ok) {
        const errText = await resp.text()
        throw new Error(errText || `HTTP ${resp.status}`)
      }
      const reader = resp.body?.getReader()
      if (!reader) throw new Error('No response body')

      const decoder = new TextDecoder()
      let buffer = ''
      let fullText = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() ?? ''
        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.slice(6).trim()
            if (data === '[DONE]' || data === '') continue
            try {
              const unquoted = JSON.parse(data) as string
              fullText += unquoted
              setStreamingContent(fullText)
              scrollToBottom()
            } catch {
              // ignore non-JSON lines
            }
          }
          if (line.startsWith('event: error')) {
            const next = lines[lines.indexOf(line) + 1]
            const data = next?.startsWith('data: ') ? next.slice(6).trim() : ''
            try {
              const err = JSON.parse(data) as string
              throw new Error(err)
            } catch (e) {
              throw e instanceof Error ? e : new Error(String(data))
            }
          }
        }
      }

      const assistantMsg: ChatMessage = {
        id: `a-${Date.now()}`,
        role: 'assistant',
        content: fullText.trim() || '(No response)',
      }
      setMessages((prev) => [...prev, assistantMsg])
    } catch (e) {
      const errMsg = e instanceof Error ? e.message : String(e)
      setError(errMsg)
      const assistantMsg: ChatMessage = {
        id: `a-${Date.now()}`,
        role: 'assistant',
        content: `Error: ${errMsg}`,
      }
      setMessages((prev) => [...prev, assistantMsg])
    } finally {
      setStreaming(false)
      setStreamingContent('')
      scrollToBottom()
    }
  }, [input, messages, streaming, client, scrollToBottom])

  if (isPending || !session) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    )
  }

  return (
    <div className="min-h-screen flex flex-col bg-background">
      <header className="shrink-0 border-b border-border px-4 py-3 flex items-center gap-3">
        <Button variant="ghost" size="icon" asChild>
          <Link href={`/${locale}/dashboard`} aria-label="Back to dashboard">
            <ArrowLeft className="h-4 w-4" />
          </Link>
        </Button>
        <div className="flex items-center gap-2">
          <Store className="h-5 w-5 text-primary" />
          <h1 className="text-lg font-semibold">Create your shop with AI</h1>
        </div>
      </header>

      <p className="shrink-0 px-4 py-2 text-sm text-muted-foreground border-b border-border/50">
        Describe your shop (name, niche, or style). You can attach photos in a future update. The assistant will help and create the shop.
      </p>

      <div
        ref={scrollRef}
        className="flex-1 overflow-y-auto overflow-x-hidden min-h-0 p-4 space-y-3"
      >
        {messages.length === 0 && !streaming && (
          <div className="text-center py-8 text-muted-foreground text-sm">
            <p>Example: &quot;A small bakery called Sweet Loaf&quot; or &quot;Online store for handmade jewelry&quot;</p>
          </div>
        )}
        {messages.map((m) => (
          <div
            key={m.id}
            className={cn(
              'rounded-2xl px-3.5 py-2.5 text-sm shadow-sm max-w-[95%] break-words',
              m.role === 'user'
                ? 'ml-auto bg-primary text-primary-foreground'
                : 'mr-auto bg-muted text-foreground border border-border/50'
            )}
          >
            <span className="whitespace-pre-wrap">{m.content}</span>
          </div>
        ))}
        {streaming && streamingContent && (
          <div className="mr-auto max-w-[95%] rounded-2xl px-3.5 py-2.5 text-sm bg-muted text-foreground border border-border/50">
            <span className="whitespace-pre-wrap">{streamingContent}</span>
            <span className="animate-pulse">▌</span>
          </div>
        )}
      </div>

      {error && (
        <div className="shrink-0 px-4 py-1 text-sm text-destructive bg-destructive/10">
          {error}
        </div>
      )}

      <form
        className="shrink-0 border-t border-border p-3 flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          sendMessage()
        }}
      >
        <Input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Describe your shop..."
          disabled={streaming}
          className="flex-1 min-w-0"
        />
        <Button type="submit" disabled={streaming || !input.trim()}>
          {streaming ? <Loader2 className="h-4 w-4 animate-spin" /> : 'Send'}
        </Button>
      </form>
    </div>
  )
}
