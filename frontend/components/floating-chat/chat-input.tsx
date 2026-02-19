'use client'

import type { ChangeEvent, RefObject } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ImagePlus, X } from 'lucide-react'
import { getChatImageUrl } from '@/lib/chat-ws'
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
}: ChatInputProps) {
  return (
    <div className="shrink-0 border-t border-border p-2">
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
                aria-label="Удалить"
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
          aria-label="Прикрепить изображения"
          title={`До ${MAX_CHAT_IMAGES} изображений`}
        >
          <ImagePlus className="h-4 w-4" />
        </Button>
        <Input
          value={input}
          onChange={(e) => onInputChange(e.target.value)}
          placeholder="Сообщение или прикрепите изображения..."
          disabled={streaming}
          className="flex-1 min-w-0"
        />
        <Button
          type="submit"
          size="sm"
          disabled={streaming || (!input.trim() && pendingImageIds.length === 0)}
        >
          Отправить
        </Button>
      </form>
    </div>
  )
}
