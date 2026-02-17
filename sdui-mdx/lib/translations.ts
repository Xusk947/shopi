/**
 * Server-side translations: YAML in content/mdx/locales/{locale}.yaml, доступ в MDX через scope.t('key').
 */

import { readFile } from 'fs/promises'
import { dirname, join } from 'path'
import { fileURLToPath } from 'url'
import { parse as parseYaml } from 'yaml'

const thisDir = dirname(fileURLToPath(import.meta.url))
const CONTENT_DIR = join(process.cwd(), 'content', 'mdx')
const LOCALES_DIR = join(CONTENT_DIR, 'locales')
const LOCALES_DIR_FALLBACK = join(thisDir, '..', 'content', 'mdx', 'locales')

const cache: Record<string, Record<string, string>> = {}

/** Рекурсивно разворачивает объект в плоский ключ через точку: { product: { back: '...' } } → { 'product.back': '...' } */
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

async function loadLocale (locale: string): Promise<Record<string, string>> {
  const cached = cache[locale]
  if (cached) return cached

  const filename = `${locale}.yaml`
  let raw: string
  try {
    raw = await readFile(join(LOCALES_DIR, filename), 'utf-8')
  } catch {
    try {
      raw = await readFile(join(LOCALES_DIR_FALLBACK, filename), 'utf-8')
    } catch {
      cache[locale] = {}
      return {}
    }
  }

  const parsed = parseYaml(raw) as Record<string, unknown>
  const flat = flatten(parsed ?? {})
  cache[locale] = flat
  return flat
}

export type TFunction = (key: string) => string

/**
 * Возвращает объект для scope: { t }.
 * t('product.back') → строка из locales/{locale}.yaml по ключу product.back (вложенность через точку).
 * Если ключа нет — возвращается сам ключ.
 */
export async function getTranslations (locale: string): Promise<{ t: TFunction }> {
  const messages = await loadLocale(locale)
  const t: TFunction = (key: string) => messages[key] ?? key
  return { t }
}
