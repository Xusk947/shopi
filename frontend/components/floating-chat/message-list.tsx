'use client'

import { forwardRef } from 'react'
import { cn } from '@/lib/utils'
import { getChatImageUrl } from '@/lib/chat-ws'
import { AssistantMessage } from './assistant-message'
import type { StoredChat, ToolCall } from './types'

interface MessageListProps {
  activeChat: StoredChat | null
  hasChats: boolean
  streaming: boolean
  streamingContent: string
  streamingToolCalls?: ToolCall[]
}

export const MessageList = forwardRef<HTMLDivElement, MessageListProps>(
  ({ activeChat, hasChats, streaming, streamingContent, streamingToolCalls = [] }, ref) => {
    return (
      <div ref={ref} className="flex-1 overflow-y-auto overflow-x-hidden min-h-0">
        <div className="p-3 space-y-3">
          {activeChat
            ? activeChat.messages.map((m) => (
                <div
                  key={m.id}
                  className={cn(
                    'rounded-2xl px-3.5 py-2.5 text-sm shadow-sm max-w-[95%]',
                    'break-words overflow-hidden min-w-0',
                    m.role === 'user'
                      ? 'ml-auto bg-primary text-primary-foreground'
                      : 'mr-auto bg-muted text-foreground border border-border/50'
                  )}
                >
                  {m.role === 'user' ? (
                    <div className="space-y-2 overflow-hidden min-w-0">
                      {m.imageIds && m.imageIds.length > 0 && (
                        <div className="flex flex-wrap gap-1.5">
                          {m.imageIds.map(id => (
                            <a
                              key={id}
                              href={getChatImageUrl(id)}
                              target="_blank"
                              rel="noopener noreferrer"
                              className="block rounded overflow-hidden border border-white/30 max-w-[100px] shrink-0"
                            >
                              {/* eslint-disable-next-line @next/next/no-img-element */}
                              <img src={getChatImageUrl(id)} alt="" className="w-full h-auto object-cover max-h-20" />
                            </a>
                          ))}
                        </div>
                      )}
                      {m.content ? (
                        <span className="whitespace-pre-wrap break-words leading-relaxed block overflow-hidden">
                          {m.content}
                        </span>
                      ) : null}
                    </div>
                  ) : (
                    <AssistantMessage content={m.content} toolCalls={m.toolCalls} className="text-foreground" />
                  )}
                </div>
              ))
            : !hasChats && (
                <p className="text-center text-sm text-muted-foreground py-8 px-2">
                  Напишите сообщение — ассистент поможет с магазином и дизайном.
                </p>
              )}

          {streaming && (streamingContent || streamingToolCalls.length > 0) && (
            <div className="mr-auto max-w-[95%] rounded-2xl bg-muted px-3.5 py-2.5 text-sm text-foreground break-words overflow-hidden min-w-0 border border-border/50 shadow-sm">
              <AssistantMessage content={streamingContent} toolCalls={streamingToolCalls.length ? streamingToolCalls : undefined} className="text-foreground" />
            </div>
          )}
        </div>
      </div>
    )
  }
)

MessageList.displayName = 'MessageList'
