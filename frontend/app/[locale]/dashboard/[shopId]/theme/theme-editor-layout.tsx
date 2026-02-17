'use client'

import React, { useState, useMemo, useCallback } from 'react'
import { Group as PanelGroup, Panel, Separator as PanelResizeHandle } from 'react-resizable-panels'
import {
  ThemeEditorSidebar,
  ThemeEditorPreview,
  ThemeEditorInspector,
  MdxEditModal,
  resolvePreviewPath,
  STOREFRONT_URL
} from './_components'
import type { ThemeEditorLayoutProps, Selection, MdxModalPayload } from './_components'
import { updateThemeVisual, updateThemePage, updateThemeComponent } from './actions'
import { toast } from 'sonner'

type MdxModalState = {
  open: boolean
  title: string
  payload: MdxModalPayload | null
}

/**
 * Three-column theme editor: sidebar (pages + components), preview (iframe), inspector.
 * State lives here; column components are presentational.
 */
export function ThemeEditorLayout ({
  locale,
  shopId,
  themeFull,
  shopTheme,
  themesList,
  firstProductId
}: ThemeEditorLayoutProps) {
  const pagesList = useMemo(() => themeFull.pages ?? [], [themeFull.pages])
  const componentsList = useMemo(() => themeFull.components ?? [], [themeFull.components])
  const themeName = themeFull.theme?.name ?? 'nike'

  const defaultResolved = pagesList.length > 0
    ? resolvePreviewPath(pagesList[0].route ?? '/', pagesList[0].mdx_body ?? '', firstProductId)
    : '/'
  const [previewPath, setPreviewPath] = useState(defaultResolved)
  const [previewKey, setPreviewKey] = useState(0)
  const [selection, setSelection] = useState<Selection>(null)
  const [hoverKey, setHoverKey] = useState<string | null>(null)
  const [mdxModal, setMdxModal] = useState<MdxModalState>({ open: false, title: '', payload: null })

  const selectedPage = useMemo(() => {
    if (selection?.type !== 'page') return null
    return pagesList.find(p => (p.route ?? '/') === selection.route) ?? null
  }, [selection, pagesList])

  const selectedComponent = useMemo(() => {
    if (selection?.type !== 'component') return null
    return componentsList.find(c => c.component_key === selection.componentKey) ?? null
  }, [selection, componentsList])

  const previewUrl = useMemo(() => {
    const base = `${STOREFRONT_URL}/${shopId}/${locale}`
    const path = previewPath.startsWith('/') ? previewPath : `/${previewPath}`
    // Add theme_editor=1 (enables bridge) and _t (bypasses ISR cache)
    const sep = path.includes('?') ? '&' : '?'
    return `${base}${path}${sep}theme_editor=1&_t=${previewKey}`
  }, [shopId, locale, previewPath, previewKey])

  const handleSelectPage = useCallback((route: string, name?: string | null, mdxBody?: string) => {
    setSelection({ type: 'page', route, name })
    setPreviewPath(resolvePreviewPath(route ?? '/', mdxBody ?? '', firstProductId))
  }, [firstProductId])

  const handleSelectComponent = useCallback((componentKey: string) => {
    setSelection({ type: 'component', componentKey })
  }, [])

  /** Called from postMessage when user hovers over a component in the preview */
  const handlePreviewHover = useCallback((key: string | null) => {
    setHoverKey(key)
  }, [])

  /** Called from postMessage when user clicks a component in the preview */
  const handlePreviewSelect = useCallback((key: string) => {
    setHoverKey(null)
    setSelection({ type: 'component', componentKey: key })
  }, [])

  const handleVisualSave = useCallback(async (params: Parameters<typeof updateThemeVisual>[1]) => {
    const result = await updateThemeVisual(shopId, params)
    if ('error' in result) {
      toast.error(result.error)
      return
    }
    setPreviewKey(k => k + 1)
  }, [shopId])

  const handleOpenMdxModal = useCallback((payload: MdxModalPayload) => {
    const title = payload.type === 'page'
      ? `Edit page: ${payload.route || '/'}`
      : `Edit component: ${payload.componentKey}`
    setMdxModal({ open: true, title, payload })
  }, [])

  const handleMdxSave = useCallback(async (mdxBody: string) => {
    if (!mdxModal.payload) return
    const { type } = mdxModal.payload
    if (type === 'page') {
      const result = await updateThemePage(themeName, {
        route: mdxModal.payload.route,
        name: mdxModal.payload.name ?? '',
        mdx_body: mdxBody
      })
      if ('error' in result) {
        toast.error(result.error)
        throw new Error(result.error)
      }
    } else {
      const result = await updateThemeComponent(themeName, {
        component_key: mdxModal.payload.componentKey,
        mdx_body: mdxBody
      })
      if ('error' in result) {
        toast.error(result.error)
        throw new Error(result.error)
      }
    }
    setMdxModal(prev => ({ ...prev, open: false, payload: null }))
    setPreviewKey(k => k + 1)
  }, [mdxModal.payload, themeName])

  return (
    <div className="flex flex-col h-[calc(100vh-2rem)] min-h-0">
      <header className="border-b border-border px-4 py-2 flex-shrink-0 flex items-center gap-3">
        <div>
          <h1 className="text-sm font-semibold leading-none">Theme Editor</h1>
          <p className="text-xs text-muted-foreground mt-0.5">
            <span className="font-medium text-foreground">{themeName}</span>
            {' · '}
            {pagesList.length} page{pagesList.length !== 1 ? 's' : ''}
            {' · '}
            {componentsList.length} component{componentsList.length !== 1 ? 's' : ''}
          </p>
        </div>
      </header>

      <div className="flex-1 min-h-0 overflow-hidden">
        <PanelGroup orientation="horizontal" className="h-full">
          <Panel defaultSize="240px" minSize="180px" maxSize="360px" id="sidebar">
            <ThemeEditorSidebar
              pages={pagesList}
              components={componentsList}
              selection={selection}
              hoverKey={hoverKey}
              onSelectPage={handleSelectPage}
              onSelectComponent={handleSelectComponent}
            />
          </Panel>

          <PanelResizeHandle className="w-1 bg-border hover:bg-primary/40 transition-colors cursor-col-resize focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-primary" aria-label="Resize sidebar" />

          <Panel id="preview">
            <ThemeEditorPreview
              key={previewKey}
              previewPath={previewPath}
              previewUrl={previewUrl}
              onEditorHover={handlePreviewHover}
              onEditorSelect={handlePreviewSelect}
            />
          </Panel>

          <PanelResizeHandle className="w-1 bg-border hover:bg-primary/40 transition-colors cursor-col-resize focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-primary" aria-label="Resize inspector" />

          <Panel defaultSize="300px" minSize="220px" maxSize="480px" id="inspector">
            <ThemeEditorInspector
              selection={selection}
              selectedPage={selectedPage}
              selectedComponent={selectedComponent}
              shopTheme={shopTheme}
              themesList={themesList ?? []}
              onVisualSave={handleVisualSave}
              onOpenMdxModal={handleOpenMdxModal}
            />
          </Panel>
        </PanelGroup>
      </div>

      <MdxEditModal
        open={mdxModal.open}
        title={mdxModal.title}
        initialBody={mdxModal.payload?.mdxBody ?? ''}
        onSave={handleMdxSave}
        onClose={() => setMdxModal(prev => ({ ...prev, open: false, payload: null }))}
      />
    </div>
  )
}
