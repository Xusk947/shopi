'use client'

import React, { useState, useEffect, useRef, useCallback } from 'react'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { FontPicker } from './font-picker'
import { cn } from '@/lib/utils'
import type { shops } from '@/lib/client'

const HEX_RE = /^#[0-9a-fA-F]{6}$/

/**
 * Color picker that always shows the correct color.
 * Uses an invisible <input type="color"> overlaid on a visible <span>
 * styled with background-color -  avoids browser/OS inconsistencies where
 * `input[type=color]` with `bg-transparent` shows nothing.
 */
function ColorPicker ({ value, onChange, label }: { value: string; onChange: (v: string) => void; label: string }) {
  const safeHex = HEX_RE.test(value) ? value : '#000000'
  return (
    <label className="relative h-7 w-7 shrink-0 cursor-pointer block">
      <span
        className="block h-7 w-7 rounded border border-border"
        style={{ backgroundColor: safeHex }}
        aria-hidden
      />
      <input
        type="color"
        value={safeHex}
        onChange={e => onChange(e.target.value)}
        aria-label={`${label} color picker`}
        className="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
      />
    </label>
  )
}

const RADIUS_PRESETS = [
  { label: 'None',    value: '0px' },
  { label: 'XS',      value: '0.25rem' },
  { label: 'SM',      value: '0.375rem' },
  { label: 'MD',      value: '0.5rem' },
  { label: 'Default', value: '0.625rem' },
  { label: 'LG',      value: '0.75rem' },
  { label: 'XL',      value: '1rem' },
  { label: '2XL',     value: '1.5rem' },
] as const

const DEBOUNCE_MS = 500
const SAVED_FLASH_MS = 1500

export type ThemeVisualFields = {
  primary_color: string
  background_color: string
  accent_color: string
  text_color: string
  text_muted_color: string
  font_heading: string
  font_body: string
  header_style: string
  border_radius: string
}

// 'idle'  -  clean, nothing to show
// 'dirty' -  user changed something, waiting for debounce → yellow pulsing dot
// 'saved' -  just saved → green dot, disappears after SAVED_FLASH_MS
type SaveStatus = 'idle' | 'dirty' | 'saved'

function toFields (t: shops.Theme): ThemeVisualFields {
  return {
    primary_color: t.primary_color ?? '',
    background_color: t.background_color ?? '',
    accent_color: t.accent_color ?? '',
    text_color: t.text_color ?? '',
    text_muted_color: t.text_muted_color ?? '',
    font_heading: t.font_heading ?? '',
    font_body: t.font_body ?? '',
    header_style: t.header_style ?? '',
    border_radius: t.border_radius ?? ''
  }
}

type Props = {
  shopTheme: shops.Theme
  onSave: (params: Partial<ThemeVisualFields>) => void | Promise<void>
  disableAutoSave?: boolean
}

