'use client'

import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { cn } from '@/lib/utils'
import type { ToolCall } from './types'

function agentLabel(agent?: ToolCall['agent']): string {
  switch (agent) {
    case 'design':
      return 'Design agent'
    case 'product':
      return 'Product agent'
    case 'general':
      return 'General agent'
    default:
      return 'Unknown agent'
  }
}

function inferAgentFromToolName(name: string): ToolCall['agent'] {
  if (!name) return 'unknown'
  if (
    name.startsWith('theme_') ||
    name.includes('get_theme') ||
    name.includes('update_theme') ||
    name.includes('list_google_fonts') ||
    name.includes('suggest_palette')
  ) {
    return 'design'
  }
  if (
    name.includes('product') ||
    name.includes('variant') ||
    name.includes('option') ||
    name.includes('inventory') ||
    name.includes('collection') ||
    name.includes('category')
  ) {
    return 'product'
  }
  if (
    name.includes('shop_') ||
    name.includes('media_') ||
    name.includes('search_') ||
    name.includes('knowledge') ||
    name.includes('rag') ||
    name.includes('get_upload_url')
  ) {
    return 'general'
  }
  return 'unknown'
}

function ToolCallBlock ({ name, input, result, agent }: ToolCall) {
  const status = result ? 'done' : 'running'
  const resolvedAgent = agent ?? inferAgentFromToolName(name)
  return (
    <div className="rounded-lg border border-border/80 bg-background/60 px-3 py-2 my-2 text-xs font-medium space-y-1.5">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 text-primary">
          <span className="shrink-0" aria-hidden>🔧</span>
          <span className="truncate">Tool call</span>
        </div>
        <span
          className={cn(
            'shrink-0 rounded-full px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide',
            status === 'done'
              ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400'
              : 'bg-amber-500/15 text-amber-700 dark:text-amber-400'
          )}
        >
          {status}
        </span>
      </div>

      <div className="flex flex-wrap items-center gap-1.5 text-[10px]">
        <span className="rounded-full border border-border bg-muted px-2 py-0.5 text-foreground/80">
          {agentLabel(resolvedAgent)}
        </span>
        <code className="rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium text-foreground">
          {name}
        </code>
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
            <ToolCallBlock key={i} name={tc.name} input={tc.input} result={tc.result} agent={tc.agent} />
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
