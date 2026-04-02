'use client'

import { useCallback, useEffect, useRef, useState, type ChangeEvent } from 'react'
import { useParams, useRouter } from 'next/navigation'
import Link from 'next/link'
import { ArrowLeft, Loader2, Plus, Send, Mic, X } from 'lucide-react'
import { getChatImageUrl } from '@/lib/chat-ws'
import { Button } from '@/components/ui/button'
import { authClient } from '@/lib/auth-client'
import Client from '@/lib/client'
import { getApiBaseUrl } from '@/lib/api-base-url'
import { api } from '@/lib/api'
import { toast } from 'sonner'
import { MessageList } from '@/components/floating-chat/message-list'
import { CreateShopAssistantContent } from '@/components/floating-chat/chat-blocks'
import type { StoredChat } from '@/components/floating-chat/types'
import { MAX_CHAT_IMAGES } from '@/components/floating-chat/storage'

const MAX_IMAGES = Math.min(6, MAX_CHAT_IMAGES)
const PENDING_SHOP_ID = 'pending-create-shop'

type LocalMessage = { id: string; role: 'user' | 'assistant'; content: string; imageIds?: string[] }

function toStoredChat(messages: LocalMessage[]): StoredChat | null {
  if (messages.length === 0) return null
  const now = Date.now()
  return {
    id: 'create-shop',
    sessionId: '',
    title: 'Create shop',
    messages: messages.map((m) => ({ ...m, createdAt: now, plan: undefined, toolCalls: undefined })),
    updatedAt: now,
  }
}

