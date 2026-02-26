'use client'

import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { cn } from '@/lib/utils'
import type { ToolCall } from './types'

/** Extract optional "Plan" section from assistant text for block UI. */
export function extractPlanFromContent(full: string): { plan?: string; content: string } {
  const trimmed = full.trim()
  if (!trimmed) return { content: '' }
  // ## Plan\n... (until next ## or double newline + line that looks like body)
  const planH2 = trimmed.match(/^##\s+Plan\s*\n([\s\S]*?)(?=\n##\s|\n\n(?:\d+\.|\*|\-)\s|\n\n[A-Z]|\n\n\s*$)/im)
  if (planH2) {
    const plan = ('## Plan\n' + planH2[1]).trim()
    const rest = trimmed.slice((planH2.index ?? 0) + planH2[0].length).trim()
    return { plan, content: rest }
  }
  // Plan:\n...
  const planLine = trimmed.match(/^Plan:\s*\n([\s\S]*?)(?=\n\n|$)/im)
  if (planLine) {
    const plan = ('Plan:\n' + planLine[1]).trim()
    const rest = trimmed.slice((planLine.index ?? 0) + planLine[0].length).trim()
    return { plan, content: rest }
  }
  return { content: trimmed }
}

const blockCardClass =
  'rounded-xl border border-border/80 bg-card/80 px-3.5 py-2.5 text-sm shadow-sm'

function agentLabel(agent?: ToolCall['agent']): string {
  switch (agent) {
    case 'design':
      return 'Design'
    case 'product':
      return 'Product'
    case 'general':
      return 'General'
    default:
      return 'Tool'
  }
}

export function inferAgentFromToolName(name: string): ToolCall['agent'] {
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

/** Plan block: shows AI plan / steps at the start of a reply. */
export function PlanBlock({ content, className }: { content: string; className?: string }) {
  return (
    <div
      className={cn(
        blockCardClass,
        'border-primary/30 bg-primary/5 dark:bg-primary/10',
        className
      )}
    >
      <div className="flex items-center gap-2 mb-2">
        <span className="text-primary font-semibold text-xs uppercase tracking-wide">
          Plan
        </span>
        <span className="h-px flex-1 bg-border/80" />
      </div>
      <div className="text-foreground/90 whitespace-pre-wrap break-words text-sm leading-relaxed">
        <ReactMarkdown
          remarkPlugins={[remarkGfm]}
          components={{
            p: ({ children }) => <p className="mb-2 last:mb-0">{children}</p>,
            ul: ({ children }) => (
              <ul className="list-disc pl-5 space-y-1 my-2">{children}</ul>
            ),
            ol: ({ children }) => (
              <ol className="list-decimal pl-5 space-y-1 my-2">{children}</ol>
            ),
            li: ({ children }) => <li className="pl-0.5">{children}</li>,
            strong: ({ children }) => <strong className="font-semibold">{children}</strong>,
          }}
        >
          {content}
        </ReactMarkdown>
      </div>
    </div>
  )
}

// —— Tool preview config: unique icon + label + preview kind per tool ——
type ToolPreviewKind =
  | 'theme'      // update_theme — color swatches
  | 'palette'    // suggest_palette — palette swatches
  | 'page'       // get_theme_page, update_theme_page — route
  | 'component'  // get_theme_component, update_theme_component
  | 'product'    // create_product, update_product, etc.
  | 'upload'     // get_upload_url, complete_upload
  | 'shop'       // create_shop, update_shop
  | 'fonts'      // list_google_fonts
  | 'default'

/** Tools that visibly edit store code (theme/page/component) — show "Editing code" badge. */
const CODE_EDIT_TOOLS = new Set([
  'update_theme', 'update_theme_page', 'update_theme_component',
])

const TOOL_PREVIEW: Record<string, { icon: string; label: string; kind: ToolPreviewKind }> = {
  update_theme:        { icon: '✏️', label: 'Editing theme', kind: 'theme' },
  suggest_palette:     { icon: '🖌️', label: 'Palette', kind: 'palette' },
  list_google_fonts:   { icon: '🔤', label: 'Fonts', kind: 'fonts' },
  get_theme_page:      { icon: '📄', label: 'Page', kind: 'page' },
  update_theme_page:   { icon: '✏️', label: 'Editing page code', kind: 'page' },
  get_theme_component: { icon: '🧩', label: 'Component', kind: 'component' },
  update_theme_component: { icon: '✏️', label: 'Editing component code', kind: 'component' },
  list_products:       { icon: '📋', label: 'List products', kind: 'product' },
  create_product:      { icon: '📦', label: 'Product', kind: 'product' },
  update_product:      { icon: '✏️', label: 'Product', kind: 'product' },
  delete_product:      { icon: '🗑️', label: 'Product', kind: 'product' },
  create_product_option:  { icon: '📋', label: 'Option', kind: 'product' },
  create_product_variant: { icon: '🔀', label: 'Variant', kind: 'product' },
  update_product_variant: { icon: '🔀', label: 'Variant', kind: 'product' },
  get_upload_url:      { icon: '📤', label: 'Upload', kind: 'upload' },
  complete_upload:     { icon: '✅', label: 'Upload', kind: 'upload' },
  create_shop:         { icon: '🏪', label: 'Shop', kind: 'shop' },
  update_shop:         { icon: '🏪', label: 'Shop', kind: 'shop' },
}

function getToolPreview(name: string) {
  return TOOL_PREVIEW[name] ?? { icon: '🔧', label: name, kind: 'default' as ToolPreviewKind }
}

/** Parse JSON safely and return object or null. */
function parseJSON(str: string): Record<string, unknown> | null {
  if (!str?.trim()) return null
  try {
    const o = JSON.parse(str) as Record<string, unknown>
    return o && typeof o === 'object' ? o : null
  } catch {
    return null
  }
}

/** Extract hex colors from input/result for theme or palette tools. */
function extractHexColors(input?: string, result?: string): string[] {
  const hex = /#([0-9A-Fa-f]{6}|[0-9A-Fa-f]{3})\b/g
  const out: string[] = []
  for (const s of [input, result]) {
    if (!s) continue
    const m = s.match(hex)
    if (m) out.push(...m)
  }
  return [...new Set(out)].slice(0, 8)
}

/** Theme preview: show primary/accent/background as swatches. */
function ToolPreviewTheme({ input, result }: { input?: string; result?: string }) {
  const colors = extractHexColors(input, result)
  if (colors.length === 0) return null
  return (
    <div className="flex flex-wrap gap-1.5 mt-2">
      {colors.map((hex, i) => (
        <span
          key={i}
          className="inline-block w-6 h-6 rounded-md border border-border shadow-sm"
          style={{ backgroundColor: hex }}
          title={hex}
        />
      ))}
    </div>
  )
}

/** Product preview: title from input. */
function ToolPreviewProduct({ input }: { input?: string }) {
  const obj = parseJSON(input ?? '')
  const title = (obj?.title as string) ?? (obj?.product_id as string)
  if (!title) return null
  return (
    <p className="mt-1.5 text-xs text-muted-foreground truncate max-w-full" title={title}>
      {title}
    </p>
  )
}

/** Page preview: route from input. */
function ToolPreviewPage({ input }: { input?: string }) {
  const obj = parseJSON(input ?? '')
  const route = (obj?.route as string) ?? ''
  if (!route) return null
  return (
    <code className="mt-1.5 block text-[11px] text-muted-foreground font-mono bg-muted/50 px-2 py-1 rounded w-fit">
      {route}
    </code>
  )
}

/** Component preview: component_key. */
function ToolPreviewComponent({ input }: { input?: string }) {
  const obj = parseJSON(input ?? '')
  const key = (obj?.component_key as string) ?? ''
  if (!key) return null
  return (
    <code className="mt-1.5 block text-[11px] text-muted-foreground font-mono bg-muted/50 px-2 py-1 rounded w-fit">
      {key}
    </code>
  )
}

/** Unique preview block by tool kind. */
function ToolPreviewByKind({
  kind,
  input,
  result,
}: { kind: ToolPreviewKind; name: string; input?: string; result?: string }) {
  switch (kind) {
    case 'theme':
      return <ToolPreviewTheme input={input} result={result} />
    case 'palette':
      return <ToolPreviewTheme input={input} result={result} />
    case 'product':
      return <ToolPreviewProduct input={input} />
    case 'page':
      return <ToolPreviewPage input={input} />
    case 'component':
      return <ToolPreviewComponent input={input} />
    case 'shop':
    case 'upload':
    case 'fonts':
    default:
      return null
  }
}

/** Tool call block: shows used tool with unique preview per tool type. */
export function ToolCallBlock({
  name,
  input,
  result,
  agent,
  className,
}: ToolCall & { className?: string }) {
  const status = result ? 'done' : 'running'
  const resolvedAgent = agent ?? inferAgentFromToolName(name)
  const preview = getToolPreview(name)
  const hasInput = input != null && input !== ''
  const hasResult = result != null && result !== ''
  const showRawDetails = hasInput || hasResult
  const isCodeEdit = CODE_EDIT_TOOLS.has(name)

  return (
    <div
      className={cn(
        blockCardClass,
        'font-medium space-y-2',
        preview.kind === 'theme' && 'border-primary/20 bg-primary/5 dark:bg-primary/10',
        preview.kind === 'product' && 'border-emerald-500/20 bg-emerald-500/5 dark:bg-emerald-500/10',
        preview.kind === 'page' && 'border-sky-500/20 bg-sky-500/5 dark:bg-sky-500/10',
        preview.kind === 'shop' && 'border-amber-500/20 bg-amber-500/5 dark:bg-amber-500/10',
        className
      )}
    >
      <div className="flex items-center justify-between gap-2 flex-wrap">
        <div className="flex items-center gap-2 text-foreground">
          <span className="shrink-0 text-base" aria-hidden>{preview.icon}</span>
          <span className="text-xs font-semibold text-foreground/90">{preview.label}</span>
          <code className="text-[10px] font-mono text-muted-foreground bg-muted/80 px-1.5 py-0.5 rounded">
            {name}
          </code>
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
      {isCodeEdit && (
        <div className="flex items-center gap-1.5 text-[11px] text-muted-foreground">
          <span className="opacity-80" aria-hidden>{'</>'}</span>
          <span>Редактирование кода магазина</span>
        </div>
      )}
      <div className="flex flex-wrap items-center gap-1.5">
        <span className="rounded-full border border-border bg-muted/80 px-2 py-0.5 text-[10px] text-muted-foreground">
          {agentLabel(resolvedAgent)}
        </span>
      </div>
      <ToolPreviewByKind kind={preview.kind} name={name} input={input} result={result} />
      {showRawDetails && (
        <details className="mt-1.5">
          <summary className="text-[11px] text-muted-foreground cursor-pointer hover:text-foreground/80">
            Details
          </summary>
          {hasInput && (
            <div className="mt-1.5">
              <span className="text-[10px] uppercase tracking-wide text-muted-foreground/80">Input</span>
              <pre className="mt-0.5 overflow-x-auto text-[11px] text-muted-foreground whitespace-pre-wrap break-all font-normal bg-muted/50 rounded p-2">
                {input!.length > 400 ? input!.slice(0, 400) + '…' : input}
              </pre>
            </div>
          )}
          {hasResult && (
            <div className="mt-1.5">
              <span className="text-[10px] uppercase tracking-wide text-muted-foreground/80">Result</span>
              <p className="mt-0.5 whitespace-pre-wrap break-words text-xs text-muted-foreground">
                {result!.length > 500 ? result!.slice(0, 500) + '…' : result}
              </p>
            </div>
          )}
        </details>
      )}
    </div>
  )
}

/** Text block: main assistant content (markdown). */
export function TextBlock({ content, className }: { content: string; className?: string }) {
  if (!content.trim()) return null
  return (
    <div className={cn(blockCardClass, 'text-foreground', className)}>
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
    </div>
  )
}
