'use client'

import { usePathname } from 'next/navigation'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { useChat } from './use-chat'
import { ChatSidebar } from './chat-sidebar'
import { MessageList } from './message-list'
import { ChatInput } from './chat-input'

export function FloatingChat() {
  const pathname = usePathname()
  const shopId = pathname?.match(/\/dashboard\/([^/]+)/)?.[1] ?? ''

  const {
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
    scrollContainerRef,
    fileInputRef,
    sendMessage,
    newChat,
    switchChat,
    addImagesToChat,
    removePendingImage,
    pageContext,
  } = useChat(shopId)

  return (
    <div
      className={cn(
        'fixed bottom-6 right-6 z-50 flex transition-all duration-200',
        open
          ? 'w-[min(720px,calc(100vw-2rem))] rounded-2xl border border-border bg-card shadow-xl'
          : 'w-auto'
      )}
    >
      {open ? (
        <div className="flex h-[min(78vh,720px)] min-h-[400px] w-full flex-col overflow-hidden">
          <div className="flex shrink-0 items-center justify-between border-b border-border px-4 py-2.5">
            <span className="text-sm font-semibold text-foreground">Chat with assistant</span>
            <div className="flex gap-1">
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8"
                onClick={newChat}
                aria-label="New chat"
              >
                +
              </Button>
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8"
                onClick={() => setOpen(false)}
                aria-label="Collapse"
              >
                −
              </Button>
            </div>
          </div>

          <div className="flex flex-1 min-h-0 overflow-hidden">
            <ChatSidebar chats={chats} activeId={activeId} onSelect={switchChat} />

            <div className="flex flex-1 flex-col min-w-0 overflow-hidden">
              <MessageList
                ref={scrollContainerRef}
                activeChat={activeChat}
                hasChats={chats.length > 0}
                streaming={streaming}
                thinking={thinking}
                streamingContent={streamingContent}
                streamingToolCalls={streamingToolCalls}
                streamingAgentSteps={streamingAgentSteps}
              />
              <ChatInput
                input={input}
                onInputChange={setInput}
                onSend={sendMessage}
                onFilesChange={addImagesToChat}
                onRemoveImage={removePendingImage}
                pendingImageIds={pendingImageIds}
                uploadingImages={uploadingImages}
                streaming={streaming}
                fileInputRef={fileInputRef}
                pageContext={pageContext}
              />
            </div>
          </div>
        </div>
      ) : (
        <Button
          size="lg"
          className="rounded-full shadow-lg"
          onClick={() => setOpen(true)}
          aria-label="Open chat"
        >
          Chat
        </Button>
      )}
    </div>
  )
}
