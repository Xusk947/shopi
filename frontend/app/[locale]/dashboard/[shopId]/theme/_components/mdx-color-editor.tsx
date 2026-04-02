'use client'

import React, { useState, useMemo, useRef, useCallback } from 'react'
import { Palette } from 'lucide-react'
import { cn } from '@/lib/utils'

// ─── Tailwind color palette (subset) ─────────────────────────────────────────
const TW: Record<string, string> = {
  black: '#000000', white: '#ffffff', transparent: 'transparent',
  'slate-50': '#f8fafc', 'slate-100': '#f1f5f9', 'slate-200': '#e2e8f0',
  'slate-300': '#cbd5e1', 'slate-400': '#94a3b8', 'slate-500': '#64748b',
  'slate-600': '#475569', 'slate-700': '#334155', 'slate-800': '#1e293b', 'slate-900': '#0f172a',
  'gray-50': '#f9fafb', 'gray-100': '#f3f4f6', 'gray-200': '#e5e7eb',
  'gray-300': '#d1d5db', 'gray-400': '#9ca3af', 'gray-500': '#6b7280',
  'gray-600': '#4b5563', 'gray-700': '#374151', 'gray-800': '#1f2937', 'gray-900': '#111827',
  'zinc-900': '#18181b', 'zinc-800': '#27272a', 'zinc-700': '#3f3f46', 'zinc-600': '#52525b',
  'zinc-500': '#71717a', 'zinc-400': '#a1a1aa', 'zinc-300': '#d4d4d8', 'zinc-200': '#e4e4e7',
  'zinc-100': '#f4f4f5', 'zinc-50': '#fafafa',
  'neutral-900': '#171717', 'neutral-800': '#262626',
  'red-400': '#f87171', 'red-500': '#ef4444', 'red-600': '#dc2626', 'red-700': '#b91c1c',
  'orange-400': '#fb923c', 'orange-500': '#f97316', 'orange-600': '#ea580c',
  'amber-400': '#fbbf24', 'amber-500': '#f59e0b', 'amber-600': '#d97706',
  'yellow-400': '#facc15', 'yellow-500': '#eab308',
  'lime-500': '#84cc16', 'lime-600': '#65a30d',
  'green-400': '#4ade80', 'green-500': '#22c55e', 'green-600': '#16a34a',
  'emerald-400': '#34d399', 'emerald-500': '#10b981', 'emerald-600': '#059669',
  'teal-500': '#14b8a6', 'teal-600': '#0d9488',
  'cyan-500': '#06b6d4', 'cyan-600': '#0891b2',
  'sky-500': '#0ea5e9', 'sky-600': '#0284c7',
  'blue-400': '#60a5fa', 'blue-500': '#3b82f6', 'blue-600': '#2563eb', 'blue-700': '#1d4ed8',
  'indigo-500': '#6366f1', 'indigo-600': '#4f46e5',
  'violet-500': '#8b5cf6', 'violet-600': '#7c3aed',
  'purple-500': '#a855f7', 'purple-600': '#9333ea',
  'pink-400': '#f472b6', 'pink-500': '#ec4899', 'pink-600': '#db2777',
  'rose-500': '#f43f5e', 'rose-600': '#e11d48',
}

const PROP_LABELS: Record<string, string> = {
  text: 'Text',
  bg: 'Background',
  border: 'Border',
  ring: 'Ring',
  from: 'Gradient from',
  to: 'Gradient to',
  via: 'Gradient via',
}

export type ColorEntry = {
  prop: string      // 'text' | 'bg' | 'border' ...
  cls: string       // full token including variant, e.g. 'hover:bg-black'
  baseColor: string // just 'black' or 'gray-900'
  variant: string   // '' | 'hover' | 'dark' | 'md' etc
}

/** Extract unique Tailwind color class entries from MDX body.
 *  Handles: className="…", className={"…"}, and variant prefixes like hover:bg-black.
 */
