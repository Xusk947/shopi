'use server'

import type { shops } from '@/lib/client'
import { getClient } from '@/lib/auth-server'

export type ThemeEditorData = {
  themeFull: shops.ThemeFull
  shopTheme: shops.Theme
  themesList: shops.ThemeRecord[]
}

export type ThemeEditorDataError = {
  error: string
}

export async function getFirstProductId (shopId: string): Promise<string | null> {
  const client = await getClient()
  if (!client) return null
  try {
    const res = await client.products.ListProducts({
      ShopID: shopId,
      Limit: 1,
      Offset: 0,
      Status: ''
    })
    const first = res.products?.[0]
    return first?.id ?? null
  } catch {
    return null
  }
}

export async function getThemeEditorData (shopId: string): Promise<ThemeEditorData | ThemeEditorDataError> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    const [themesRes, themeFull, shopTheme] = await Promise.all([
      client.shops.ListThemes(),
      client.shops.GetShopThemeFull(shopId),
      client.shops.GetTheme(shopId)
    ])
    return {
      themeFull,
      shopTheme,
      themesList: themesRes.themes
    }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to load theme data'
    return { error: message }
  }
}

export async function updateThemeVisual (
  shopId: string,
  params: Partial<{
    primary_color: string
    background_color: string
    accent_color: string
    text_color: string
    text_muted_color: string
    font_heading: string
    font_body: string
    header_style: string
    border_radius: string
  }>
): Promise<{ ok: true } | { error: string }> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    await client.shops.UpdateTheme(shopId, params as shops.UpdateThemeParams)
    return { ok: true }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to update theme'
    return { error: message }
  }
}

export async function updateThemePage (
  themeName: string,
  params: shops.UpdateThemePageParams
): Promise<{ ok: true; page: shops.ThemePage } | { error: string }> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    const page = await client.shops.UpdateThemePage(themeName, params)
    return { ok: true, page }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to update page'
    return { error: message }
  }
}

export async function updateThemeComponent (
  themeName: string,
  params: shops.UpdateThemeComponentParams
): Promise<{ ok: true; component: shops.ThemeComponent } | { error: string }> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    const component = await client.shops.UpdateThemeComponent(themeName, params)
    return { ok: true, component }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to update component'
    return { error: message }
  }
}

export async function listTranslations (
  themeName: string,
  locale: string
): Promise<{ items: shops.ThemeTranslationItem[] } | { error: string }> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    const res = await client.shops.ListThemeTranslations(themeName, locale)
    return { items: res.items ?? [] }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to load translations'
    return { error: message }
  }
}

export async function upsertTranslation (
  themeName: string,
  locale: string,
  key: string,
  value: string
): Promise<{ ok: true } | { error: string }> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    await client.shops.UpsertThemeTranslation(themeName, locale, { key, value })
    return { ok: true }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to save translation'
    return { error: message }
  }
}

export async function setShopTheme (
  shopId: string,
  themeName: string
): Promise<{ ok: true } | { error: string }> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    await client.shops.SetShopTheme(shopId, { theme_name: themeName })
    return { ok: true }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to set shop theme'
    return { error: message }
  }
}
