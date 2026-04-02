'use client'

import React, { useState, useCallback } from 'react'
import type { shops } from '@/lib/client'
import type { Selection } from './types'
import { ThemeVisualSettings } from './theme-visual-settings'
import type { ThemeVisualFields } from './theme-visual-settings'
import { TranslationEditor } from './translation-editor'
import { MdxColorEditor } from './mdx-color-editor'
import { MdxRadiusEditor } from './mdx-radius-editor'
import { ThemeImporter } from './theme-importer'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { cn } from '@/lib/utils'
import { updateThemePage, updateThemeComponent } from '../actions'
import { toast } from 'sonner'

export type MdxModalPayload =
  | { type: 'page'; route: string; name?: string | null; mdxBody: string }
  | { type: 'component'; componentKey: string; mdxBody: string }

type Props = {
  shopId: string
  selection: Selection
  selectedPage: shops.ThemePage | null
  selectedComponent: shops.ThemeComponent | null
  shopTheme: shops.Theme
  themesList: shops.ThemeRecord[]
  themeName: string
  previewLocale: string
  onVisualSave: (params: Partial<ThemeVisualFields>) => void
  onOpenMdxModal: (payload: MdxModalPayload) => void
  onPreviewRefresh: () => void
  onMdxBodyChange?: (newBody: string) => void
  onLivePreview?: (from: string, to: string) => void
  disableAutoSave?: boolean
}

