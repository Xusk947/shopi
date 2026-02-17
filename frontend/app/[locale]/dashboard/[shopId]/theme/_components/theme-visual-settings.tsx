'use client'

import React, { useState, useEffect, useRef } from 'react'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import type { shops } from '@/lib/client'

const DEBOUNCE_MS = 500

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
  onSave: (params: Partial<ThemeVisualFields>) => void
}

export function ThemeVisualSettings ({ shopTheme, onSave }: Props) {
  const [fields, setFields] = useState<ThemeVisualFields>(() => toFields(shopTheme))
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const isMountedRef = useRef(false)

  useEffect(() => {
    setFields(toFields(shopTheme))
  }, [shopTheme])

  useEffect(() => {
    if (!isMountedRef.current) {
      isMountedRef.current = true
      return
    }
    if (timerRef.current) clearTimeout(timerRef.current)
    timerRef.current = setTimeout(() => {
      timerRef.current = null
      onSave(fields)
    }, DEBOUNCE_MS)
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current)
    }
  }, [fields, onSave])

  const update = (key: keyof ThemeVisualFields, value: string) => {
    setFields(prev => ({ ...prev, [key]: value }))
  }

  return (
    <div className="space-y-3">
      <div className="grid grid-cols-2 gap-2">
        {(
          [
            ['primary_color', 'Primary', true],
            ['background_color', 'Background', true],
            ['accent_color', 'Accent', true],
            ['text_color', 'Text', true],
          ] as const
        ).map(([key, lbl]) => (
          <div key={key} className="space-y-1.5">
            <Label className="text-xs">{lbl}</Label>
            <div className="flex items-center gap-1.5">
              <input
                type="color"
                aria-label={`${lbl} color picker`}
                value={fields[key] && /^#[0-9a-fA-F]{6}$/.test(fields[key]) ? fields[key] : '#000000'}
                onChange={e => update(key, e.target.value)}
                className="h-7 w-7 rounded cursor-pointer border border-border bg-transparent p-0.5 shrink-0"
              />
              <Input
                type="text"
                aria-label={`${lbl} color hex value`}
                value={fields[key]}
                onChange={e => update(key, e.target.value)}
                className="h-7 font-mono text-xs min-w-0"
              />
            </div>
          </div>
        ))}

        <div className="space-y-1.5 col-span-2">
          <Label className="text-xs">Text muted</Label>
          <div className="flex items-center gap-1.5">
            <input
              type="color"
              aria-label="Text muted color picker"
              value={fields.text_muted_color && /^#[0-9a-fA-F]{6}$/.test(fields.text_muted_color) ? fields.text_muted_color : '#000000'}
              onChange={e => update('text_muted_color', e.target.value)}
              className="h-7 w-7 rounded cursor-pointer border border-border bg-transparent p-0.5 shrink-0"
            />
            <Input
              type="text"
              aria-label="Text muted color hex value"
              value={fields.text_muted_color}
              onChange={e => update('text_muted_color', e.target.value)}
              className="h-7 font-mono text-xs"
            />
          </div>
        </div>

        <div className="space-y-1.5 col-span-2">
          <Label className="text-xs">Font heading</Label>
          <Input
            type="text"
            aria-label="Font heading"
            value={fields.font_heading}
            onChange={e => update('font_heading', e.target.value)}
            className="h-7 text-xs"
          />
        </div>
        <div className="space-y-1.5 col-span-2">
          <Label className="text-xs">Font body</Label>
          <Input
            type="text"
            aria-label="Font body"
            value={fields.font_body}
            onChange={e => update('font_body', e.target.value)}
            className="h-7 text-xs"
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
        <div className="space-y-1.5">
          <Label className="text-xs">Border radius</Label>
          <Input
            type="text"
            aria-label="Border radius"
            value={fields.border_radius}
            onChange={e => update('border_radius', e.target.value)}
            className="h-7 text-xs"
          />
        </div>
      </div>
    </div>
  )
}
