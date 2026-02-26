'use client'

import React, { useEffect, useCallback } from 'react'
import { Monitor, Smartphone, RefreshCw } from 'lucide-react'
import { cn } from '@/lib/utils'

type ViewMode = 'desktop' | 'mobile'

const LOCALES = ['en', 'ru', 'de']

type Props = {
  previewPath: string
  previewUrl: string
  previewLocale: string
  onLocaleChange: (locale: string) => void
  onReload: () => void
  onEditorHover?: (key: string | null) => void
  onEditorSelect?: (key: string) => void
  onIframeMount?: (el: HTMLIFrameElement | null) => void
  /** When the iframe reports a theme render error (e.g. missing component), report to backend so AI can fix. */
  onRenderError?: (message: string) => void
}

export function ThemeEditorPreview ({
  previewPath,
  previewUrl,
  previewLocale,
  onLocaleChange,
  onReload,
  onEditorHover,
  onEditorSelect,
  onIframeMount,
  onRenderError
}: Props) {
  const [viewMode, setViewMode] = React.useState<ViewMode>('desktop')

  const handleMessage = useCallback((event: MessageEvent) => {
    const data = event.data
    if (!data || typeof data !== 'object') return
    if (data.type === 'theme-editor-hover') onEditorHover?.(data.key ?? null)
    else if (data.type === 'theme-editor-click') onEditorSelect?.(data.key)
    else if (data.type === 'theme-render-error' && typeof data.message === 'string') onRenderError?.(data.message)
    else if (data.type === 'theme-render-ok') onRenderError?.('')
  }, [onEditorHover, onEditorSelect, onRenderError])

  useEffect(() => {
    window.addEventListener('message', handleMessage)
    return () => window.removeEventListener('message', handleMessage)
  }, [handleMessage])

  return (
    <section className="h-full flex flex-col bg-muted/20" aria-label="Storefront preview">
      <div className="shrink-0 px-2 py-1 border-b border-border flex items-center gap-1.5">
        {/* Path */}
        <span className="text-xs text-muted-foreground font-mono truncate min-w-0 flex-1">
          {previewPath || '/'}
        </span>

        {/* Locale selector */}
        <select
          value={previewLocale}
          onChange={e => onLocaleChange(e.target.value)}
          aria-label="Preview locale"
          className="h-6 rounded border border-input bg-background text-xs px-1 pr-5 cursor-pointer focus:outline-none focus:ring-1 focus:ring-ring"
        >
          {LOCALES.map(l => (
            <option key={l} value={l}>{l}</option>
          ))}
        </select>

        {/* Reload */}
        <button
          type="button"
          title="Reload preview"
          aria-label="Reload preview"
          onClick={onReload}
          className="p-1 rounded hover:bg-muted transition-colors text-muted-foreground hover:text-foreground"
        >
          <RefreshCw className="h-3.5 w-3.5" />
        </button>

        {/* Viewport toggles */}
        <div className="flex items-center gap-0" role="group" aria-label="Preview viewport size">
          <button
            type="button"
            title="Desktop"
            aria-pressed={viewMode === 'desktop'}
            onClick={() => setViewMode('desktop')}
            className={cn('p-1 rounded transition-colors', viewMode === 'desktop' ? 'text-foreground bg-muted' : 'text-muted-foreground hover:text-foreground')}
          >
            <Monitor className="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            title="Mobile"
            aria-pressed={viewMode === 'mobile'}
            onClick={() => setViewMode('mobile')}
            className={cn('p-1 rounded transition-colors', viewMode === 'mobile' ? 'text-foreground bg-muted' : 'text-muted-foreground hover:text-foreground')}
          >
            <Smartphone className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      {/* flex-1 works because parent section is flex-col with explicit h-full */}
      <div className="flex-1 min-h-0 relative overflow-hidden">
        {viewMode === 'desktop' ? (
          <iframe
            ref={onIframeMount}
            title="Storefront preview"
            src={previewUrl}
            className="absolute inset-0 w-full h-full border-0 bg-background"
            sandbox="allow-scripts allow-same-origin allow-forms"
          />
        ) : (
          <div className="absolute inset-0 flex justify-center overflow-auto bg-muted/30 p-4">
            <iframe
              ref={onIframeMount}
              title="Storefront preview"
              src={previewUrl}
              className="w-[375px] min-h-full rounded-2xl border border-border bg-background shadow-xl shrink-0 self-start"
              sandbox="allow-scripts allow-same-origin allow-forms"
            />
          </div>
        )}
      </div>
    </section>
  )
}
