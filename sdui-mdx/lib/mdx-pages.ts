/**
 * SDUI page registry: reads route + data from MDX frontmatter and matches path.
 */

import { readFile, readdir } from 'fs/promises'
import { dirname, join } from 'path'
import { fileURLToPath } from 'url'

const thisDir = dirname(fileURLToPath(import.meta.url))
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

let pagesCache: PageConfig[] | null = null

async function loadPages (): Promise<PageConfig[]> {
  if (pagesCache) return pagesCache
  const files = await readdir(CONTENT_DIR)
  const mdxFiles = files.filter(f => f.endsWith('.mdx')) // only top-level .mdx, not components/
  const pages: PageConfig[] = []
  for (const filename of mdxFiles) {
    const raw = await readFile(join(CONTENT_DIR, filename), 'utf-8')
    const parsed = parseFrontmatter(raw)
    if (parsed && parsed.route && Array.isArray(parsed.data)) {
      pages.push({
        route: parsed.route,
        data: parsed.data as PageDataKey[],
        filename
      })
    }
  }
  pagesCache = pages
  return pages
}

/** Количество сегментов в route (для сортировки: сначала более специфичные). */
function routeSegmentCount (route: string): number {
  return route.split('/').filter(Boolean).length
}

/**
 * Returns which page to render for the given path and dynamic params.
 * Сначала точное совпадение, затем паттерны — при этом более длинные (специфичные) маршруты проверяются раньше, чтобы /products/:id/v2 не перехватывался маршрутом /products/:id.
 */
export async function getPageForPath (path: string): Promise<{
  filename: string
  data: PageDataKey[]
  params: Record<string, string>
} | null> {
  const pages = await loadPages()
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

const bodyCache: Record<string, string> = {}

/**
 * Returns MDX source without frontmatter (body only). Cached per filename.
 */
export async function getMdxBody (filename: string): Promise<string> {
  if (bodyCache[filename]) return bodyCache[filename]
  let raw: string
  try {
    raw = await readFile(join(CONTENT_DIR, filename), 'utf-8')
  } catch {
    raw = await readFile(join(thisDir, '..', 'content', 'mdx', filename), 'utf-8')
  }
  const stripped = raw.replace(FRONTMATTER_RE, '').trimStart()
  bodyCache[filename] = stripped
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

let componentsCache: Record<string, string> | null = null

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

export async function getMdxComponentBodies (): Promise<Record<string, string>> {
  const useCache = process.env.NODE_ENV !== 'development'
  if (useCache && componentsCache && Object.keys(componentsCache).length > 0) return componentsCache
  const merged: Record<string, string> = {}
  for (const dir of [COMPONENTS_DIR, COMPONENTS_DIR_FALLBACK]) {
    try {
      const out = await readComponentBodiesFromDir(dir)
      for (const [name, body] of Object.entries(out)) {
        if (!merged[name]) merged[name] = body
      }
    } catch {
      // skip this path
    }
  }
  if (Object.keys(merged).length > 0 && useCache) componentsCache = merged
  return merged
}
