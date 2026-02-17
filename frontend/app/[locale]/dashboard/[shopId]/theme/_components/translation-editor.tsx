'use client'

import React, { useState, useEffect, useRef, useCallback } from 'react'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Loader2, Languages } from 'lucide-react'
import { listTranslations, upsertTranslation } from '../actions'
import { toast } from 'sonner'

const DEBOUNCE_MS = 600

/** Extracts all t('key') / t("key") calls from MDX body */
function extractTKeys (mdxBody: string): string[] {
  const re = /\bt\(['"]([^'"]+)['"]\)/g
  const keys = new Set<string>()
  let m: RegExpExecArray | null
  while ((m = re.exec(mdxBody)) !== null) {
    keys.add(m[1])
  }
  return Array.from(keys).sort()
}

type Props = {
  mdxBody: string
  themeName: string
  locale: string
  onPreviewRefresh?: () => void
}

export function TranslationEditor ({ mdxBody, themeName, locale, onPreviewRefresh }: Props) {
  const keys = extractTKeys(mdxBody)

  const [loading, setLoading] = useState(false)
  const [values, setValues] = useState<Record<string, string>>({})
  const [dirty, setDirty] = useState<Set<string>>(new Set())
  const timers = useRef<Record<string, ReturnType<typeof setTimeout>>>({})

  // Fetch translations whenever theme / locale changes
  useEffect(() => {
    if (!themeName || !locale || keys.length === 0) return
    setLoading(true)
    listTranslations(themeName, locale).then(res => {
      if ('error' in res) {
        toast.error(res.error)
      } else {
        const map: Record<string, string> = {}
        for (const item of res.items) map[item.key] = item.value
        setValues(map)
      }
      setLoading(false)
    })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [themeName, locale])

  const handleChange = useCallback((key: string, value: string) => {
    setValues(prev => ({ ...prev, [key]: value }))
    setDirty(prev => { const s = new Set(prev); s.add(key); return s })

    if (timers.current[key]) clearTimeout(timers.current[key])
    timers.current[key] = setTimeout(async () => {
      const res = await upsertTranslation(themeName, locale, key, value)
      if ('error' in res) {
        toast.error(res.error)
      } else {
        setDirty(prev => { const s = new Set(prev); s.delete(key); return s })
        onPreviewRefresh?.()
      }
    }, DEBOUNCE_MS)
  }, [themeName, locale, onPreviewRefresh])

  useEffect(() => {
    return () => {
      for (const t of Object.values(timers.current)) clearTimeout(t)
    }
  }, [])

  if (keys.length === 0) {
    return (
      <p className="text-xs text-muted-foreground italic">
        No translation keys (t('…')) found in this MDX.
      </p>
    )
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center gap-1.5 mb-2">
        <Languages className="h-3.5 w-3.5 text-muted-foreground" />
        <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
          Translations · {locale}
        </span>
        {loading && <Loader2 className="h-3 w-3 animate-spin text-muted-foreground ml-auto" />}
      </div>

      {keys.map(key => (
        <div key={key} className="space-y-1">
          <Label className="text-[10px] text-muted-foreground font-mono leading-none">{key}</Label>
          <div className="relative">
            <Input
              value={values[key] ?? ''}
              onChange={e => handleChange(key, e.target.value)}
              className="h-7 text-xs pr-5"
              placeholder="(empty)"
            />
            {dirty.has(key) && (
              <span className="absolute right-1.5 top-1/2 -translate-y-1/2 h-1.5 w-1.5 rounded-full bg-amber-400" title="Unsaved" />
            )}
          </div>
        </div>
      ))}
    </div>
  )
}
