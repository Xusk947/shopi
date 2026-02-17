/**
 * SDUI page registry: reads route + data from MDX frontmatter and matches path.
 */

import { readFile, readdir } from 'fs/promises'
import { dirname, join } from 'path'
import { fileURLToPath } from 'url'

const thisDir = dirname(fileURLToPath(import.meta.url))
// NOTE: The legacy file-based MDX content under content/mdx has been removed.
// We now load MDX templates from the Encore backend (themes service) where
// themes, pages and components are stored in the database.
const CONTENT_DIR = join(process.cwd(), 'content', 'mdx')
const COMPONENTS_DIR = join(CONTENT_DIR, 'components')
const COMPONENTS_DIR_FALLBACK = join(thisDir, '..', 'content', 'mdx', 'components')

export type PageDataKey = 'shop' | 'products' | 'product'

export interface PageConfig {
  route: string
  data: PageDataKey[]
  filename: string
}

const FRONTMATTER_RE = /^---\r?\n([\s\S]*?)\r?\n---\r?\n?/
const ROUTE_RE = /^route:\s*["']?([^"'\n]+)["']?\s*$/m
const DATA_RE = /^data:\s*\[([^\]]*)\]\s*$/m

function parseFrontmatter (raw: string): { route: string; data: string[] } | null {
  const match = raw.match(FRONTMATTER_RE)
  if (!match) return null
  const block = match[1]
  const routeMatch = block.match(ROUTE_RE)
  const dataMatch = block.match(DATA_RE)
  if (!routeMatch) return null
  const route = routeMatch[1].trim()
  const data = dataMatch
    ? dataMatch[1].split(',').map(s => s.trim()).filter(Boolean)
    : []
  return { route, data }
}

/** Match path like "/products/abc-123" against pattern "/products/:id" → { id: "abc-123" } */
function matchRoute (path: string, pattern: string): Record<string, string> | null {
  const pathSegs = path.split('/').filter(Boolean)
  const patternSegs = pattern.split('/').filter(Boolean)
  if (pathSegs.length !== patternSegs.length) return null
  const params: Record<string, string> = {}
  for (let i = 0; i < patternSegs.length; i++) {
    if (patternSegs[i].startsWith(':')) {
      params[patternSegs[i].slice(1)] = pathSegs[i]
    } else if (patternSegs[i] !== pathSegs[i]) {
      return null
    }
  }
  return params
}

type ThemeFullFromApi = {
  theme: unknown
  pages: Array<{ route: string; name?: string; mdx_body: string }>
  components: Array<{ component_key: string; mdx_body: string }>
}

async function loadThemeForShop (shopId: string): Promise<ThemeFullFromApi> {
  const { default: Client, Local } = await import('./client')
  const client = new Client(Local)
  const full = await client.shops.GetShopThemeFull(shopId) as ThemeFullFromApi
  return full
}

async function loadPages (shopId: string): Promise<PageConfig[]> {
  const full = await loadThemeForShop(shopId)
  const pages: PageConfig[] = []
  for (const p of full.pages) {
    const parsed = parseFrontmatter(p.mdx_body)
    const route = parsed?.route || p.route
    const data = parsed?.data ?? ['shop'] // default to shop data if not specified
    pages.push({
      route,
      data: data as PageDataKey[],
      filename: p.route // we use route as identifier when fetching body from backend
    })
  }

  return pages
}

/** Количество сегментов в route (для сортировки: сначала более специфичные). */
function routeSegmentCount (route: string): number {
  return route.split('/').filter(Boolean).length
}

/**
 * Returns which page to render for the given path and dynamic params.
 * Сначала точное совпадение, затем паттерны — при этом более длинные (специфичные) маршруты проверяются раньше, чтобы /products/:id/v2 не перехватывался маршрутом /products/:id.
 *
 * Theme is resolved per shop: shopId → active theme (via shops.GetShopThemeFull).
 */
export async function getPageForPath (shopId: string, path: string): Promise<{
  filename: string
  data: PageDataKey[]
  params: Record<string, string>
} | null> {
  const pages = await loadPages(shopId)
  const pathNorm = path === '' ? '/' : path.startsWith('/') ? path : `/${path}`

  // Exact match first
  const exact = pages.find(p => p.route === pathNorm)
  if (exact) return { filename: exact.filename, data: exact.data, params: {} }

  // Pattern match: более специфичные маршруты (больше сегментов) проверяем первыми
  const withPatterns = pages.filter(p => p.route.includes(':')).sort((a, b) => routeSegmentCount(b.route) - routeSegmentCount(a.route))
  for (const p of withPatterns) {
    const params = matchRoute(pathNorm, p.route)
    if (params) return { filename: p.filename, data: p.data, params }
  }

  return null
}