export function extractColorEntries (mdxBody: string): ColorEntry[] {
  // Match quoted className strings and JSX expression strings: className="…", className={"…"}
  const CLASS_RE = /class(?:Name)?=(?:["'`]([^"'`]+)["'`]|\{["'`]([^"'`]+)["'`]\})/g
  // Match optional variant prefix then a color property + color value
  const COLOR_RE = /(?:([\w-]+):)?(text|bg|border|ring|from|to|via)-((?:[a-z]+-\d{2,3}|[a-z]+-\d{3}|black|white|transparent|current|inherit|secondary|primary|muted|accent|foreground|background|destructive|card|popover|input|border|ring))\b/g

  const seen = new Set<string>()
  const result: ColorEntry[] = []

  let cm: RegExpExecArray | null
  while ((cm = CLASS_RE.exec(mdxBody)) !== null) {
    const classStr = cm[1] ?? cm[2]
    if (!classStr) continue
    let m: RegExpExecArray | null
    COLOR_RE.lastIndex = 0
    while ((m = COLOR_RE.exec(classStr)) !== null) {
      const variant = m[1] ?? ''
      const prop = m[2]
      const baseColor = m[3]
      const cls = variant ? `${variant}:${prop}-${baseColor}` : `${prop}-${baseColor}`
      if (!seen.has(cls)) {
        seen.add(cls)
        result.push({ prop, cls, baseColor, variant })
      }
    }
  }
  return result
}

// shadcn semantic colors → CSS custom properties
// These are the variable names from globals.css / @theme inline
const SHADCN_VARS: Record<string, string> = {
  foreground:             'var(--foreground)',
  background:             'var(--background)',
  primary:                'var(--primary)',
  'primary-foreground':   'var(--primary-foreground)',
  secondary:              'var(--secondary)',
  'secondary-foreground': 'var(--secondary-foreground)',
  muted:                  'var(--muted)',
  'muted-foreground':     'var(--muted-foreground)',
  accent:                 'var(--accent)',
  'accent-foreground':    'var(--accent-foreground)',
  destructive:            'var(--destructive)',
  card:                   'var(--card)',
  'card-foreground':      'var(--card-foreground)',
  popover:                'var(--popover)',
  'popover-foreground':   'var(--popover-foreground)',
  border:                 'var(--border)',
  input:                  'var(--input)',
  ring:                   'var(--ring)',
}

function ColorSwatch ({ color, className }: { color: string; className?: string }) {
  const cssVar = SHADCN_VARS[color]
  if (cssVar) {
    return (
      <span
        className={cn('inline-block h-4 w-4 rounded border border-border shrink-0', className)}
        style={{ background: cssVar }}
        title={`var(--${color})`}
      />
    )
  }
  const hex = TW[color]
  if (!hex || hex === 'transparent') {
    return (
      <span className={cn('inline-block h-4 w-4 rounded border border-border bg-[repeating-conic-gradient(#ccc_0%_25%,white_0%_50%)] bg-[length:8px_8px]', className)} />
    )
  }
  return (
    <span
      className={cn('inline-block h-4 w-4 rounded border border-border shrink-0', className)}
      style={{ background: hex }}
    />
  )
}

type Props = {
  mdxBody: string
  onSave: (newBody: string) => void
  onLivePreview?: (from: string, to: string) => void
  saving?: boolean
  disableAutoSave?: boolean
}

export function MdxColorEditor ({ mdxBody, onSave, onLivePreview, saving, disableAutoSave }: Props) {
  const entries = useMemo(() => extractColorEntries(mdxBody), [mdxBody])
  const [overrides, setOverrides] = useState<Record<string, string>>({})

  // Single ref that always holds the latest values -  updated via effect
  const latestRef = useRef({ mdxBody, overrides, onSave })
  React.useEffect(() => { latestRef.current = { mdxBody, overrides, onSave } })

  // What's actually patched in the iframe DOM right now
  const domStateRef = useRef<Record<string, string>>({})
  const saveTimerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)

  const buildReplacedBody = useCallback((body: string, allOverrides: Record<string, string>) => {
    for (const [origCls, newCls] of Object.entries(allOverrides)) {
      if (!newCls || newCls === origCls) continue
      const esc = origCls.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
      body = body.replace(new RegExp(`(?<=[\\s"'\`])${esc}(?=[\\s"'\`]|$)`, 'g'), newCls)
    }
    return body
  }, [])

  const scheduleSave = useCallback(() => {
    if (disableAutoSave) return
    clearTimeout(saveTimerRef.current)
    saveTimerRef.current = setTimeout(() => {
      const { mdxBody: body, overrides: allOverrides, onSave: save } = latestRef.current
      save(buildReplacedBody(body, allOverrides))
    }, 400)
  }, [buildReplacedBody, disableAutoSave])

  const handleChange = useCallback((originalCls: string, newCls: string) => {
    const domCurrent = domStateRef.current[originalCls] ?? originalCls
    setOverrides(o => ({ ...o, [originalCls]: newCls }))
    if (newCls && newCls !== domCurrent) {
      onLivePreview?.(domCurrent, newCls)
      domStateRef.current[originalCls] = newCls
    }
    scheduleSave()
  }, [onLivePreview, scheduleSave])

  // On blur/Enter: flush immediately without waiting for debounce
  const handleSave = useCallback((originalCls: string) => {
    if (disableAutoSave) return
    const { overrides: allOverrides, mdxBody: body, onSave: save } = latestRef.current
    const newCls = (allOverrides[originalCls] ?? '').trim()
    if (!newCls || newCls === originalCls) return
    clearTimeout(saveTimerRef.current)
    save(buildReplacedBody(body, allOverrides))
  }, [buildReplacedBody, disableAutoSave])

  if (entries.length === 0) {
    return (
      <p className="text-xs text-muted-foreground italic">
        No Tailwind color classes found in this MDX.
      </p>
    )
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center gap-1.5 mb-2">
        <Palette className="h-3.5 w-3.5 text-muted-foreground" />
        <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
          Color classes
        </span>
      </div>

      {entries.map(({ prop, cls, variant }) => {
        const currentCls = overrides[cls] ?? cls
        // Extract the base color from the current token, stripping optional "variant:" prefix
        const baseToken = currentCls.includes(':') ? currentCls.split(':').slice(1).join(':') : currentCls
        const currentColor = baseToken.split('-').slice(1).join('-')
        const isDirty = (overrides[cls] ?? cls) !== cls
        const label = `${PROP_LABELS[prop] ?? prop}${variant ? ` (${variant})` : ''}`

        return (
          <div key={cls} className="space-y-1">
            <span className="text-[10px] text-muted-foreground">
              {label}
            </span>
            <div className="flex items-center gap-1.5">
              <ColorSwatch color={currentColor} />
              <input
                type="text"
                value={currentCls}
                onChange={e => handleChange(cls, e.target.value)}
                onBlur={() => handleSave(cls)}
                onKeyDown={e => { if (e.key === 'Enter') handleSave(cls) }}
                className={cn(
                  'flex-1 h-7 rounded-md border border-input bg-background px-2 text-xs font-mono',
                  'focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring',
                  isDirty && 'border-amber-400'
                )}
                placeholder={cls}
                title="Tailwind class (e.g. bg-black → bg-gray-900). Press Enter to apply."
              />
            </div>
          </div>
        )
      })}

      {saving && (
        <p className="text-[10px] text-muted-foreground animate-pulse">Saving…</p>
      )}
    </div>
  )
}
