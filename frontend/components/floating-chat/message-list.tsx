'use client'

import { forwardRef } from 'react'
import { cn } from '@/lib/utils'
import { getChatImageUrl } from '@/lib/chat-ws'
import { AssistantMessage } from './assistant-message'
import { extractPlanFromContent } from './chat-blocks'
import type { StoredChat, ToolCall } from './types'

interface MessageListProps {
  activeChat: StoredChat | null
  hasChats: boolean
  streaming: boolean
  thinking: boolean
  streamingContent: string
  streamingToolCalls?: ToolCall[]
}

export const MessageList = forwardRef<HTMLDivElement, MessageListProps>(
  ({ activeChat, hasChats, streaming, thinking, streamingContent, streamingToolCalls = [] }, ref) => {
    const { plan: streamingPlan, content: streamingText } = extractPlanFromContent(streamingContent)
    return (
      <div ref={ref} className="flex-1 overflow-y-auto overflow-x-hidden min-h-0">
        <div className="p-3 space-y-3">
          {activeChat ? (
              activeChat.messages.map((m) => (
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
                    (() => {
                      const { plan, content } = m.plan
                        ? { plan: m.plan, content: m.content }
                        : extractPlanFromContent(m.content || '')
                      return (
                        <AssistantMessage
                          plan={plan}
                          content={content}
                          toolCalls={m.toolCalls}
                          className="text-foreground"
                        />
                      )
                    })()
                  )}
                </div>
              ))
            ) : (
              <p className="text-center text-sm text-muted-foreground py-8 px-2">
                Type a message — the assistant will help with your store and design.
              </p>
            )}

          {thinking && !streamingContent && (
            <div className="mr-auto max-w-[95%] rounded-2xl bg-muted px-3.5 py-2.5 text-sm text-foreground break-words overflow-hidden min-w-0 border border-border/50 shadow-sm">
              <div className="flex items-center gap-2">
                <div className="flex gap-1">
                  <div className="w-1.5 h-1.5 rounded-full bg-primary animate-pulse" style={{ animationDelay: '0ms' }} />
                  <div className="w-1.5 h-1.5 rounded-full bg-primary animate-pulse" style={{ animationDelay: '150ms' }} />
                  <div className="w-1.5 h-1.5 rounded-full bg-primary animate-pulse" style={{ animationDelay: '300ms' }} />
                </div>
                <span className="text-muted-foreground">Thinking...</span>
              </div>
            </div>
          )}
          {streaming && (streamingContent || streamingToolCalls.length > 0) && (
            <div className="mr-auto max-w-[95%] rounded-2xl bg-muted/50 px-3.5 py-2.5 text-sm text-foreground break-words overflow-hidden min-w-0 border border-border/50 shadow-sm">
              <AssistantMessage
                plan={streamingPlan}
                content={streamingText}
                toolCalls={streamingToolCalls.length ? streamingToolCalls : undefined}
                className="text-foreground"
              />
            </div>
          )}
        </div>
      </div>
    )
  }
)

MessageList.displayName = 'MessageList'
