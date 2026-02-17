'use client'

import React from 'react'
import type { shops } from '@/lib/client'
import type { Selection } from './types'
import { ThemeVisualSettings } from './theme-visual-settings'
import type { ThemeVisualFields } from './theme-visual-settings'

export type MdxModalPayload =
  | { type: 'page'; route: string; name?: string | null; mdxBody: string }
  | { type: 'component'; componentKey: string; mdxBody: string }

type Props = {
  selection: Selection
  selectedPage: shops.ThemePage | null
  selectedComponent: shops.ThemeComponent | null
  shopTheme: shops.Theme
  themesList: shops.ThemeRecord[]
  onVisualSave: (params: Partial<ThemeVisualFields>) => void
  onOpenMdxModal: (payload: MdxModalPayload) => void
}

export function ThemeEditorInspector ({
  selection,
  selectedPage,
  selectedComponent,
  shopTheme,
  themesList,
  onVisualSave,
  onOpenMdxModal
}: Props) {
  return (
    <aside className="h-full border-l border-border flex flex-col min-h-0 overflow-y-auto" aria-label="Theme inspector">
      <div className="p-3 border-b border-border">
        <h2 className="text-sm font-semibold">Selection</h2>
      </div>
      <div className="p-3 space-y-4">
        {selection === null ? (
          <p className="text-sm text-muted-foreground">Select a page or component from the left.</p>
        ) : selection.type === 'page' ? (
          <div>
            <p className="text-xs text-muted-foreground uppercase tracking-wider">Page</p>
            <p className="font-medium mt-0.5">{selection.route || '/'}</p>
            {selection.name != null && selection.name !== '' && (
              <p className="text-sm text-muted-foreground">{selection.name}</p>
            )}
            <button
              type="button"
              aria-label={`Edit MDX for page ${selection.route || '/'}`}
              className="mt-2 text-sm text-primary hover:underline disabled:opacity-40 disabled:cursor-not-allowed"
              onClick={() => {
                if (selectedPage?.mdx_body != null) {
                  onOpenMdxModal({
                    type: 'page',
                    route: selection.route,
                    name: selection.name,
                    mdxBody: selectedPage.mdx_body
                  })
                }
              }}
              disabled={!selectedPage?.mdx_body}
            >
              Edit MDX
            </button>
          </div>
        ) : (
          <div>
            <p className="text-xs text-muted-foreground uppercase tracking-wider">Component</p>
            <p className="font-mono text-sm mt-0.5">{selection.componentKey}</p>
            <button
              type="button"
              aria-label={`Edit MDX for component ${selection.componentKey}`}
              className="mt-2 text-sm text-primary hover:underline disabled:opacity-40 disabled:cursor-not-allowed"
              onClick={() => {
                if (selectedComponent?.mdx_body != null) {
                  onOpenMdxModal({
                    type: 'component',
                    componentKey: selection.componentKey,
                    mdxBody: selectedComponent.mdx_body
                  })
                }
              }}
              disabled={!selectedComponent?.mdx_body}
            >
              Edit MDX
            </button>
          </div>
        )}

        <div className="pt-4 border-t border-border">
          <h3 className="text-sm font-medium mb-2">Theme visual settings</h3>
          <ThemeVisualSettings shopTheme={shopTheme} onSave={onVisualSave} />
        </div>
        <div className="pt-2">
          <p className="text-xs text-muted-foreground">
            Available themes: {(themesList ?? []).map(t => t.name).join(', ')}
          </p>
        </div>
      </div>
    </aside>
  )
}
