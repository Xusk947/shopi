const DATA_RE = /^data:\s*\[([^\]]*)\]\s*$/m

export function parseDataFromFrontmatter (mdxBody: string): string[] {
  const match = (mdxBody ?? '').match(DATA_RE)
  if (!match) return []
  return match[1].split(',').map(s => s.trim()).filter(Boolean)
}

export function resolvePreviewPath (
  route: string,
  mdxBody: string,
  firstProductId: string | null
): string {
  const data = parseDataFromFrontmatter(mdxBody)
  const needsProduct = data.includes('product')
  const hasIdParam = route.includes(':id')
  if (needsProduct && hasIdParam && firstProductId) {
    return route.replace(/:id/g, firstProductId)
  }
  if (needsProduct && hasIdParam && !firstProductId) {
    return route.replace(/:id/g, 'no-product')
  }
  return route === '/' ? '/' : route
}

export const STOREFRONT_URL = process.env.NEXT_PUBLIC_STOREFRONT_URL ?? 'http://localhost:3001'
