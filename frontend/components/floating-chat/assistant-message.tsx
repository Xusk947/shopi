'use client'

import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { cn } from '@/lib/utils'
import type { ToolCall } from './types'

function ToolCallBlock ({ name, input, result }: ToolCall) {
  return (
    <div className="rounded-lg border border-border/80 bg-background/60 px-3 py-2 my-2 text-xs font-medium space-y-1">
      <div className="flex items-center gap-2 text-primary">
        <span className="shrink-0" aria-hidden>🔧</span>
        <span>Вызов инструмента: <code className="rounded bg-muted px-1">{name}</code></span>
      </div>
      {input != null && input !== '' && (
        <pre className="mt-1 overflow-x-auto text-[11px] text-muted-foreground whitespace-pre-wrap break-all font-normal">
          {input.length > 200 ? input.slice(0, 200) + '…' : input}
        </pre>
      )}
      {result != null && result !== '' && (
        <p className="mt-1 text-muted-foreground whitespace-pre-wrap break-words">
          {result.length > 300 ? result.slice(0, 300) + '…' : result}
        </p>
      )}
    </div>
  )
}

export function AssistantMessage ({ content, toolCalls, className }: { content: string; toolCalls?: ToolCall[]; className?: string }) {
  return (
    <div className={cn('text-sm leading-relaxed break-words overflow-hidden min-w-0', className)}>
      {toolCalls && toolCalls.length > 0 && (
        <div className="space-y-1 mb-2">
          {toolCalls.map((tc, i) => (
            <ToolCallBlock key={i} name={tc.name} input={tc.input} result={tc.result} />
          ))}
        </div>
      )}
      {content ? (
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          p: ({ children }) => <p className="mb-3 last:mb-0 break-words">{children}</p>,
          ul: ({ children }) => (
            <ul className="my-3 list-disc pl-5 space-y-1.5 [&>li]:leading-relaxed break-words">
              {children}
            </ul>
          ),
          ol: ({ children }) => (
            <ol className="my-3 list-decimal pl-5 space-y-1.5 [&>li]:leading-relaxed break-words">
              {children}
            </ol>
          ),
          li: ({ children }) => <li className="pl-0.5 break-words">{children}</li>,
          code: ({ className: cls, children }) => {
            const isBlock = cls?.includes('language-')
            if (isBlock) {
              return (
                <pre className="my-3 overflow-x-auto max-w-full rounded-lg bg-muted/80 px-4 py-3 text-xs font-mono border border-border leading-relaxed">
                  <code className="break-normal">{children}</code>
                </pre>
              )
            }
            return (
              <code className="rounded-md bg-muted/90 px-1.5 py-0.5 font-mono text-xs border border-border/80 font-medium break-all">
                {children}
              </code>
            )
          },
          strong: ({ children }) => <strong className="font-semibold">{children}</strong>,
          h1: ({ children }) => <h1 className="mt-3 mb-2 text-base font-semibold break-words">{children}</h1>,
          h2: ({ children }) => <h2 className="mt-3 mb-1.5 text-sm font-semibold break-words">{children}</h2>,
          h3: ({ children }) => <h3 className="mt-2 mb-1 text-sm font-medium break-words">{children}</h3>,
        }}
      >
        {content}
      </ReactMarkdown>
      ) : null}
    </div>
  )
}
