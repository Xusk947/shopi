/**
 * Server-side translations: from API (shops theme translations) with fallback to YAML in content/mdx/locales.
 */

import { readFile } from 'fs/promises'
import { dirname, join } from 'path'
import { fileURLToPath } from 'url'
import { parse as parseYaml } from 'yaml'

const thisDir = dirname(fileURLToPath(import.meta.url))
const CONTENT_DIR = join(process.cwd(), 'content', 'mdx')
const LOCALES_DIR = join(CONTENT_DIR, 'locales')
const LOCALES_DIR_FALLBACK = join(thisDir, '..', 'content', 'mdx', 'locales')

const apiBase = (typeof process !== 'undefined' && process.env.ENCORE_API_URL) || 'http://localhost:4000'
const cacheYaml: Record<string, Record<string, string>> = {}
const cacheApi: Record<string, Record<string, string>> = {}

/** Рекурсивно разворачивает объект в плоский ключ через точку */
function flatten (obj: Record<string, unknown>, prefix = ''): Record<string, string> {
  const out: Record<string, string> = {}
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix ? `${prefix}.${k}` : k
    if (v != null && typeof v === 'object' && !Array.isArray(v)) {
      Object.assign(out, flatten(v as Record<string, unknown>, key))
    } else if (typeof v === 'string') {
      out[key] = v
    }
  }
  return out
}

async function loadLocaleFromYaml (locale: string): Promise<Record<string, string>> {
  const cached = cacheYaml[locale]
  if (cached) return cached

  const filename = `${locale}.yaml`
  let raw: string
  try {
    raw = await readFile(join(LOCALES_DIR, filename), 'utf-8')
  } catch {
    try {
      raw = await readFile(join(LOCALES_DIR_FALLBACK, filename), 'utf-8')
    } catch {
      cacheYaml[locale] = {}
      return {}
    }
  }

  const parsed = parseYaml(raw) as Record<string, unknown>
  const flat = flatten(parsed ?? {})
  cacheYaml[locale] = flat
  return flat
}

async function loadTranslationsFromApi (shopId: string, locale: string): Promise<Record<string, string> | null> {
  const cacheKey = `${shopId}:${locale}`
  try {
    const url = `${apiBase.replace(/\/$/, '')}/shops/${encodeURIComponent(shopId)}/translations/${encodeURIComponent(locale)}`
    // In dev: no-store so theme editor changes apply immediately.
    // In prod: revalidate every 30s — good balance between freshness and performance.
    const fetchOpts: RequestInit = process.env.NODE_ENV === 'production'
      ? { next: { revalidate: 30 } }
      : { cache: 'no-store' }
    const res = await fetch(url, fetchOpts)
    if (!res.ok) return null
    const data = (await res.json()) as { translations?: Record<string, string> }
    const messages = data?.translations
    if (messages && typeof messages === 'object' && Object.keys(messages).length > 0) {
      cacheApi[cacheKey] = messages
      return messages
    }
  } catch {
    // ignore
  }
  return null
}

export type TFunction = (key: string) => string

/**
 * Возвращает объект для scope: { t }.
 * Сначала запрашивает переводы из API (тема магазина), при ошибке или пустом ответе — из YAML.
 */
export async function getTranslations (shopId: string, locale: string): Promise<{ t: TFunction }> {
  const fromApi = await loadTranslationsFromApi(shopId, locale)
  const messages = fromApi ?? await loadLocaleFromYaml(locale)
  const t: TFunction = (key: string) => messages[key] ?? key
  return { t }
}