export function ThemeVisualSettings ({ shopTheme, onSave, disableAutoSave }: Props) {
  const [fields, setFields] = useState<ThemeVisualFields>(() => toFields(shopTheme))
  const [status, setStatus] = useState<SaveStatus>('idle')

  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const flashTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const isMountedRef = useRef(false)

  // Sync from parent when shopTheme changes (e.g. after import) without marking dirty
  useEffect(() => {
    setFields(toFields(shopTheme))
    setStatus('idle')
  }, [shopTheme])

  const triggerSave = useCallback(async (f: ThemeVisualFields) => {
    if (flashTimerRef.current) clearTimeout(flashTimerRef.current)
    try {
      await Promise.resolve(onSave(f))
    } finally {
      setStatus('saved')
      flashTimerRef.current = setTimeout(() => setStatus('idle'), SAVED_FLASH_MS)
    }
  }, [onSave])

  useEffect(() => {
    if (!isMountedRef.current) {
      isMountedRef.current = true
      return
    }
    // If auto-save is disabled (e.g. AI is working), do not schedule save
    if (disableAutoSave) {
      if (timerRef.current) clearTimeout(timerRef.current)
      return
    }
    // Mark dirty immediately
    setStatus('dirty')
    if (timerRef.current) clearTimeout(timerRef.current)
    timerRef.current = setTimeout(() => {
      timerRef.current = null
      triggerSave(fields)
    }, DEBOUNCE_MS)
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current)
    }
  }, [fields, disableAutoSave]) // eslint-disable-line react-hooks/exhaustive-deps

  const update = (key: keyof ThemeVisualFields, value: string) => {
    setFields(prev => ({ ...prev, [key]: value }))
  }

  return (
    <div className="space-y-3">
      {/* ── Save-state indicator ── */}
      <div className="flex items-center justify-between">
        <span className="text-[10px] text-muted-foreground uppercase tracking-wider select-none">
          Colors &amp; style
        </span>
        <SaveDot status={status} />
      </div>

      <div className="grid grid-cols-2 gap-2">
        {(
          [
            ['primary_color',    'Primary',    '--primary, --ring'],
            ['background_color', 'Background', '--background, --card, --popover'],
            ['accent_color',     'Accent',     '--accent, --secondary, --muted'],
            ['text_color',       'Text',       '--foreground, --card-foreground'],
            ['text_muted_color', 'Text muted', '--muted-foreground'],
          ] as const
        ).map(([key, lbl, vars]) => (
          <div key={key} className={cn('space-y-1', key === 'text_muted_color' && 'col-span-2')}>
            <div className="flex items-baseline justify-between gap-1">
              <Label className="text-xs">{lbl}</Label>
              <span className="text-[9px] text-muted-foreground/60 font-mono leading-none">{vars}</span>
            </div>
            <div className="flex items-center gap-1.5">
              <ColorPicker
                value={fields[key]}
                onChange={v => update(key, v)}
                label={lbl}
              />
              <Input
                type="text"
                aria-label={`${lbl} hex value`}
                value={fields[key]}
                onChange={e => update(key, e.target.value)}
                className="h-7 font-mono text-xs min-w-0"
              />
            </div>
          </div>
        ))}

        <div className="space-y-1.5 col-span-2">
          <Label className="text-xs">Font heading</Label>
          <FontPicker
            value={fields.font_heading}
            onSelect={v => update('font_heading', v)}
            placeholder="Select heading font…"
          />
        </div>
        <div className="space-y-1.5 col-span-2">
          <Label className="text-xs">Font body</Label>
          <FontPicker
            value={fields.font_body}
            onSelect={v => update('font_body', v)}
            placeholder="Select body font…"
          />
        </div>

        <div className="space-y-1.5">
          <Label className="text-xs">Header style</Label>
          <Input
            type="text"
            aria-label="Header style"
            value={fields.header_style}
            onChange={e => update('header_style', e.target.value)}
            className="h-7 text-xs"
          />
        </div>

        <div className="space-y-1.5 col-span-2">
          <Label className="text-xs">Border radius</Label>
          <div className="flex flex-wrap gap-1">
            {RADIUS_PRESETS.map(({ label, value }) => (
              <button
                key={value}
                type="button"
                onClick={() => update('border_radius', value)}
                className={cn(
                  'px-2 h-6 text-[11px] border rounded transition-colors',
                  fields.border_radius === value
                    ? 'bg-foreground text-background border-foreground'
                    : 'bg-background text-muted-foreground border-border hover:border-muted-foreground/50'
                )}
                style={{ borderRadius: value && /^\d/.test(value) ? value : undefined }}
              >
                {label}
              </button>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}

// ─── Save-state dot indicator ─────────────────────────────────────────────────

function SaveDot ({ status }: { status: SaveStatus }) {
  if (status === 'idle') return null

  return (
    <span
      className={cn(
        'inline-flex items-center gap-1 text-[10px] font-medium px-1.5 py-0.5 rounded-full transition-all duration-300',
        status === 'dirty' && 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900/40 dark:text-yellow-400',
        status === 'saved' && 'bg-green-100 text-green-700 dark:bg-green-900/40 dark:text-green-400'
      )}
    >
      <span
        className={cn(
          'inline-block w-1.5 h-1.5 rounded-full',
          status === 'dirty' && 'bg-yellow-500 animate-pulse',
          status === 'saved' && 'bg-green-500'
        )}
      />
      {status === 'dirty' ? 'Unsaved' : 'Saved'}
    </span>
  )
}
