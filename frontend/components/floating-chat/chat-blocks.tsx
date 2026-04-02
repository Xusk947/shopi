'use client'

import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { cn } from '@/lib/utils'
import type { ToolCall } from './types'

import { getApiBase } from '@/lib/chat-ws'
import {
  Search,
  Type,
  Store,
  Palette,
  Type as FontIcon,
  Brush,
  Package,
  CheckCircle2,
  Check,
  XCircle,
  LucideIcon
} from 'lucide-react'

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

//   Tool preview config: unique icon + label + preview kind per tool  
type ToolPreviewKind =
  | 'theme'      // update_theme -  color swatches
  | 'palette'    // suggest_palette -  palette swatches
  | 'page'       // get_theme_page, update_theme_page -  route
  | 'component'  // get_theme_component, update_theme_component
  | 'product'    // create_product, update_product, etc.
  | 'upload'     // get_upload_url, complete_upload
  | 'shop'       // create_shop, update_shop
  | 'fonts'      // list_google_fonts
  | 'default'

/** Tools that visibly edit store code (theme/page/component) -  show "Editing code" badge. */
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

const PLAN_PREVIEW_MAX = 80

/** Short one-line plan preview for streaming. */
function planPreview(plan: string): string {
  const line = plan.replace(/^#+\s*Plan\s*\n?/i, '').split('\n')[0]?.trim() ?? ''
  return line.length > PLAN_PREVIEW_MAX ? line.slice(0, PLAN_PREVIEW_MAX) + '…' : line
}

/** Compact list of steps during streaming: short plan + one line per tool (icon, label, status). */
export function StreamingStepsCompact({
  plan,
  toolCalls,
  className,
}: {
  plan?: string
  toolCalls: Array<{ name: string; result?: string; agent?: ToolCall['agent'] }>
  className?: string
}) {
  const planLine = plan?.trim() ? planPreview(plan) : null
  return (
    <div className={cn('space-y-2 text-sm', className)}>
      {planLine && (
        <p className="text-muted-foreground text-xs leading-snug truncate" title={planLine}>
          {planLine}
        </p>
      )}
      {toolCalls.length > 0 && (
        <ul className="flex flex-col gap-1">
          {toolCalls.map((tc, i) => {
            const preview = getToolPreview(tc.name)
            const status = tc.result ? 'done' : '…'
            const agent = tc.agent ? agentLabel(tc.agent) : null
            return (
              <li key={i} className="flex items-center gap-2 text-xs text-foreground/90 flex-wrap">
                <span className="shrink-0" aria-hidden>{preview.icon}</span>
                {agent && (
                  <span className="shrink-0 rounded-full border border-border bg-muted/80 px-1.5 py-0.5 text-[10px] text-muted-foreground">
                    {agent}
                  </span>
                )}
                <span className="truncate min-w-0">{preview.label}</span>
                <span className="shrink-0 text-muted-foreground">{status}</span>
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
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
          <span>Storefront code editing</span>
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

//   Create-shop stream: outline minimalism, primary only  
const CREATE_SHOP_STATUS_CONFIG: Record<string, { icon: LucideIcon; label: string }> = {
  'create_shop.status.analyzing': { icon: Search, label: 'Analysis' },
  'create_shop.status.picking_name': { icon: Type, label: 'Shop name' },
  'create_shop.status.creating_shop': { icon: Store, label: 'Creating shop' },
  'create_shop.status.picking_palette': { icon: Palette, label: 'Palette' },
  'create_shop.status.picking_fonts': { icon: FontIcon, label: 'Fonts' },
  'create_shop.status.theme_applied': { icon: Brush, label: 'Theme applied' },
  'create_shop.status.adding_first_product': { icon: Package, label: 'First product' },
  'create_shop.status.first_product_added': { icon: CheckCircle2, label: 'Product added' },
  'create_shop.done': { icon: Check, label: 'Done' },
  'create_shop.error.create_shop': { icon: XCircle, label: 'Create shop error' },
  'create_shop.error.theme': { icon: XCircle, label: 'Theme error' },
  'create_shop.error.create_product': { icon: XCircle, label: 'Product error' },
}

export type CreateShopStepDetail = {
  shopName?: string
  palette?: string[]
  fonts?: { heading?: string; body?: string }
  product?: { title: string; price?: string; imageUrl?: string }
  createdShopId?: string | null
  locale?: string
}

/** Parse create-shop stream content into status blocks and remaining text. */
export function parseCreateShopContent(content: string): {
  statusBlocks: { code: string; detail?: CreateShopStepDetail }[]
  remainingContent: string
} {
  const trimmed = content.trim()
  if (!trimmed) return { statusBlocks: [], remainingContent: '' }
  const lines = trimmed.split(/\r?\n/)
  
  const statusBlocksMap = new Map<string, { code: string; detail?: CreateShopStepDetail }>()
  const otherLines: string[] = []
  
  for (const line of lines) {
    const text = line.trim()
    if (!text) continue
    
    const match = text.match(/^(create_shop\.(?:status\.|error\.)?[\w.]+)(?:\|(.*))?$/)
    if (match) {
      const baseCode = match[1]
      const detailStr = match[2]
      
      const existing = statusBlocksMap.get(baseCode) || { code: baseCode }
      if (detailStr) {
        try {
          existing.detail = { ...existing.detail, ...JSON.parse(detailStr) }
        } catch {
          // ignore invalid json
        }
      }
      statusBlocksMap.set(baseCode, existing)
    } else {
      otherLines.push(line)
    }
  }
  
  const remainingContent = otherLines.join('\n').trim()
  return { statusBlocks: Array.from(statusBlocksMap.values()), remainingContent }
}

const outlineBlockClass =
  'rounded-2xl border border-border/40 bg-muted/20 px-4 py-3 text-sm'

function CreateShopStepDetailView({
  code,
  detail,
}: {
  code: string
  detail?: CreateShopStepDetail | null
}) {
  if (!detail) return null
  
  if (code === 'create_shop.done') {
    return (
      <div className="mt-4 flex flex-col gap-3 pt-3 border-t border-border/50 w-full">
        <p className="text-muted-foreground text-sm">
          {detail.shopName ? `Shop «${detail.shopName}» created.` : 'Shop created.'}
        </p>
        {detail.createdShopId && detail.locale && (
          <a
            href={`/${detail.locale}/dashboard/${detail.createdShopId}`}
            className="inline-flex items-center justify-center rounded-xl bg-primary px-4 py-2.5 text-sm font-medium text-primary-foreground hover:bg-primary/90 transition-colors w-fit"
          >
            Go to shop
          </a>
        )}
      </div>
    )
  }
  
  if (detail.shopName && code === 'create_shop.status.picking_name') {
    return (
      <div className="mt-2 text-xs text-muted-foreground pt-2">
        Name: <span className="font-medium text-foreground">«{detail.shopName}»</span>
      </div>
    )
  }
  
  if (detail.palette && detail.palette.length > 0 && code === 'create_shop.status.picking_palette') {
    return (
      <div className="mt-2 flex flex-wrap gap-2 pt-2">
        {detail.palette.slice(0, 6).map((hex, i) => (
          <div key={i} className="flex items-center gap-1.5 bg-background border border-border/50 rounded-full pl-1 pr-2 py-1">
            <span
              className="h-4 w-4 rounded-full border border-border/50 shrink-0"
              style={{ backgroundColor: hex }}
              title={hex}
            />
            <span className="text-[10px] font-mono text-muted-foreground uppercase">{hex}</span>
          </div>
        ))}
      </div>
    )
  }
  
  if (detail.fonts && code === 'create_shop.status.picking_fonts') {
    return (
      <div className="mt-2 flex flex-wrap gap-3 pt-2 text-xs">
        {detail.fonts.heading && (
          <div className="flex flex-col gap-0.5">
            <span className="text-[10px] text-muted-foreground uppercase tracking-wide">Headings</span>
            <span className="font-medium text-foreground bg-background border border-border/50 rounded-lg px-2 py-1">{detail.fonts.heading}</span>
          </div>
        )}
        {detail.fonts.body && (
          <div className="flex flex-col gap-0.5">
            <span className="text-[10px] text-muted-foreground uppercase tracking-wide">Text</span>
            <span className="font-medium text-foreground bg-background border border-border/50 rounded-lg px-2 py-1">{detail.fonts.body}</span>
          </div>
        )}
      </div>
    )
  }
  
  if (detail.product && (code === 'create_shop.status.first_product_added' || code === 'create_shop.status.adding_first_product')) {
    const p = detail.product
    return (
      <div className="mt-3 flex items-center gap-3 bg-background border border-border/50 rounded-xl p-2 max-w-sm">
        {p.imageUrl ? (
          <div className="h-12 w-12 rounded-lg bg-muted/50 shrink-0 overflow-hidden">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src={p.imageUrl.startsWith('/cdn/') ? getApiBase() + p.imageUrl : p.imageUrl} alt="" className="w-full h-full object-cover" />
          </div>
        ) : (
          <div className="h-12 w-12 rounded-lg bg-muted/30 flex items-center justify-center text-muted-foreground shrink-0">
            <Package className="h-5 w-5" />
          </div>
        )}
        <div className="flex flex-col min-w-0">
          <p className="text-sm font-medium text-foreground truncate">{p.title}</p>
          {p.price && <p className="text-xs text-muted-foreground">{p.price}</p>}
        </div>
      </div>
    )
  }
  
  return null
}

export function CreateShopStatusBlock({
  code,
  detail,
  className,
}: {
  code: string
  detail?: CreateShopStepDetail | null
  className?: string
}) {
  const config = CREATE_SHOP_STATUS_CONFIG[code] ?? { icon: Check, label: code }
  const isError = code.startsWith('create_shop.error.')
  const Icon = config.icon
  
  return (
    <div
      className={cn(
        outlineBlockClass,
        'flex flex-col gap-0 min-w-0',
        className
      )}
    >
      <div className="flex items-center gap-3 font-medium min-w-0">
        <Icon className={cn("h-4 w-4 shrink-0", isError ? "text-destructive" : "text-primary")} />
        <span className="text-foreground truncate">{config.label}</span>
      </div>
      <CreateShopStepDetailView code={code} detail={detail} />
    </div>
  )
}

export function CreateShopAssistantContent({
  content,
  createdShopId,
  createdShopName,
  locale,
  showStreamingCursor,
  className,
}: {
  content: string
  createdShopId?: string | null
  createdShopName?: string | null
  locale: string
  showStreamingCursor?: boolean
  className?: string
}) {
  const { statusBlocks, remainingContent } = parseCreateShopContent(content)
  const hasStatus = statusBlocks.length > 0
  const hasRest = remainingContent.length > 0
  const showButton = createdShopId && createdShopId.length > 0

  if (!hasStatus && !hasRest && !showButton) {
    return showStreamingCursor ? <span className="animate-pulse">▌</span> : null
  }

  const doneDetail: CreateShopStepDetail | undefined =
    createdShopName ? { shopName: createdShopName, createdShopId, locale } : { createdShopId, locale }

  return (
    <div className={cn('flex flex-col gap-3 text-sm leading-relaxed break-words overflow-hidden min-w-0', className)}>
      {hasStatus && (
        <div className="flex flex-col gap-2">
          {statusBlocks.map((b, i) => (
            <CreateShopStatusBlock
              key={`${b.code}-${i}`}
              code={b.code}
              detail={b.code === 'create_shop.done' ? { ...b.detail, ...doneDetail } : b.detail}
            />
          ))}
        </div>
      )}
      {hasRest && (
        <div className={cn(outlineBlockClass, 'text-foreground')}>
          <ReactMarkdown remarkPlugins={[remarkGfm]} components={{
            p: ({ children }) => <p className="mb-2 last:mb-0 break-words text-sm">{children}</p>,
            ul: ({ children }) => <ul className="list-disc pl-4 space-y-1 my-2">{children}</ul>,
            ol: ({ children }) => <ol className="list-decimal pl-4 space-y-1 my-2">{children}</ol>,
            li: ({ children }) => <li className="text-sm">{children}</li>,
            strong: ({ children }) => <strong className="font-semibold">{children}</strong>,
          }}>
            {remainingContent}
          </ReactMarkdown>
        </div>
      )}
      {showStreamingCursor && <span className="animate-pulse">▌</span>}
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
