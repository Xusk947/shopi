'use client'

import React, { useState, useMemo, useRef, useCallback } from 'react'
import { Radius } from 'lucide-react'
import { cn } from '@/lib/utils'

// ─── Predefined sizes ────────────────────────────────────────────────────────

type RadiusPreset = { cls: string; label: string; px: number }

const PRESETS: RadiusPreset[] = [
  { cls: 'rounded-none', label: 'None',  px: 0 },
  { cls: 'rounded-sm',   label: 'XS',    px: 2 },
  { cls: 'rounded',      label: 'SM',    px: 4 },
  { cls: 'rounded-md',   label: 'MD',    px: 6 },
  { cls: 'rounded-lg',   label: 'LG',    px: 8 },
  { cls: 'rounded-xl',   label: 'XL',    px: 12 },
  { cls: 'rounded-2xl',  label: '2XL',   px: 16 },
  { cls: 'rounded-3xl',  label: '3XL',   px: 24 },
  { cls: 'rounded-full', label: 'Full',  px: 9999 },
]
const PRESET_CLASSES = new Set(PRESETS.map(p => p.cls))

// ─── Extraction ──────────────────────────────────────────────────────────────

export type RadiusEntry = {
  cls: string       // full token, e.g. 'rounded-lg' or 'hover:rounded-md'
  base: string      // just the base class, e.g. 'rounded-lg'
  variant: string   // '' | 'hover' | 'dark' | 'md' etc
}

