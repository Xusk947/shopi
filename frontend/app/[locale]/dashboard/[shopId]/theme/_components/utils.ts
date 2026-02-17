const DATA_RE = /^data:\s*\[([^\]]*)\]\s*$/m

export function parseDataFromFrontmatter (mdxBody: string): string[] {
  const match = (mdxBody ?? '').match(DATA_RE)
  if (!match) return []
  return match[1].split(',').map(s => s.trim()).filter(Boolean)
}

/** Replaces :id and [id] in route with productId (or placeholder). */
function replaceIdParam (route: string, productId: string): string {
  return route
    .replace(/:id/g, productId)
    .replace(/\[id\]/g, productId)
}

export function resolvePreviewPath (
  route: string,
  mdxBody: string,
  firstProductId: string | null
): string {
  const data = parseDataFromFrontmatter(mdxBody)
  const needsProduct = data.includes('product')
  const hasIdParam = route.includes(':id') || route.includes('[id]')
  if (needsProduct && hasIdParam) {
    return replaceIdParam(route, firstProductId ?? 'no-product')
  }
  // Fallback: route shape looks like product detail but frontmatter wasn't parsed
  if (hasIdParam && (route.includes('product') || route.includes('products'))) {
    return replaceIdParam(route, firstProductId ?? 'no-product')
  }
  return route === '/' ? '/' : route
}

export const STOREFRONT_URL = process.env.NEXT_PUBLIC_STOREFRONT_URL ?? 'http://localhost:3001'
