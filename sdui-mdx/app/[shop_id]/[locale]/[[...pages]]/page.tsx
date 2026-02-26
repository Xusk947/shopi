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

  // Theme editor sends ?_t=<timestamp> — bypass all caches for fresh theme data
  if (search._t) noStore()

  const isEditorMode = search.theme_editor === '1'

  const path = pages?.length ? `/${pages.join('/')}` : '/'
  // Theme is resolved per shop on the backend, so different shops can share
  // a template (e.g. "nike") but have their own customized versions.
  const pageConfig = await getPageForPath(shop_id, path)
  if (!pageConfig) notFound()

  const { filename, data: dataKeys, params: routeParams } = pageConfig

  const { t } = await getTranslations(shop_id, locale)
  const scope: Record<string, unknown> = {
    shopId: shop_id,
    locale,
    t,
    footerCopyright: t('footer.copyright').replace('{year}', String(new Date().getFullYear()))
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
    let productId = routeParams.id
    if (!productId) notFound()
    // Theme editor may send "no-product" when shop has no products; use first active product
    if (productId === 'no-product' && isEditorMode) {
      const list = await listProductsWithImagesCached(shop_id)()
      const firstId = list[0]?.id
      if (!firstId) notFound()
      productId = firstId
    }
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
    // Базовый URL = текущий путь страницы (с /v2 и т.д.), чтобы ссылки вариантов не сбрасывали версию
    scope.productBaseUrl = `/${shop_id}/${locale}${path.startsWith('/') ? path : `/${path}`}`
  }

  const mdxSource = await getMdxBody(shop_id, filename)
  const components = await buildMdxComponents(scope, shop_id, isEditorMode, path)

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