/** Extract all unique rounded-* tokens from className strings in MDX. */
export function extractRadiusEntries (mdxBody: string): RadiusEntry[] {
  const CLASS_RE = /class(?:Name)?=(?:["'`]([^"'`]+)["'`]|\{["'`]([^"'`]+)["'`]\})/g
  // Match optional variant then rounded-xxx or rounded-[arbitrary]
  const ROUNDED_RE = /(?:([\w-]+):)?(rounded(?:-(?:none|sm|md|lg|xl|2xl|3xl|full|t|b|l|r|tl|tr|bl|br)(?:-(?:none|sm|md|lg|xl|2xl|3xl|full|\[[^\]]+\]))?|\[[^\]]+\])?)\b/g

  const seen = new Set<string>()
  const result: RadiusEntry[] = []

  let cm: RegExpExecArray | null
  while ((cm = CLASS_RE.exec(mdxBody)) !== null) {
    const classStr = cm[1] ?? cm[2]
    if (!classStr) continue
    ROUNDED_RE.lastIndex = 0
    let m: RegExpExecArray | null
    while ((m = ROUNDED_RE.exec(classStr)) !== null) {
      const variant = m[1] ?? ''
      const base = m[2]
      if (!base) continue
      const cls = variant ? `${variant}:${base}` : base
      if (!seen.has(cls)) {
        seen.add(cls)
        result.push({ cls, base, variant })
      }
    }
  }
  return result
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

function classToPreset (cls: string): RadiusPreset | null {
  return PRESETS.find(p => p.cls === cls) ?? null
}

/** If cls is arbitrary e.g. rounded-[20px], extract the inner value. */
function getArbitraryValue (base: string): string | null {
  const m = base.match(/^rounded-\[([^\]]+)\]$/)
  return m ? m[1] : null
}

/** Build a tailwind class from a base name (without variant). */
function buildBase (value: string): string {
  if (PRESET_CLASSES.has(value)) return value
  // Might already be a full arbitrary class
  if (value.startsWith('rounded-[') && value.endsWith(']')) return value
  // Raw value like "20px" → rounded-[20px]
  if (value && !value.startsWith('rounded')) return `rounded-[${value}]`
  return value || 'rounded'
}

// ─── Radius preview swatch ───────────────────────────────────────────────────

function RadiusSwatch ({ px, className }: { px: number; className?: string }) {
  const r = Math.min(px, 14)
  return (
    <svg
      width={20}
      height={20}
      viewBox="0 0 20 20"
      className={cn('shrink-0', className)}
      aria-hidden
    >
      <rect
        x={2} y={2} width={16} height={16}
        rx={r} ry={r}
        fill="none"
        stroke="currentColor"
        strokeWidth={1.5}
        className="text-muted-foreground"
      />
    </svg>
  )
}

// ─── Component ───────────────────────────────────────────────────────────────

type Props = {
  mdxBody: string
  onSave: (newBody: string) => void
  onLivePreview?: (from: string, to: string) => void
  saving?: boolean
}

export function MdxRadiusEditor ({ mdxBody, onSave, onLivePreview, saving }: Props) {
  const entries = useMemo(() => extractRadiusEntries(mdxBody), [mdxBody])

  // overrides[original cls] = current edited base (without variant)
  const [overrides, setOverrides] = useState<Record<string, string>>({})
  const [customOpen, setCustomOpen] = useState<Record<string, boolean>>({})
  const [customInputs, setCustomInputs] = useState<Record<string, string>>({})

  // Tracks what's ACTUALLY patched in the iframe DOM: originalCls → last sent full class
  const domStateRef = useRef<Record<string, string>>({})

  // Fresh copy of mdxBody and overrides for use inside debounced save callbacks
  const mdxBodyRef = useRef(mdxBody)
  mdxBodyRef.current = mdxBody
  const overridesRef = useRef(overrides)
  overridesRef.current = overrides

  // Debounce timer -  only one DB write fires after user stops clicking
  const saveTimerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)

  if (entries.length === 0) {
    return (
      <p className="text-xs text-muted-foreground italic">
        No border-radius classes (rounded-*) found in this MDX.
      </p>
    )
  }

  const getCurrentBase = (entry: RadiusEntry): string =>
    overrides[entry.cls] ?? entry.base

  const apply = useCallback((entry: RadiusEntry, newBase: string) => {
    if (!newBase) return
    const currentBase = overridesRef.current[entry.cls] ?? entry.base
    if (newBase === currentBase) return

    const newFull = entry.variant ? `${entry.variant}:${newBase}` : newBase

    // --- Live preview: use what's actually in the DOM as `from` ---
    const domCurrent = domStateRef.current[entry.cls] ?? entry.cls
    onLivePreview?.(domCurrent, newFull)
    domStateRef.current[entry.cls] = newFull

    // Update UI state
    setOverrides(o => ({ ...o, [entry.cls]: newBase }))
    setCustomOpen(o => { const n = { ...o }; delete n[entry.cls]; return n })

    // --- Debounced save: rebuild full body from ALL overrides at save time ---
    clearTimeout(saveTimerRef.current)
    saveTimerRef.current = setTimeout(() => {
      // Use refs to get the latest values at save time (avoid stale closures)
      let body = mdxBodyRef.current
      const allOverrides = overridesRef.current
      for (const [origCls, base] of Object.entries(allOverrides)) {
        const ent = entries.find(e => e.cls === origCls)
        if (!ent) continue
        const full = ent.variant ? `${ent.variant}:${base}` : base
        const esc = origCls.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
        body = body.replace(
          new RegExp(`(?<=[\\s"'\`])${esc}(?=[\\s"'\`]|$)`, 'g'),
          full
        )
      }
      onSave(body)
    }, 400)
  }, [entries, onLivePreview, onSave])

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-1.5 mb-1">
        <Radius className="h-3.5 w-3.5 text-muted-foreground" />
        <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
          Border radius
        </span>
        {saving && <span className="ml-auto text-[10px] text-muted-foreground animate-pulse">Saving…</span>}
      </div>

      {entries.map(entry => {
        const currentBase = getCurrentBase(entry)
        const preset = classToPreset(currentBase)
        const arbitraryVal = getArbitraryValue(currentBase)
        const isCustom = !preset && !!currentBase
        const isCustomPanelOpen = !!customOpen[entry.cls]

        return (
          <div key={entry.cls} className="space-y-1.5">
            <div className="flex items-center gap-1.5">
              <RadiusSwatch px={preset?.px ?? (isCustom ? 8 : 0)} />
              <span className="text-[10px] text-muted-foreground font-mono flex-1 truncate">
                {entry.variant
                  ? <><span className="text-amber-500">{entry.variant}:</span>{entry.base}</>
                  : entry.cls}
              </span>
            </div>

            {/* Preset buttons */}
            <div className="flex flex-wrap gap-1">
              {PRESETS.map(p => (
                <button
                  key={p.cls}
                  type="button"
                  title={p.cls}
                  onClick={() => apply(entry, p.cls)}
                  className={cn(
                    'h-6 px-1.5 text-[10px] rounded border transition-colors',
                    currentBase === p.cls
                      ? 'bg-primary text-primary-foreground border-primary'
                      : 'border-input bg-background text-muted-foreground hover:border-primary hover:text-foreground'
                  )}
                >
                  {p.label}
                </button>
              ))}

              {/* Custom toggle */}
              <button
                type="button"
                title="Custom value (e.g. 20px, 1.5rem)"
                onClick={() => setCustomOpen(o => ({ ...o, [entry.cls]: !o[entry.cls] }))}
                className={cn(
                  'h-6 px-1.5 text-[10px] rounded border transition-colors',
                  isCustomPanelOpen || isCustom
                    ? 'bg-primary text-primary-foreground border-primary'
                    : 'border-input bg-background text-muted-foreground hover:border-primary hover:text-foreground'
                )}
              >
                {isCustom ? (arbitraryVal ?? currentBase) : '…'}
              </button>
            </div>

            {/* Custom value input */}
            {isCustomPanelOpen && (
              <div className="flex gap-1">
                <input
                  type="text"
                  autoFocus
                  placeholder="20px, 1rem, 50%…"
                  value={customInputs[entry.cls] ?? (arbitraryVal ?? '')}
                  onChange={e => setCustomInputs(i => ({ ...i, [entry.cls]: e.target.value }))}
                  onKeyDown={e => {
                    if (e.key === 'Enter') {
                      const val = (customInputs[entry.cls] ?? '').trim()
                      if (val) apply(entry, buildBase(val))
                    }
                    if (e.key === 'Escape') setCustomOpen(o => ({ ...o, [entry.cls]: false }))
                  }}
                  className={cn(
                    'flex-1 h-7 rounded-md border border-input bg-background px-2 text-xs font-mono',
                    'focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring'
                  )}
                />
                <button
                  type="button"
                  onClick={() => {
                    const val = (customInputs[entry.cls] ?? '').trim()
                    if (val) apply(entry, buildBase(val))
                  }}
                  className="h-7 px-2 text-xs rounded-md bg-primary text-primary-foreground hover:bg-primary/90 shrink-0"
                >
                  Apply
                </button>
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}
