'use client'

import React, { useState, useMemo, useCallback, useRef, useEffect } from 'react'
import { useRouter } from 'next/navigation'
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
import { updateThemeVisual, updateThemePage, updateThemeComponent, reportThemeRenderError } from './actions'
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
  const router = useRouter()

  const handleReload = useCallback(() => {
    setPreviewKey(k => k + 1)
  }, [])

  // When the AI updates theme via chat, refresh so we show AI changes and avoid overwriting them
  useEffect(() => {
    const onEntityUpdated = (e: CustomEvent<{ entity: string; id: string }>) => {
      if (e.detail?.entity === 'theme' && e.detail?.id === shopId) {
        router.refresh()
      }
    }
    window.addEventListener('chat-entity-updated', onEntityUpdated as EventListener)
    return () => window.removeEventListener('chat-entity-updated', onEntityUpdated as EventListener)
  }, [shopId, router])

  const pagesList = useMemo(() => themeFull.pages ?? [], [themeFull.pages])
  const componentsList = useMemo(() => themeFull.components ?? [], [themeFull.components])
  const themeName = themeFull.theme?.name ?? 'nike'

  const defaultResolved = pagesList.length > 0
    ? resolvePreviewPath(pagesList[0].route ?? '/', pagesList[0].mdx_body ?? '', firstProductId)
    : '/'

  const iframeRef = useRef<HTMLIFrameElement | null>(null)

  const sendToPreview = useCallback((msg: unknown) => {
    if (process.env.NODE_ENV !== 'production') {
      console.debug('[ThemeEditor] →', msg)
    }
    iframeRef.current?.contentWindow?.postMessage(msg, '*')
  }, [])

  const [previewPath, setPreviewPath] = useState(defaultResolved)
  const [previewKey, setPreviewKey] = useState(0)
  const [previewLocale, setPreviewLocale] = useState(locale)
  const [selection, setSelection] = useState<Selection>(null)
  const [hoverKey, setHoverKey] = useState<string | null>(null)
  const [mdxModal, setMdxModal] = useState<MdxModalState>({ open: false, title: '', payload: null })
  // Local overrides for MDX bodies so that after saving the modal shows fresh content
  const [mdxOverrides, setMdxOverrides] = useState<Record<string, string>>({})
  const [aiStreaming, setAiStreaming] = useState(false)

  useEffect(() => {
    const detail = {
      type: 'theme_editor',
      route: selection?.type === 'page' ? selection.route : undefined
    }
    window.dispatchEvent(new CustomEvent('chat-context-update', { detail }))
  }, [selection])

  useEffect(() => {
    return () => {
      window.dispatchEvent(new CustomEvent('chat-context-update', { detail: undefined }))
    }
  }, [])

  useEffect(() => {
    const onStreamStart = () => setAiStreaming(true)
    const onStreamDone = (e: Event) => {
      setAiStreaming(false)
      const detail = (e as CustomEvent<{ shopId?: string }>).detail
      if (detail?.shopId === shopId) {
        toast.success('Theme updated by AI')
        handleReload() // Force iframe refresh
        router.refresh() // Refresh data
      }
    }
    window.addEventListener('chat-stream-start', onStreamStart)
    window.addEventListener('chat-stream-done', onStreamDone)
    return () => {
      window.removeEventListener('chat-stream-start', onStreamStart)
      window.removeEventListener('chat-stream-done', onStreamDone)
    }
  }, [shopId, handleReload, router])

  const selectedPage = useMemo(() => {
    if (selection?.type !== 'page') return null
    const page = pagesList.find(p => (p.route ?? '/') === selection.route) ?? null
    const overrideKey = `page:${selection.route}`
    if (page && mdxOverrides[overrideKey] !== undefined) {
      return { ...page, mdx_body: mdxOverrides[overrideKey] }
    }
    return page
  }, [selection, pagesList, mdxOverrides])

  const selectedComponent = useMemo(() => {
    if (selection?.type !== 'component') return null
    const comp = componentsList.find(c => c.component_key === selection.componentKey) ?? null
    const overrideKey = `component:${selection.componentKey}`
    if (comp && mdxOverrides[overrideKey] !== undefined) {
      return { ...comp, mdx_body: mdxOverrides[overrideKey] }
    }
    return comp
  }, [selection, componentsList, mdxOverrides])

  const previewUrl = useMemo(() => {
    const base = `${STOREFRONT_URL}/${shopId}/${previewLocale}`
    const path = previewPath.startsWith('/') ? previewPath : `/${previewPath}`
    const sep = path.includes('?') ? '&' : '?'
    return `${base}${path}${sep}theme_editor=1&_t=${previewKey}`
  }, [shopId, previewLocale, previewPath, previewKey])

  const handleSelectPage = useCallback((route: string, name?: string | null, mdxBody?: string) => {
    setSelection({ type: 'page', route, name })
    setPreviewPath(resolvePreviewPath(route ?? '/', mdxBody ?? '', firstProductId))
  }, [firstProductId])

  const handleSelectComponent = useCallback((componentKey: string) => {
    setSelection({ type: 'component', componentKey })
  }, [])

  const handlePreviewHover = useCallback((key: string | null) => {
    setHoverKey(key)
  }, [])

  const handlePreviewSelect = useCallback((key: string) => {
    setHoverKey(null)
    setSelection({ type: 'component', componentKey: key })
  }, [])

  /** Called after color/MDX save -  updates local override so inspector shows fresh body */
  const handleMdxBodyChange = useCallback((newBody: string) => {
    if (!selection) return
    if (selection.type === 'page') {
      setMdxOverrides(prev => ({ ...prev, [`page:${selection.route}`]: newBody }))
    } else if (selection.type === 'component') {
      setMdxOverrides(prev => ({ ...prev, [`component:${selection.componentKey}`]: newBody }))
    }
  }, [selection])

  /** Live preview: patch a CSS class scoped to the selected component's DOM wrapper */
  const handleLivePreview = useCallback((from: string, to: string) => {
    // Scope patch to the current component so only its elements get updated,
    // not other components that happen to share the same class.
    const scope = selection?.type === 'component' ? selection.componentKey : undefined
    sendToPreview({ type: 'theme-editor-patch-class', from, to, scope })
  }, [sendToPreview, selection])

  const handleLocaleChange = useCallback((newLocale: string) => {
    setPreviewLocale(newLocale)
    setPreviewKey(k => k + 1)
  }, [])

  const handleVisualSave = useCallback(async (params: Parameters<typeof updateThemeVisual>[1]) => {
    const result = await updateThemeVisual(shopId, params)
    if ('error' in result) { toast.error(result.error); return }
    setPreviewKey(k => k + 1)
  }, [shopId])

  const handleOpenMdxModal = useCallback((payload: MdxModalPayload) => {
    const title = payload.type === 'page'
      ? `Edit page: ${payload.route || '/'}`
      : `Edit component: ${payload.componentKey}`
    setMdxModal({ open: true, title, payload })
  }, [])

  const handleMdxSave = useCallback(async (mdxBody: string) => {
    const payload = mdxModal.payload
    if (!payload) return
    if (payload.type === 'page') {
      const result = await updateThemePage(themeName, {
        route: payload.route,
        name: payload.name ?? '',
        mdx_body: mdxBody
      })
      if ('error' in result) { toast.error(result.error); throw new Error(result.error) }
      // Cache locally so re-opening the modal shows fresh content
      setMdxOverrides(prev => ({ ...prev, [`page:${payload.route}`]: mdxBody }))
    } else {
      const result = await updateThemeComponent(themeName, {
        component_key: payload.componentKey,
        mdx_body: mdxBody
      })
      if ('error' in result) { toast.error(result.error); throw new Error(result.error) }
      setMdxOverrides(prev => ({ ...prev, [`component:${payload.componentKey}`]: mdxBody }))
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
              previewLocale={previewLocale}
              onLocaleChange={handleLocaleChange}
              onReload={handleReload}
              onEditorHover={handlePreviewHover}
              onEditorSelect={handlePreviewSelect}
              onIframeMount={el => { iframeRef.current = el }}
              onRenderError={msg => { reportThemeRenderError(shopId, msg) }}
            />
          </Panel>

          <PanelResizeHandle className="w-1 bg-border hover:bg-primary/40 transition-colors cursor-col-resize focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-primary" aria-label="Resize inspector" />

          <Panel defaultSize="300px" minSize="220px" maxSize="480px" id="inspector">
            <ThemeEditorInspector
              shopId={shopId}
              selection={selection}
              selectedPage={selectedPage}
              selectedComponent={selectedComponent}
              shopTheme={shopTheme}
              themesList={themesList ?? []}
              themeName={themeName}
              previewLocale={previewLocale}
              onVisualSave={handleVisualSave}
              onOpenMdxModal={handleOpenMdxModal}
              onPreviewRefresh={handleReload}
              onMdxBodyChange={handleMdxBodyChange}
              onLivePreview={handleLivePreview}
              disableAutoSave={aiStreaming}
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