export function ThemeEditorInspector ({
  shopId,
  selection,
  selectedPage,
  selectedComponent,
  shopTheme,
  themesList,
  themeName,
  previewLocale,
  onVisualSave,
  onOpenMdxModal,
  onPreviewRefresh,
  onMdxBodyChange,
  onLivePreview,
  disableAutoSave
}: Props) {
  const [colorSaving, setColorSaving] = useState(false)
  const [radiusSaving, setRadiusSaving] = useState(false)

  const currentMdxBody = selection?.type === 'page'
    ? (selectedPage?.mdx_body ?? '')
    : selection?.type === 'component'
      ? (selectedComponent?.mdx_body ?? '')
      : ''

  // Unique key for the currently selected page/component.
  // Changing it makes React remount the editors, resetting all local state
  // (overrides, domStateRef, saveTimerRef) -  prevents stale overrides bleeding
  // from one component/page into another.
  const selectionKey = selection?.type === 'page'
    ? `page:${selection.route}`
    : selection?.type === 'component'
      ? `component:${selection.componentKey}`
      : 'none'

  const handleColorSave = useCallback(async (newBody: string) => {
    if (!selection) return
    onMdxBodyChange?.(newBody) // optimistic -  before await
    setColorSaving(true)
    try {
      if (selection.type === 'page') {
        const result = await updateThemePage(themeName, {
          route: selection.route,
          name: selectedPage?.name ?? selection.route,
          mdx_body: newBody
        })
        if ('error' in result) toast.error(result.error)
        else toast.success('Saved')
      } else if (selection.type === 'component') {
        const result = await updateThemeComponent(themeName, {
          component_key: selection.componentKey,
          mdx_body: newBody
        })
        if ('error' in result) toast.error(result.error)
        else toast.success('Saved')
      }
    } finally {
      setColorSaving(false)
    }
  }, [selection, themeName, selectedPage, onMdxBodyChange])

  const handleRadiusSave = useCallback(async (newBody: string) => {
    if (!selection) return
    // Optimistic update BEFORE await -  so subsequent rapid changes
    // compute replacements from the already-updated body, not a stale one.
    onMdxBodyChange?.(newBody)
    setRadiusSaving(true)
    try {
      if (selection.type === 'page') {
        const result = await updateThemePage(themeName, {
          route: selection.route,
          name: selectedPage?.name ?? selection.route,
          mdx_body: newBody
        })
        if ('error' in result) toast.error(result.error)
        else toast.success('Saved')
      } else if (selection.type === 'component') {
        const result = await updateThemeComponent(themeName, {
          component_key: selection.componentKey,
          mdx_body: newBody
        })
        if ('error' in result) toast.error(result.error)
        else toast.success('Saved')
      }
    } finally {
      setRadiusSaving(false)
    }
  }, [selection, themeName, selectedPage, onMdxBodyChange])

  return (
    <aside className="h-full border-l border-border flex flex-col min-h-0" aria-label="Theme inspector">
      <Tabs defaultValue="content" className="flex flex-col h-full min-h-0">
        <TabsList className="shrink-0 w-full rounded-none border-b border-border bg-transparent h-9 px-2 gap-0 justify-start">
          <TabsTrigger value="content"  className={tabCls}>Content</TabsTrigger>
          <TabsTrigger value="translations" className={tabCls}>Translations</TabsTrigger>
          <TabsTrigger value="colors"   className={tabCls}>Styles</TabsTrigger>
          <TabsTrigger value="theme"    className={tabCls}>Theme</TabsTrigger>
        </TabsList>

        {/* ── Content tab ── */}
        <TabsContent value="content" className="flex-1 min-h-0 overflow-y-auto m-0 p-3 space-y-3">
          {selection === null ? (
            <p className="text-sm text-muted-foreground">Select a page or component on the left.</p>
          ) : selection.type === 'page' ? (
            <div className="space-y-2">
              <p className="text-[10px] text-muted-foreground uppercase tracking-wider">Page</p>
              <p className="font-medium text-sm">{selection.route || '/'}</p>
              {selection.name != null && selection.name !== '' && (
                <p className="text-xs text-muted-foreground">{selection.name}</p>
              )}
              <button
                type="button"
                aria-label={`Edit MDX for page ${selection.route || '/'}`}
                className="text-sm text-primary hover:underline disabled:opacity-40 disabled:cursor-not-allowed"
                onClick={() => selectedPage?.mdx_body != null && onOpenMdxModal({
                  type: 'page', route: selection.route, name: selection.name, mdxBody: selectedPage.mdx_body
                })}
                disabled={!selectedPage?.mdx_body}
              >
                Edit MDX source
              </button>
            </div>
          ) : (
            <div className="space-y-2">
              <p className="text-[10px] text-muted-foreground uppercase tracking-wider">Component</p>
              <p className="font-mono text-sm">{selection.componentKey}</p>
              <button
                type="button"
                aria-label={`Edit MDX for component ${selection.componentKey}`}
                className="text-sm text-primary hover:underline disabled:opacity-40 disabled:cursor-not-allowed"
                onClick={() => selectedComponent?.mdx_body != null && onOpenMdxModal({
                  type: 'component', componentKey: selection.componentKey, mdxBody: selectedComponent.mdx_body
                })}
                disabled={!selectedComponent?.mdx_body}
              >
                Edit MDX source
              </button>
            </div>
          )}

        </TabsContent>

        {/* ── Translations tab ── */}
        <TabsContent value="translations" className="flex-1 min-h-0 overflow-y-auto m-0 p-3">
          {currentMdxBody ? (
            <TranslationEditor
              key={selectionKey}
              mdxBody={currentMdxBody}
              themeName={themeName}
              locale={previewLocale}
              onPreviewRefresh={onPreviewRefresh}
            />
          ) : (
            <p className="text-sm text-muted-foreground">Select a page or component to edit translations.</p>
          )}
        </TabsContent>

        {/* ── Styles tab (colors + radius) ── */}
        <TabsContent value="colors" className="flex-1 min-h-0 overflow-y-auto m-0 p-3 space-y-5">
          {currentMdxBody ? (
            <>
              <MdxColorEditor
                key={selectionKey}
                mdxBody={currentMdxBody}
                onSave={handleColorSave}
                onLivePreview={onLivePreview}
                saving={colorSaving}
                disableAutoSave={disableAutoSave}
              />
              <div className="border-t border-border pt-4">
                <MdxRadiusEditor
                  key={selectionKey}
                  mdxBody={currentMdxBody}
                  onSave={handleRadiusSave}
                  onLivePreview={onLivePreview}
                  saving={radiusSaving}
                />
              </div>
            </>
          ) : (
            <p className="text-sm text-muted-foreground">Select a page or component to edit styles.</p>
          )}
        </TabsContent>

        {/* ── Theme tab ── */}
        <TabsContent value="theme" className="flex-1 min-h-0 overflow-y-auto m-0 p-3 space-y-5">
          <p className="text-[10px] text-muted-foreground uppercase tracking-wider">Visual settings</p>
          <ThemeVisualSettings shopTheme={shopTheme} onSave={onVisualSave} disableAutoSave={disableAutoSave} />

          <div className="border-t border-border pt-4">
            <ThemeImporter
              shopId={shopId}
              currentThemeName={themeName}
              themesList={themesList}
              onDone={onPreviewRefresh}
            />
          </div>
        </TabsContent>
      </Tabs>
    </aside>
  )
}

const tabCls = cn(
  'h-7 px-2.5 text-xs rounded-sm data-[state=active]:bg-muted data-[state=active]:text-foreground',
  'text-muted-foreground'
)