export default function CreateShopPage() {
  const params = useParams()
  const router = useRouter()
  const locale = (params?.locale as string) || 'en'
  const { data: session, isPending } = authClient.useSession()
  const [messages, setMessages] = useState<LocalMessage[]>([])
  const [input, setInput] = useState('')
  const [streaming, setStreaming] = useState(false)
  const [streamingContent, setStreamingContent] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [createdShopId, setCreatedShopId] = useState<string | null>(null)
  const [createdShopName, setCreatedShopName] = useState<string | null>(null)
  const [pendingImageIds, setPendingImageIds] = useState<string[]>([])
  const [uploadingImages, setUploadingImages] = useState(false)
  const [uploadShopId, setUploadShopId] = useState<string | null>(null)
  const scrollRef = useRef<HTMLDivElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const sessionTokenRef = useRef<string | null>(null)
  sessionTokenRef.current = session?.session?.token ?? null

  // Only for StreamCreateShop (streaming response); all other API calls use api (server)
  const streamClientRef = useRef<Client | null>(null)
  if (typeof window !== 'undefined' && !streamClientRef.current) {
    streamClientRef.current = new Client(getApiBaseUrl(), {
      auth: () => sessionTokenRef.current ?? '',
    })
  }
  const streamClient = streamClientRef.current

  useEffect(() => {
    if (!isPending && !session) {
      router.push(`/${locale}`)
    }
  }, [isPending, session, router, locale])

  useEffect(() => {
    if (!session) return
    api.shops
      .ListUserShops()
      .then((data) => {
        const first = data.shops?.[0]
        if (first?.id) setUploadShopId(first.id)
      })
      .catch(() => {})
  }, [session])

  const scrollToBottom = useCallback(() => {
    scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight, behavior: 'smooth' })
  }, [])

  const uploadImages = useCallback(
    async (files: File[]): Promise<string[]> => {
      if (files.length === 0) return []
      const shopId = uploadShopId ?? PENDING_SHOP_ID
      const ids: string[] = []
      const toUpload = files.slice(0, Math.min(MAX_IMAGES - pendingImageIds.length, 10))
      setUploadingImages(true)
      let lastError: string | null = null
      for (const file of toUpload) {
        if (!file.type.startsWith('image/')) {
          toast.error(`"${file.name}" is not an image`)
          continue
        }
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
          if (!putRes.ok) {
            lastError = `Upload failed for "${file.name}" (${putRes.status})`
            continue
          }
          const { media } = await api.media.CompleteUpload({
            session_id: sessionId,
            original_filename: file.name,
            alt_text: file.name,
          })
          if (media?.id) ids.push(media.id)
        } catch (err) {
          const msg = err instanceof Error ? err.message : String(err)
          lastError = msg ? `"${file.name}": ${msg}` : `Failed to upload "${file.name}"`
        }
      }
      setUploadingImages(false)
      if (lastError && ids.length === 0) toast.error(lastError)
      return ids
    },
    [uploadShopId, pendingImageIds.length]
  )

  const onFilesChange = useCallback(
    (e: ChangeEvent<HTMLInputElement>) => {
      const files = Array.from(e.target.files ?? [])
      e.target.value = ''
      if (files.length === 0) return
      const spaceLeft = MAX_IMAGES - pendingImageIds.length
      const toAdd = Math.min(spaceLeft, files.length)
      if (toAdd <= 0) return
      uploadImages(files.slice(0, toAdd)).then((ids) => {
        setPendingImageIds((prev) => prev.concat(ids).slice(0, MAX_IMAGES))
      })
    },
    [uploadImages, pendingImageIds.length]
  )

  const removeImage = useCallback((id: string) => {
    setPendingImageIds((prev) => prev.filter((x) => x !== id))
  }, [])

  const sendMessage = useCallback(async () => {
    const text = input.trim()
    const imageIdsToSend = [...pendingImageIds]
    const hasImages = imageIdsToSend.length > 0
    if ((!text && !hasImages) || !streamClient || streaming) return

    const userMsg: LocalMessage = {
      id: `u-${Date.now()}`,
      role: 'user',
      content: text || (hasImages ? '(attached images)' : ''),
      imageIds: hasImages ? imageIdsToSend : undefined,
    }
    setMessages((prev) => [...prev, userMsg])
    setInput('')
    setPendingImageIds([])
    setStreaming(true)
    setStreamingContent('')
    setError(null)
    setCreatedShopId(null)
    setCreatedShopName(null)
    scrollToBottom()

    const history = messages.map((m) => ({ role: m.role, content: m.content }))

    try {
      const resp = await streamClient.ai.StreamCreateShop(
        'POST',
        JSON.stringify({ query: text || '', history, image_ids: imageIdsToSend })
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
              const parsed = JSON.parse(data)
              const chunk = typeof parsed === 'string' ? parsed : ''
              fullText += chunk
              setStreamingContent(fullText)
              scrollToBottom()
            } catch {
              // ignore non-JSON lines
            }
          }
          if (line.startsWith('event: done')) {
            const next = lines[lines.indexOf(line) + 1]
            const data = next?.startsWith('data: ') ? next.slice(6).trim() : '{}'
            try {
              const payload = JSON.parse(data) as { shop_id?: string; name?: string }
              if (payload.shop_id) setCreatedShopId(payload.shop_id)
              if (payload.name) setCreatedShopName(payload.name)
            } catch {
              // ignore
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

      const assistantMsg: LocalMessage = {
        id: `a-${Date.now()}`,
        role: 'assistant',
        content: fullText.trim() || '(No response)',
      }
      setMessages((prev) => [...prev, assistantMsg])
    } catch (e) {
      const errMsg = e instanceof Error ? e.message : String(e)
      setError(errMsg)
      const assistantMsg: LocalMessage = {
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
  }, [input, messages, streaming, streamClient, scrollToBottom, pendingImageIds])

  if (isPending || !session) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      </div>
    )
  }

  const activeChat = toStoredChat(messages)

  return (
    <div className="min-h-screen flex flex-col bg-background text-foreground font-sans">
      <header className="shrink-0 px-4 py-3 flex items-center gap-3">
        <Button variant="ghost" size="icon" className="text-muted-foreground hover:text-foreground" asChild>
          <Link href={`/${locale}/dashboard`} aria-label="Back to dashboard">
            <ArrowLeft className="h-5 w-5" />
          </Link>
        </Button>
        <span className="text-lg font-medium">Create your shop</span>
      </header>

      <div className="flex-1 flex flex-col min-h-0 max-w-4xl mx-auto w-full">
        <MessageList
          ref={scrollRef}
          activeChat={activeChat}
          hasChats={messages.length > 0}
          streaming={streaming}
          thinking={false}
          streamingContent={streamingContent}
          renderAssistantContent={(content, opts) => (
            <CreateShopAssistantContent
              content={content}
              createdShopId={createdShopId}
              createdShopName={createdShopName}
              locale={locale}
              showStreamingCursor={opts?.isStreaming}
              className="text-foreground"
            />
          )}
        />

        {error && (
          <div className="shrink-0 px-4 py-2 text-sm text-destructive bg-destructive/10 border border-destructive/20 text-center rounded-xl mx-4 mb-4">
            {error}
          </div>
        )}

        <div className="shrink-0 px-4 pb-6 pt-2 w-full max-w-3xl mx-auto">
          <div className="bg-muted/50 border border-border rounded-[2rem] p-2 flex flex-col gap-2 relative transition-colors focus-within:bg-muted/80 focus-within:border-primary/30 shadow-sm">
            {pendingImageIds.length > 0 && (
              <div className="flex flex-wrap gap-2 px-3 pt-2">
                {pendingImageIds.map((id) => (
                  <div key={id} className="relative group rounded-xl overflow-hidden border border-border max-w-[64px]">
                    {/* eslint-disable-next-line @next/next/no-img-element */}
                    <img src={getChatImageUrl(id)} alt="" className="w-full h-auto object-cover max-h-16" />
                    <button
                      type="button"
                      onClick={() => removeImage(id)}
                      className="absolute top-1 right-1 rounded-full bg-black/60 text-white p-0.5 opacity-0 group-hover:opacity-100 transition-opacity backdrop-blur-sm"
                      aria-label="Remove"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </div>
                ))}
              </div>
            )}
            <form
              onSubmit={(e) => {
                e.preventDefault()
                sendMessage()
              }}
              className="flex items-end gap-2 px-2"
            >
              <input
                ref={fileInputRef}
                type="file"
                accept="image/*"
                multiple
                className="hidden"
                onChange={onFilesChange}
              />
              
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="rounded-full text-muted-foreground hover:text-foreground shrink-0 h-10 w-10 mb-0.5"
                disabled={streaming || uploadingImages || pendingImageIds.length >= MAX_IMAGES}
                onClick={() => fileInputRef.current?.click()}
              >
                <Plus className="h-5 w-5" />
              </Button>

              <div className="flex-1 relative flex items-center min-h-[44px]">
                <textarea
                  value={input}
                  onChange={(e) => setInput(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey) {
                      e.preventDefault()
                      sendMessage()
                    }
                  }}
                  placeholder="Message..."
                  disabled={streaming}
                  className="w-full bg-transparent border-none focus:outline-none focus:ring-0 resize-none py-3 px-2 text-foreground placeholder:text-muted-foreground min-h-[44px] max-h-[200px]"
                  rows={1}
                />
              </div>

              <div className="flex items-center shrink-0 h-11 mb-0.5">
                {input.trim() || pendingImageIds.length > 0 ? (
                  <Button
                    type="submit"
                    variant="default"
                    size="icon"
                    className="rounded-full h-10 w-10"
                    disabled={streaming}
                  >
                    <Send className="h-4 w-4" />
                  </Button>
                ) : (
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="rounded-full text-muted-foreground hover:text-foreground h-10 w-10"
                  >
                    <Mic className="h-5 w-5" />
                  </Button>
                )}
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
  )
}
