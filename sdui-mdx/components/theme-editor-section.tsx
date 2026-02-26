'use client'

import React, { createContext, useContext } from 'react'

/** In editor mode, set by ShopLayout wrapper so Section can form page:route:blockKey. */
const ThemeEditorPageKeyContext = createContext<string | null>(null)

export function ThemeEditorPageProvider ({
  value,
  children
}: {
  value: string
  children: React.ReactNode
}) {
  return (
    <ThemeEditorPageKeyContext.Provider value={value}>
      {children}
    </ThemeEditorPageKeyContext.Provider>
  )
}

/**
 * Wraps a logical block of page content so the theme editor can select it separately.
 * Use in page MDX: <Section editorKey="hero">...</Section> so the block is selectable as "page:/:hero".
 * Without this, the whole page is one "page content" block.
 */
export function ThemeEditorSection ({
  editorKey,
  children
}: {
  editorKey: string
  children?: React.ReactNode
}) {
  const pageKey = useContext(ThemeEditorPageKeyContext)
  if (!pageKey) return <>{children}</>
  const key = `${pageKey}:${editorKey}`
  return (
    <div data-theme-editor-key={key} style={{ display: 'contents' }}>
      {children}
    </div>
  )
}
