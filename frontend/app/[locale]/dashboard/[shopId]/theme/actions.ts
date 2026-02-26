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

/** First active product ID for theme editor preview (storefront only shows active). */
export async function getFirstProductId (shopId: string): Promise<string | null> {
  const client = await getClient()
  if (!client) return null
  try {
    const res = await client.products.ListShopProducts(shopId)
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

/**
 * Full import: overwrites all pages, components and visual settings of the
 * current theme with the target template, then switches the shop to it.
 */
export async function resetShopToTheme (
  shopId: string,
  currentThemeName: string,
  targetThemeName: string
): Promise<{ ok: true } | { error: string }> {
  const client = await getClient()
  if (!client) return { error: 'unauthenticated' }
  try {
    const full = await client.shops.GetThemeFull(targetThemeName)

    await Promise.all([
      // Pages
      ...(full.pages ?? []).map(p =>
        client.shops.UpdateThemePage(currentThemeName, {
          route: p.route,
          name: p.name ?? p.route,
          mdx_body: p.mdx_body ?? ''
        })
      ),
      // Components
      ...(full.components ?? []).map(c =>
        client.shops.UpdateThemeComponent(currentThemeName, {
          component_key: c.component_key,
          mdx_body: c.mdx_body ?? ''
        })
      )
    ])

    // Reset visual settings from template defaults
    const { theme } = full
    await client.shops.UpdateTheme(shopId, {
      primary_color: theme.primary_color,
      background_color: theme.background_color,
      accent_color: theme.accent_color,
      text_color: theme.text_color,
      text_muted_color: theme.text_muted_color,
      font_heading: theme.font_heading,
      font_body: theme.font_body,
      header_style: theme.header_style,
      border_radius: theme.border_radius
    })

    // Switch shop to the target theme if different
    if (targetThemeName !== currentThemeName) {
      await client.shops.SetShopTheme(shopId, { theme_name: targetThemeName })
    }

    return { ok: true }
  } catch (err) {
    const message = err instanceof Error ? err.message : 'Failed to import theme'
    return { error: message }
  }
}

/** Report theme preview render error so the design AI can see and fix it (e.g. missing component). */
export async function reportThemeRenderError (shopId: string, message: string) {
  const client = await getClient()
  if (!client) return
  await client.shops.ReportThemeRenderError(shopId, { message })
}
