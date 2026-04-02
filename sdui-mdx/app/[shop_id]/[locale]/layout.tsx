import { notFound } from 'next/navigation'
import { unstable_noStore as noStore } from 'next/cache'
import type { Metadata } from 'next'
import Client, { Local } from '@/lib/client'
import type { shops } from '@/lib/client'

const LOCALES = ['en', 'ru'] as const
const baseURL = (typeof process !== 'undefined' && process.env.ENCORE_API_URL) || Local
const api = new Client(baseURL)

async function getShop (shopId: string) {
  try {
    return await api.shops.GetShop(shopId)
  } catch {
    return null
  }
}

async function getShopTheme (shopId: string): Promise<shops.Theme | null> {
  try {
    return await api.shops.GetTheme(shopId)
  } catch {
    return null
  }
}

type Props = {
  children: React.ReactNode
  params: Promise<{ shop_id: string; locale: string }>
}

export async function generateMetadata ({ params }: { params: Promise<{ shop_id: string; locale: string }> }): Promise<Metadata> {
  const { shop_id, locale } = await params
  if (!LOCALES.includes(locale as typeof LOCALES[number])) return { title: 'Shop' }
  const shop = await getShop(shop_id)
  return {
    title: shop?.name ?? 'Shop',
    description: shop?.description ?? undefined
  }
}

export default async function ShopLocaleLayout ({ children, params }: Props) {
  const { shop_id, locale } = await params

  if (!LOCALES.includes(locale as typeof LOCALES[number])) {
    notFound()
  }

  // Always fetch fresh theme so that when the shop updates theme (e.g. from dashboard),
  // the storefront re-renders with new CSS/fonts without serving a cached layout.
  noStore()
  const theme = await getShopTheme(shop_id)
  const themeCss = theme ? buildThemeCss(theme) : ''
  const fontLinks = theme ? buildFontLinks(theme) : []

  return (
    <div className="min-h-screen flex flex-col">
      {/* Preconnect to Google Fonts origin -  eliminates handshake latency */}
      {fontLinks.length > 0 && (
        <>
          <link rel="preconnect" href="https://fonts.googleapis.com" />
          <link rel="preconnect" href="https://fonts.gstatic.com" crossOrigin="anonymous" />
          {fontLinks.map(href => (
            <link key={href} rel="stylesheet" href={href} />
          ))}
        </>
      )}
      {themeCss && <style dangerouslySetInnerHTML={{ __html: themeCss }} />}
      {children}
    </div>
  )
}

// ─── CSS variable injection ───────────────────────────────────────────────────

const HEX_RE = /^#[0-9a-fA-F]{6}$/

function isHex (v: string | undefined): v is string {
  return typeof v === 'string' && HEX_RE.test(v)
}

/**
 * Returns white or black depending on which has better contrast with the given hex color.
 * Used to auto-derive `--primary-foreground` etc.
 */
function contrastColor (hex: string): string {
  const r = parseInt(hex.slice(1, 3), 16)
  const g = parseInt(hex.slice(3, 5), 16)
  const b = parseInt(hex.slice(5, 7), 16)
  // Perceived luminance (sRGB)
  const lum = (0.299 * r + 0.587 * g + 0.114 * b) / 255
  return lum > 0.55 ? '#000000' : '#ffffff'
}

/**
 * Converts stored shop theme fields to a `:root { … }` CSS block that overrides
 * the default shadcn/tailwind CSS variables so every shadcn component and
 * Tailwind utility (`bg-primary`, `text-foreground`, etc.) picks up the shop's brand.
 *
 * Only non-empty hex values are emitted so missing fields fall back to globals.css defaults.
 */
function buildThemeCss (theme: shops.Theme): string {
  const vars: string[] = []

  // Primary -  used by buttons, links, rings
  if (isHex(theme.primary_color)) {
    const fg = contrastColor(theme.primary_color)
    vars.push(`--primary: ${theme.primary_color}`)
    vars.push(`--primary-foreground: ${fg}`)
    vars.push(`--ring: ${theme.primary_color}`)
    vars.push(`--sidebar-primary: ${theme.primary_color}`)
    vars.push(`--sidebar-primary-foreground: ${fg}`)
  }

  // Background -  page, card, popover surfaces
  if (isHex(theme.background_color)) {
    vars.push(`--background: ${theme.background_color}`)
    vars.push(`--card: ${theme.background_color}`)
    vars.push(`--popover: ${theme.background_color}`)
  }

  // Accent -  secondary surfaces (hover states, badges)
  if (isHex(theme.accent_color)) {
    const accentFg = contrastColor(theme.accent_color)
    vars.push(`--accent: ${theme.accent_color}`)
    vars.push(`--accent-foreground: ${accentFg}`)
    vars.push(`--secondary: ${theme.accent_color}`)
    vars.push(`--secondary-foreground: ${accentFg}`)
    vars.push(`--muted: ${theme.accent_color}`)
  }

  // Text -  primary foreground
  if (isHex(theme.text_color)) {
    vars.push(`--foreground: ${theme.text_color}`)
    vars.push(`--card-foreground: ${theme.text_color}`)
    vars.push(`--popover-foreground: ${theme.text_color}`)
  }

  // Muted text
  if (isHex(theme.text_muted_color)) {
    vars.push(`--muted-foreground: ${theme.text_muted_color}`)
  }

  // Border radius -  affects all rounded-* utilities via calc(var(--radius) ± Xpx).
  // Only apply when value is a valid CSS length with units (e.g. "0.5rem", "8px").
  // Bare "0" without units is skipped -  the globals.css default (0.625rem) applies instead,
  // preventing calc(var(--radius) - 4px) from becoming negative and clamping to 0 (square).
  const rawRadius = theme.border_radius?.trim()
  if (rawRadius && /^\d+(\.\d+)?(px|rem|em)$/.test(rawRadius)) {
    vars.push(`--radius: ${rawRadius}`)
  }

  // Font CSS variables + actual font-family rules (so elements without a utility class also pick it up)
  const heading = theme.font_heading?.trim()
  const body = theme.font_body?.trim()

  if (body) {
    vars.push(`--font-sans: '${body}', sans-serif`)
  }
  if (heading) {
    vars.push(`--font-heading: '${heading}', serif`)
  }

  const rootBlock = vars.length > 0
    ? `:root { ${vars.map(v => `${v};`).join(' ')} }`
    : ''

  // Apply fonts to actual elements so the full page uses them
  const fontRules: string[] = []
  if (body) {
    fontRules.push(`body { font-family: '${body}', sans-serif; }`)
  }
  if (heading) {
    fontRules.push(`h1,h2,h3,h4,h5,h6 { font-family: '${heading}', serif; }`)
  }

  return [rootBlock, ...fontRules].filter(Boolean).join('\n')
}

/**
 * Builds Google Fonts stylesheet URLs for the fonts stored in the shop theme.
 * Returns an array of href strings to inject as <link rel="stylesheet">.
 * Each font gets its own URL so they can load in parallel.
 */
function buildFontLinks (theme: shops.Theme): string[] {
  const seen = new Set<string>()
  const fonts: string[] = []

  for (const name of [theme.font_body, theme.font_heading]) {
    const f = name?.trim()
    if (f && !seen.has(f)) {
      seen.add(f)
      fonts.push(f)
    }
  }

  return fonts.map(
    f => `https://fonts.googleapis.com/css2?family=${encodeURIComponent(f)}:wght@300;400;500;600;700&display=swap`
  )
}
