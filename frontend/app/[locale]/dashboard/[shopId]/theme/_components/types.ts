import type { shops } from '@/lib/client'

export type ThemeEditorLayoutProps = {
  locale: string
  shopId: string
  themeFull: shops.ThemeFull
  shopTheme: shops.Theme
  themesList: shops.ThemeRecord[]
  firstProductId: string | null
}

export type Selection =
  | { type: 'page'; route: string; name?: string | null }
  | { type: 'component'; componentKey: string }
  | null
