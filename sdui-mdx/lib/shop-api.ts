import { unstable_cache } from 'next/cache'
import Client, { Local } from '@/lib/client'
import type { shops, products } from '@/lib/client'

const baseURL = (typeof process !== 'undefined' && process.env.ENCORE_API_URL) || Local
const api = new Client(baseURL)

const CACHE_REVALIDATE = 60

/** Paths for mock product images (theme editor when shop has no products). Put 1.jpg, 2.jpg in public/mock-product-images/. */
export const MOCK_PRODUCT_IMAGE_PATHS = ['/mock-product-images/1.jpg', '/mock-product-images/2.jpg'] as const

export async function getShop (shopId: string): Promise<shops.Shop | null> {
  try {
    return await api.shops.GetShop(shopId)
  } catch {
    return null
  }
}

export async function listProducts (shopId: string): Promise<{ products: products.Product[]; total: number }> {
  try {
    const res = await api.products.ListShopProducts(shopId)
    return { products: res.products ?? [], total: res.total ?? 0 }
  } catch {
    return { products: [], total: 0 }
  }
}

const LISTING_IMAGE_SIZE = 480

async function fetchImageUrlsForListing (mediaIds: string[]): Promise<string[]> {
  const urls = await Promise.all(
    mediaIds.map(async (id) => {
      try {
        const r = await api.media.GetImageURL(id, {
          Width: LISTING_IMAGE_SIZE,
          Height: LISTING_IMAGE_SIZE,
          Fit: 'cover'
        })
        return r?.url ?? null
      } catch {
        return null
      }
    })
  )
  return urls.filter((u): u is string => u != null)
}

export type ProductWithListingImages = products.Product & {
  imageUrl: string | null
  imageUrls: string[]
  variantImageUrls: Record<string, string[]>
}

export async function enrichProductsWithImageUrls (
  items: products.Product[]
): Promise<ProductWithListingImages[]> {
  const enriched = await Promise.all(
    items.map(async (p) => {
      const productImageUrls = await fetchImageUrlsForListing(p.image_ids ?? [])
      const variantImageUrls: Record<string, string[]> = {}
      for (const v of p.variants ?? []) {
        if (v.image_ids?.length) {
          variantImageUrls[v.id] = await fetchImageUrlsForListing(v.image_ids)
        } else if (productImageUrls.length) {
          variantImageUrls[v.id] = [...productImageUrls]
        }
      }
      const imageUrls = productImageUrls.length
        ? productImageUrls
        : (p.variants?.[0] && variantImageUrls[p.variants[0].id]?.length
            ? variantImageUrls[p.variants[0].id]
            : [])
      const imageUrl = imageUrls[0] ?? null
      return {
        ...p,
        imageUrl,
        imageUrls,
        variantImageUrls
      }
    })
  )
  return enriched
}

export async function getProduct (shopId: string, productId: string): Promise<products.Product | null> {
  try {
    return await api.products.GetShopProduct(shopId, productId)
  } catch {
    return null
  }
}

export const getShopCached = (shopId: string) =>
  unstable_cache(() => getShop(shopId), ['sdui-shop', shopId], { revalidate: CACHE_REVALIDATE })

export const listProductsWithImagesCached = (shopId: string) =>
  unstable_cache(
    async () => {
      const listRes = await listProducts(shopId)
      return enrichProductsWithImageUrls(listRes.products)
    },
    ['sdui-products-images-v2', shopId],
    { revalidate: CACHE_REVALIDATE }
  )

export const getProductCached = (shopId: string, productId: string) =>
  unstable_cache(() => getProduct(shopId, productId), ['sdui-product', shopId, productId], { revalidate: CACHE_REVALIDATE })

export type ProductScope = {
  product: products.Product & { imageUrl: string | null; imageUrls: string[] }
  selectedVariant: products.ProductVariant | null
  selectedVariantId: string | null
  productBaseUrl: string
}

const IMAGE_SIZE = 800

async function fetchImageUrls (mediaIds: string[]): Promise<string[]> {
  const urls = await Promise.all(
    mediaIds.map(async (id) => {
      try {
        const r = await api.media.GetImageURL(id, { Width: IMAGE_SIZE, Height: IMAGE_SIZE, Fit: 'cover' })
        return r?.url ?? null
      } catch {
        return null
      }
    })
  )
  return urls.filter((u): u is string => u != null)
}

export async function resolveProductScope (
  product: products.Product,
  variantIdFromUrl: string | null,
  shopId: string,
  locale: string
): Promise<ProductScope> {
  const variants = product.variants ?? []
  let selectedVariant: products.ProductVariant | null =
    variants.find((v: products.ProductVariant) => v.id === variantIdFromUrl) ?? variants[0] ?? null
  const priceNum = selectedVariant?.price != null ? Number(selectedVariant.price) : 0
  if (selectedVariant && priceNum <= 0 && variants.length > 0) {
    const withPrice = variants.find((v: products.ProductVariant) => v.price != null && Number(v.price) > 0)
    if (withPrice) selectedVariant = withPrice
  }

  // Images for the selected variant (each variant, e.g. color, can have its own set of images).
  // For the mock product without image_ids, use images from public/mock-product-images/.
  const isMockProduct = product.id === 'no-product'
  const hasNoImages = !product.image_ids?.length && !selectedVariant?.image_ids?.length
  const imageUrls: string[] = isMockProduct && hasNoImages
    ? [...MOCK_PRODUCT_IMAGE_PATHS]
    : await fetchImageUrls(
        selectedVariant?.image_ids?.length ? selectedVariant.image_ids : product.image_ids ?? []
      )
  const imageUrl = imageUrls[0] ?? null

  const productBaseUrl = `/${shopId}/${locale}/products/${product.id}`

  return {
    product: { ...product, imageUrl, imageUrls },
    selectedVariant,
    selectedVariantId: selectedVariant?.id ?? null,
    productBaseUrl
  }
}
