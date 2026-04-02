import { notFound } from 'next/navigation'
import { unstable_noStore as noStore } from 'next/cache'
import { MDXRemote } from 'next-mdx-remote/rsc'
import { getPageForPath, getMdxBody } from '@/lib/mdx-pages'
import { getTranslations } from '@/lib/translations'
import {
  getShopCached,
  listProductsWithImagesCached,
  getProductCached,
  resolveProductScope
} from '@/lib/shop-api'
import { buildMdxComponents } from './mdx-components'
import { EditorBridge } from '@/components/editor-bridge'
import { ThemePreviewMounted } from '@/components/theme-preview-mounted'

export const revalidate = 60

type Props = {
  params: Promise<{ shop_id: string; locale: string; pages?: string[] }>
  searchParams?: Promise<{ variant?: string; _t?: string; theme_editor?: string }>
}

export default async function ShopPage ({ params, searchParams }: Props) {
  const { shop_id, locale, pages } = await params
  type SearchParams = { variant?: string; _t?: string; theme_editor?: string }
  const search = searchParams != null
    ? await searchParams.catch((): SearchParams => ({}))
    : {} as SearchParams

  // Theme editor sends ?_t=<timestamp> -  bypass all caches for fresh theme data
  if (search._t) noStore()

  const isEditorMode = search.theme_editor === '1'

  const path = pages?.length ? `/${pages.join('/')}` : '/'
  // Theme is resolved per shop on the backend, so different shops can share
  // a template (e.g. "nike") but have their own customized versions.
  let pageConfig: Awaited<ReturnType<typeof getPageForPath>>
  try {
    pageConfig = await getPageForPath(shop_id, path)
  } catch (err) {
    if (process.env.NODE_ENV === 'development') {
      console.error('[ShopPage] getPageForPath threw', { shop_id, path, error: err })
    }
    throw err
  }
  if (!pageConfig) {
    if (process.env.NODE_ENV === 'development') {
      console.warn('[ShopPage] No page for path → notFound()', { shop_id, path })
    }
    notFound()
  }

  const { filename, data: dataKeys, params: routeParams } = pageConfig

  const { t } = await getTranslations(shop_id, locale)
  const scope: Record<string, unknown> = {
    shopId: shop_id,
    locale,
    t,
    footerCopyright: t('footer.copyright').replace('{year}', String(new Date().getFullYear())),
    cartLinkLabel: t('cart.link'),
    cartCountLabel: t('cart.totalItems'),
    productsLinkLabel: t('shop.products')
  }

  if (dataKeys.includes('shop')) {
    const shop = await getShopCached(shop_id)()
    if (!shop) notFound()
    scope.shop = shop
  }

  if (dataKeys.includes('products')) {
    scope.products = await listProductsWithImagesCached(shop_id)()
  }

  if (dataKeys.includes('product')) {
    const productId = routeParams.id
    if (!productId) notFound()
    // Backend returns a mock product when productId is "no-product" and the shop has no products
    const product = await getProductCached(shop_id, productId)()
    if (!product) notFound()

    const resolved = await resolveProductScope(
      product,
      search.variant ?? null,
      shop_id,
      locale
    )
    scope.product = resolved.product
    scope.selectedVariant = resolved.selectedVariant
    scope.selectedVariantId = resolved.selectedVariantId
    // Base URL = current page path (including /v2, etc.) so variant links don't reset the version.
    scope.productBaseUrl = `/${shop_id}/${locale}${path.startsWith('/') ? path : `/${path}`}`
  }

  if (process.env.NODE_ENV === 'development') {
    const scopeKeys = Object.keys(scope)
    const missing = dataKeys.filter(k => !(k in scope) || scope[k] === undefined)
    if (missing.length > 0) {
      console.warn('[ShopPage] Scope missing data declared in frontmatter', {
        path,
        filename,
        dataKeys,
        scopeKeys,
        missing,
        hint: 'Add these keys to frontmatter data: [..., ' + missing.join(', ') + '] and ensure page.tsx loads them into scope.',
      })
    } else {
      console.debug('[ShopPage] Scope ready', { path, filename, dataKeys, scopeKeys })
    }
  }

  let mdxSource: string
  try {
    mdxSource = await getMdxBody(shop_id, filename)
  } catch (err) {
    if (process.env.NODE_ENV === 'development') {
      console.error('[ShopPage] getMdxBody failed', { shop_id, path, filename, error: err })
    }
    throw err
  }

  const components = await buildMdxComponents(scope, shop_id, isEditorMode, path)

  // Dev: ensure MDX variables exist in scope; otherwise you'll get "X is not defined" -  provide a quick hint on how to fix it.
  if (process.env.NODE_ENV === 'development') {
    const lines = mdxSource.split(/\r?\n/)
    const snippet = lines.slice(0, 30).map((l, i) => `${(i + 1).toString().padStart(2)} | ${l}`).join('\n')
    const bodyUses = (key: string) => new RegExp(`\\b${key}\\b`).test(mdxSource)
    const usedButMissing = (['shop', 'products', 'product'] as const).filter(
      key => bodyUses(key) && (!dataKeys.includes(key) || scope[key] === undefined)
    )
    if (usedButMissing.length > 0) {
      console.warn('[ShopPage] MDX uses variables not in scope → will throw "X is not defined"', {
        path,
        filename,
        dataKeys,
        usedButMissing,
        hint: `Add to page frontmatter: data: [${['shop', ...usedButMissing].join(', ')}]`,
        whereInMdx: usedButMissing.flatMap(key =>
          lines
            .map((line, i) => (new RegExp(`\\b${key}\\b`).test(line) ? { line: i + 1, variable: key, content: line.trim().slice(0, 70) } : null))
            .filter(Boolean)
        ),
        mdxSnippet: snippet,
      })
    }
    console.debug('[ShopPage] MDX render', { path, filename, dataKeys, scopeKeys: Object.keys(scope), mdxLineCount: lines.length })
  }

  return (
    <>
      {isEditorMode && <EditorBridge />}
      <MDXRemote
        source={mdxSource}
        components={components}
        options={{ scope }}
      />
      {isEditorMode && <ThemePreviewMounted />}
    </>
  )
}
