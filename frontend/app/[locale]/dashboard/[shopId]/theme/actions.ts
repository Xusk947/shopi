'use server'

import type { shops } from '@/lib/client'
import { callApi } from '@/lib/api-server'

function isUnauthorized (e: unknown): boolean {
  return e instanceof Error && e.message === 'Unauthorized'
}

export type ThemeEditorData = {
  themeFull: shops.ThemeFull
  shopTheme: shops.Theme
  themesList: shops.ThemeRecord[]
}

export type ThemeEditorDataError = {
  error: string
}

/** First active product ID for theme editor preview (storefront only shows active). */
export async function getFirstProductId (shopId: string): Promise<string | null> {
  try {
    const res = await callApi('products', 'ListShopProducts', [shopId]) as { products?: { id: string }[] }
    const first = res.products?.[0]
    return first?.id ?? null
  } catch {
    return null
  }
}

export async function getThemeEditorData (shopId: string): Promise<ThemeEditorData | ThemeEditorDataError> {
  try {
    const [themesRes, themeFull, shopTheme] = await Promise.all([
      callApi('shops', 'ListThemes', []),
      callApi('shops', 'GetShopThemeFull', [shopId]),
      callApi('shops', 'GetTheme', [shopId])
    ]) as [shops.ListThemesResponse, shops.ThemeFull, shops.Theme]
    return {
      themeFull,
      shopTheme,
      themesList: themesRes.themes
    }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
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
  try {
    await callApi('shops', 'UpdateTheme', [shopId, params as shops.UpdateThemeParams])
    return { ok: true }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
    const message = err instanceof Error ? err.message : 'Failed to update theme'
    return { error: message }
  }
}

export async function updateThemePage (
  themeName: string,
  params: shops.UpdateThemePageParams
): Promise<{ ok: true; page: shops.ThemePage } | { error: string }> {
  try {
    const page = await callApi('shops', 'UpdateThemePage', [themeName, params]) as shops.ThemePage
    return { ok: true, page }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
    const message = err instanceof Error ? err.message : 'Failed to update page'
    return { error: message }
  }
}

export async function updateThemeComponent (
  themeName: string,
  params: shops.UpdateThemeComponentParams
): Promise<{ ok: true; component: shops.ThemeComponent } | { error: string }> {
  try {
    const component = await callApi('shops', 'UpdateThemeComponent', [themeName, params]) as shops.ThemeComponent
    return { ok: true, component }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
    const message = err instanceof Error ? err.message : 'Failed to update component'
    return { error: message }
  }
}

export async function listTranslations (
  themeName: string,
  locale: string
): Promise<{ items: shops.ThemeTranslationItem[] } | { error: string }> {
  try {
    const res = await callApi('shops', 'ListThemeTranslations', [themeName, locale]) as shops.ListThemeTranslationsResponse
    return { items: res.items ?? [] }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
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
  try {
    await callApi('shops', 'UpsertThemeTranslation', [themeName, locale, { key, value }])
    return { ok: true }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
    const message = err instanceof Error ? err.message : 'Failed to save translation'
    return { error: message }
  }
}

export async function setShopTheme (
  shopId: string,
  themeName: string
): Promise<{ ok: true } | { error: string }> {
  try {
    await callApi('shops', 'SetShopTheme', [shopId, { theme_name: themeName }])
    return { ok: true }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
    const message = err instanceof Error ? err.message : 'Failed to set shop theme'
    return { error: message }
  }
}

/**
 * Import template into the shop: backend refreshes the template from disk
 * (themes/{name}/) when present, then overwrites the shop's theme (pages, components, visual).
 */
export async function resetShopToTheme (
  shopId: string,
  _currentThemeName: string,
  targetThemeName: string
): Promise<{ ok: true } | { error: string }> {
  try {
    await callApi('shops', 'ResetShopToTheme', [shopId, { theme_name: targetThemeName }])
    return { ok: true }
  } catch (err) {
    if (isUnauthorized(err)) return { error: 'unauthenticated' }
    const message = err instanceof Error ? err.message : 'Failed to import theme'
    return { error: message }
  }
}

/** Report theme preview render error so the design AI can see and fix it (e.g. missing component). */
export async function reportThemeRenderError (shopId: string, message: string) {
  try {
    await callApi('shops', 'ReportThemeRenderError', [shopId, { message }])
  } catch {
    // unauthenticated or other -  ignore
  }
}