/**
 * Returns MDX source without frontmatter (body only). Cached per filename.
 */
export async function getMdxBody (shopId: string, filename: string): Promise<string> {
  // When using DB-backed themes we treat filename as the page route and
  // fetch the MDX body from the active theme for this shop.
  const full = await loadThemeForShop(shopId)

  const page = full.pages.find(p => p.route === filename)
  if (!page) throw new Error(`MDX page not found for route ${filename}`)

  const stripped = page.mdx_body.replace(FRONTMATTER_RE, '').trimStart()
  return stripped
}

/** kebab-case to PascalCase: add-to-cart-block → AddToCartBlock */
function filenameToComponentName (filename: string): string {
  const base = filename.replace(/\.mdx$/, '')
  return base.split('-').map(s => s.charAt(0).toUpperCase() + s.slice(1)).join('')
}

/** path segment to PascalCase: product → Product */
function segmentToPascal (segment: string): string {
  if (!segment) return ''
  return segment.charAt(0).toUpperCase() + segment.slice(1).toLowerCase()
}

/**
 * Relative path to component name: product/image.mdx → ProductImage, add-to-cart-block.mdx → AddToCartBlock
 */
function relativePathToComponentName (relativePath: string): string {
  const normalized = relativePath.replace(/\\/g, '/')
  const parts = normalized.split('/').filter(Boolean)
  if (parts.length === 1) return filenameToComponentName(parts[0])
  const dirs = parts.slice(0, -1)
  const file = parts[parts.length - 1]
  const dirPrefix = dirs.map(segmentToPascal).join('')
  return dirPrefix + filenameToComponentName(file)
}

/**
 * Recursively collects .mdx files from dir; keys = relative paths (with /), values = full path for reading.
 */
async function listMdxFilesRecursive (dir: string, base = ''): Promise<Array<{ relativePath: string; fullPath: string }>> {
  const entries = await readdir(join(dir, base), { withFileTypes: true })
  const result: Array<{ relativePath: string; fullPath: string }> = []
  for (const e of entries) {
    const rel = base ? `${base}/${e.name}` : e.name
    if (e.isDirectory()) {
      result.push(...await listMdxFilesRecursive(dir, rel))
    } else if (e.name.endsWith('.mdx')) {
      result.push({ relativePath: rel, fullPath: join(dir, rel) })
    }
  }
  return result
}

/**
 * Loads all MDX fragments from content/mdx/components (including subdirs, e.g. product/image.mdx → ProductImage).
 * Key = component name (folder + filename in PascalCase), value = MDX body.
 */
async function readComponentBodiesFromDir (dir: string): Promise<Record<string, string>> {
  const out: Record<string, string> = {}
  const list = await listMdxFilesRecursive(dir)
  for (const { relativePath, fullPath } of list) {
    const raw = await readFile(fullPath, 'utf-8')
    const stripped = raw.replace(FRONTMATTER_RE, '').trimStart()
    const name = relativePathToComponentName(relativePath)
    out[name] = stripped
  }
  return out
}

function componentKeyToName (key: string): string {
  // Reuse relativePathToComponentName by faking a .mdx filename.
  return relativePathToComponentName(`${key}.mdx`)
}

export async function getMdxComponentBodies (shopId: string): Promise<Record<string, string>> {
  const full = await loadThemeForShop(shopId)
  const merged: Record<string, string> = {}

  for (const c of full.components) {
    const name = componentKeyToName(c.component_key)
    const stripped = c.mdx_body.replace(FRONTMATTER_RE, '').trimStart()
    merged[name] = stripped
  }

  return merged
}

/**
 * Returns a map of PascalCase component name → original component_key.
 * Used by theme editor to associate DOM elements with their backend keys.
 * e.g. { ShopLayout: 'shop/layout', ShopHeader: 'shop/header' }
 */
export async function getMdxComponentKeys (shopId: string): Promise<Record<string, string>> {
  const full = await loadThemeForShop(shopId)
  const result: Record<string, string> = {}
  for (const c of full.components) {
    const name = componentKeyToName(c.component_key)
    result[name] = c.component_key
  }
  return result
}
