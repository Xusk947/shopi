import React from 'react'
import { redirect } from 'next/navigation'
import { getThemeEditorData, getFirstProductId } from './actions'
import { ThemeEditorLayout } from './theme-editor-layout'

/**
 * Theme editor page: RSC, data via getThemeEditorData (server). Uses getAuth() in actions.
 */
type Props = {
  params: Promise<{ locale: string; shopId: string }>
}

export default async function ThemeEditorPage ({ params }: Props) {
  const { locale, shopId } = await params
  const [data, firstProductId] = await Promise.all([
    getThemeEditorData(shopId),
    getFirstProductId(shopId)
  ])

  if ('error' in data) {
    if (data.error === 'unauthenticated') {
      redirect(`/${locale}`)
    }
    return (
      <div className="flex flex-col h-full min-h-[calc(100vh-2rem)]">
        <header className="border-b border-border px-6 py-4">
          <h1 className="text-lg font-semibold">Theme</h1>
        </header>
        <div className="flex-1 px-6 py-4">
          <p className="text-destructive text-sm">{data.error}</p>
        </div>
      </div>
    )
  }

  return (
    <ThemeEditorLayout
      locale={locale}
      shopId={shopId}
      themeFull={data.themeFull}
      shopTheme={data.shopTheme}
      themesList={data.themesList}
      firstProductId={firstProductId}
    />
  )
}
