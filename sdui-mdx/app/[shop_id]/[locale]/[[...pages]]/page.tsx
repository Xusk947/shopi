import { notFound } from 'next/navigation'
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

export const revalidate = 60

type Props = {
  params: Promise<{ shop_id: string; locale: string; pages?: string[] }>
  searchParams?: Promise<{ variant?: string }>
}

export default async function ShopPage ({ params, searchParams }: Props) {
  const { shop_id, locale, pages } = await params
  const search = searchParams != null
    ? await searchParams.catch((): { variant?: string } => ({}))
    : {} as { variant?: string }

  const path = pages?.length ? `/${pages.join('/')}` : '/'
  const pageConfig = await getPageForPath(path)
  if (!pageConfig) notFound()

  const { filename, data: dataKeys, params: routeParams } = pageConfig

  const { t } = await getTranslations(locale)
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
    const productId = routeParams.id
    if (!productId) notFound()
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

  const mdxSource = await getMdxBody(filename)
  const components = await buildMdxComponents(scope)

  return (
    <MDXRemote
      source={mdxSource}
      components={components}
      options={{ scope }}
    />
  )
}
