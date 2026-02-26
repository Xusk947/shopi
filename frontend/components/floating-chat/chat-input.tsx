'use client'

import type { ChangeEvent, RefObject } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ImagePlus, X, FileText, Loader2 } from 'lucide-react'
import { getChatImageUrl } from '@/lib/chat-ws'
import type { SendMessagePayload } from '@/lib/chat-ws'
import { MAX_CHAT_IMAGES } from './storage'

interface ChatInputProps {
  input: string
  onInputChange: (value: string) => void
  onSend: () => void
  onFilesChange: (e: ChangeEvent<HTMLInputElement>) => void
  onRemoveImage: (id: string) => void
  pendingImageIds: string[]
  uploadingImages: boolean
  streaming: boolean
  fileInputRef: RefObject<HTMLInputElement | null>
  pageContext?: SendMessagePayload['page_context']
}

export function ChatInput({
  input,
  onInputChange,
  onSend,
  onFilesChange,
  onRemoveImage,
  pendingImageIds,
  uploadingImages,
  streaming,
  fileInputRef,
  pageContext,
}: ChatInputProps) {
  return (
    <div className="shrink-0 border-t border-border p-2">
      {streaming && (
        <div className="flex items-center gap-2 mb-2 px-2 py-1.5 text-xs text-muted-foreground bg-muted/50 rounded-md border border-border/50 w-fit">
          <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin" />
          <span>Assistant is thinking...</span>
        </div>
      )}
      {pageContext && (
        <div className="flex items-center gap-1.5 mb-2 px-2 py-1 text-xs text-muted-foreground bg-muted/50 rounded border border-border/50 w-fit max-w-full">
          <FileText className="h-3 w-3 shrink-0" />
          <span className="truncate">
            {pageContext.type === 'theme_editor' ? 'Theme Context' : 'Product Context'}
            {pageContext.route && ` · ${pageContext.route}`}
            {pageContext.product_id && ` · ID: ...${pageContext.product_id.slice(-6)}`}
          </span>
        </div>
      )}
      {pendingImageIds.length > 0 && (
        <div className="flex flex-wrap gap-1.5 mb-2">
          {pendingImageIds.map(id => (
            <div key={id} className="relative group rounded overflow-hidden border border-border max-w-[64px]">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={getChatImageUrl(id)} alt="" className="w-full h-auto object-cover max-h-16" />
              <button
                type="button"
                onClick={() => onRemoveImage(id)}
                className="absolute top-0 right-0 rounded-bl bg-destructive/90 text-destructive-foreground p-0.5 opacity-0 group-hover:opacity-100 transition-opacity"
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
          onSend()
        }}
        className="flex gap-2"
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
          variant="outline"
          size="icon"
          disabled={streaming || uploadingImages || pendingImageIds.length >= MAX_CHAT_IMAGES}
          onClick={() => fileInputRef.current?.click()}
          aria-label="Attach images"
          title={`Up to ${MAX_CHAT_IMAGES} images`}
        >
          <ImagePlus className="h-4 w-4" />
        </Button>
        <Input
          value={input}
          onChange={(e) => onInputChange(e.target.value)}
          placeholder="Message or attach images..."
          disabled={streaming}
          className="flex-1 min-w-0"
        />
        <Button
          type="submit"
          size="sm"
          disabled={streaming || (!input.trim() && pendingImageIds.length === 0)}
        >
          Send
        </Button>
      </form>
    </div>
  )
}
