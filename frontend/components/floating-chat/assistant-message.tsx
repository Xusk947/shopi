'use client'

import { cn } from '@/lib/utils'
import type { ToolCall } from './types'
import { PlanBlock, ToolCallBlock, TextBlock } from './chat-blocks'

export interface AssistantMessageProps {
  /** Optional plan shown first (e.g. steps the AI will take). */
  plan?: string
  toolCalls?: ToolCall[]
  content: string
  className?: string
}

/** Block-based assistant message: plan → tools → text. */
export function AssistantMessage({
  plan,
  toolCalls,
  content,
  className,
}: AssistantMessageProps) {
  const hasPlan = plan?.trim()
  const hasTools = toolCalls && toolCalls.length > 0
  const hasText = content?.trim()

  if (!hasPlan && !hasTools && !hasText) {
    return null
  }

  return (
    <div
      className={cn(
        'flex flex-col gap-3 text-sm leading-relaxed break-words overflow-hidden min-w-0',
        className
      )}
    >
      {hasPlan && <PlanBlock content={plan!} />}
      {hasTools && (
        <div className="flex flex-col gap-2">
          {toolCalls!.map((tc, i) => (
            <ToolCallBlock
              key={i}
              name={tc.name}
              input={tc.input}
              result={tc.result}
              agent={tc.agent}
            />
          ))}
        </div>
      )}
      {hasText && <TextBlock content={content} />}
    </div>
  )
}
