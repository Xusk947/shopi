'use client'

import React from 'react'
import { FileText, Box, LayoutDashboard } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { shops } from '@/lib/client'
import type { Selection } from './types'

const THEME_TOOL_NAMES = new Set([
  'get_theme_page',
  'update_theme_page',
  'get_theme_component',
  'update_theme_component'
])

function pageDisplayLabel(route: string, name?: string | null): string {
  const r = (route ?? '/').trim()
  if (name && name.trim() && !THEME_TOOL_NAMES.has(name.trim())) {
    return name
  }
  if (!r || r === '/') return 'Home'
  const path = r.replace(/^\/|\/$/g, '')
  if (!path) return 'Home'
  const segment = path.split('/').pop() ?? path
  const withSpaces = segment.replace(/-/g, ' ')
  return withSpaces.charAt(0).toUpperCase() + withSpaces.slice(1)
}

type Props = {
  pages: shops.ThemePage[]
  components: shops.ThemeComponent[]
  selection: Selection
  hoverKey?: string | null
  onSelectPage: (route: string, name?: string | null, mdxBody?: string) => void
  onSelectComponent: (componentKey: string) => void
}

export function ThemeEditorSidebar ({
  pages,
  components,
  selection,
  hoverKey,
  onSelectPage,
  onSelectComponent
}: Props) {
  return (
    <aside className="h-full border-r border-border flex flex-col min-h-0 bg-muted/30 overflow-hidden">
      <div className="p-2 border-b border-border">
        <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider flex items-center gap-1.5">
          <LayoutDashboard className="h-3.5 w-3.5" />
          Pages
        </span>
      </div>
      <div className="flex-1 overflow-y-auto p-1" role="listbox" aria-label="Theme pages">
        {pages.map((p) => {
          const route = p.route ?? '/'
          const label = pageDisplayLabel(route, p.name)
          const isSelected = selection?.type === 'page' && selection.route === route
          return (
            <button
              key={p.id}
              type="button"
              role="option"
              aria-selected={isSelected}
              title={route}
              onClick={() => onSelectPage(route, p.name, p.mdx_body)}
              className={cn(
                'w-full text-left px-2 py-1.5 rounded text-sm flex items-center gap-2 transition-colors',
                isSelected ? 'bg-primary text-primary-foreground' : 'hover:bg-muted'
              )}
            >
              <FileText className="h-4 w-4 shrink-0 opacity-70" />
              <span className="truncate">{label}</span>
            </button>
          )
        })}
      </div>
      <div className="p-2 border-t border-border">
        <span className="text-xs font-medium text-muted-foreground uppercase tracking-wider flex items-center gap-1.5">
          <Box className="h-3.5 w-3.5" />
          Components
        </span>
      </div>
      <div className="flex-1 overflow-y-auto p-1 max-h-48" role="listbox" aria-label="Theme components">
        {components.map((c) => {
          const key = c.component_key
          const isSelected = selection?.type === 'component' && selection.componentKey === key
          const isHovered = !isSelected && hoverKey === key
          return (
            <button
              key={c.id}
              type="button"
              role="option"
              aria-selected={isSelected}
              title={key}
              onClick={() => onSelectComponent(key)}
              className={cn(
                'w-full text-left px-2 py-1.5 rounded text-sm flex items-center gap-2 transition-colors',
                isSelected
                  ? 'bg-primary text-primary-foreground'
                  : isHovered
                    ? 'bg-blue-50 text-blue-700 dark:bg-blue-950/40 dark:text-blue-300 ring-1 ring-blue-200 dark:ring-blue-800'
                    : 'hover:bg-muted'
              )}
            >
              <Box className="h-4 w-4 shrink-0 opacity-70" />
              <span className="truncate font-mono text-xs">{key}</span>
            </button>
          )
        })}
      </div>
    </aside>
  )
}
