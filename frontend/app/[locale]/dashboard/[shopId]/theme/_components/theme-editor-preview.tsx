'use client'

import React, { useEffect, useCallback } from 'react'
import { Monitor, Smartphone } from 'lucide-react'
import { cn } from '@/lib/utils'

type ViewMode = 'desktop' | 'mobile'

type Props = {
  previewPath: string
  previewUrl: string
  onEditorHover?: (key: string | null) => void
  onEditorSelect?: (key: string) => void
}

export function ThemeEditorPreview ({
  previewPath,
  previewUrl,
  onEditorHover,
  onEditorSelect
}: Props) {
  const [viewMode, setViewMode] = React.useState<ViewMode>('desktop')

  const handleMessage = useCallback((event: MessageEvent) => {
    const data = event.data
    if (!data || typeof data !== 'object') return
    if (data.type === 'theme-editor-hover') {
      onEditorHover?.(data.key ?? null)
    } else if (data.type === 'theme-editor-click') {
      onEditorSelect?.(data.key)
    }
  }, [onEditorHover, onEditorSelect])

  useEffect(() => {
    window.addEventListener('message', handleMessage)
    return () => window.removeEventListener('message', handleMessage)
  }, [handleMessage])

  return (
    // h-full: Panel div is not a flex container, so flex-1 won't work — must use h-full
    <section className="h-full flex flex-col bg-muted/20" aria-label="Storefront preview">
      <div className="shrink-0 px-3 py-1.5 border-b border-border flex items-center justify-between">
        <span className="text-xs text-muted-foreground font-mono">{previewPath || '/'}</span>
        <div className="flex items-center gap-0.5" role="group" aria-label="Preview viewport size">
          <button
            type="button"
            title="Desktop view"
            aria-pressed={viewMode === 'desktop'}
            onClick={() => setViewMode('desktop')}
            className={cn(
              'p-1 rounded hover:bg-muted transition-colors',
              viewMode === 'desktop' ? 'text-foreground bg-muted' : 'text-muted-foreground'
            )}
          >
            <Monitor className="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            title="Mobile view"
            aria-pressed={viewMode === 'mobile'}
            onClick={() => setViewMode('mobile')}
            className={cn(
              'p-1 rounded hover:bg-muted transition-colors',
              viewMode === 'mobile' ? 'text-foreground bg-muted' : 'text-muted-foreground'
            )}
          >
            <Smartphone className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      {/* flex-1 works here because parent section is flex-col with explicit h-full */}
      <div className="flex-1 min-h-0 relative overflow-hidden">
        {viewMode === 'desktop' ? (
          <iframe
            title="Storefront preview"
            src={previewUrl}
            className="absolute inset-0 w-full h-full border-0 bg-background"
            sandbox="allow-scripts allow-same-origin allow-forms"
          />
        ) : (
          <div className="absolute inset-0 flex justify-center overflow-auto bg-muted/30 p-4">
            <iframe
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
