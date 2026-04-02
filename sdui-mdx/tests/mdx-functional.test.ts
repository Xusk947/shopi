import { describe, it, expect } from 'vitest'
import { parseFrontmatter, matchRoute, normalizeRoute, routeSegmentCount } from '../lib/mdx-pages'

describe('MDX Pages - Functional Tests', () => {

  describe('TestName: parseFrontmatter', () => {
    it('STATUS: PASS | DESC: Should parse valid frontmatter with route and data', () => {
      const input = `---\nroute: /products/:id\ndata: [shop, product]\n---`
      const result = parseFrontmatter(input)
      expect(result).not.toBeNull()
      expect(result?.route).toBe('/products/:id')
      expect(result?.data).toEqual(['shop', 'product'])
    })

    it('STATUS: PASS | DESC: Should parse frontmatter with route only', () => {
      const input = `---\nroute: /cart\n---`
      const result = parseFrontmatter(input)
      expect(result).not.toBeNull()
      expect(result?.route).toBe('/cart')
      expect(result?.data).toEqual([])
    })

    it('STATUS: PASS | DESC: Should parse frontmatter with multiple data items', () => {
      const input = `---\nroute: /products\ndata: [shop, products, categories]\n---`
      const result = parseFrontmatter(input)
      expect(result).not.toBeNull()
      expect(result?.data).toEqual(['shop', 'products', 'categories'])
    })

    it('STATUS: FAIL | DESC: Should return null for invalid frontmatter', () => {
      const input = `not valid frontmatter`
      const result = parseFrontmatter(input)
      expect(result).toBeNull()
    })

    it('STATUS: FAIL | DESC: Should return null for missing route', () => {
      const input = `---\ndata: [shop]\n---`
      const result = parseFrontmatter(input)
      expect(result).toBeNull()
    })
  })

  describe('TestName: matchRoute', () => {
    it('STATUS: PASS | DESC: Should match exact route', () => {
      const result = matchRoute('/products', '/products')
      expect(result).toEqual({})
    })

    it('STATUS: PASS | DESC: Should match root route', () => {
      const result = matchRoute('/', '/')
      expect(result).toEqual({})
    })

    it('STATUS: PASS | DESC: Should match route with single param', () => {
      const result = matchRoute('/products/123', '/products/:id')
      expect(result).toEqual({ id: '123' })
    })

    it('STATUS: PASS | DESC: Should match route with multiple params', () => {
      const result = matchRoute('/products/abc/variant/xyz', '/products/:id/variant/:vid')
      expect(result).toEqual({ id: 'abc', vid: 'xyz' })
    })

    it('STATUS: PASS | DESC: Should match nested params', () => {
      const result = matchRoute('/shop/myshop/product/456', '/shop/:shopId/product/:id')
      expect(result).toEqual({ shopId: 'myshop', id: '456' })
    })

    it('STATUS: FAIL | DESC: Should not match route with wrong segments', () => {
      const result = matchRoute('/products/123', '/products')
      expect(result).toBeNull()
    })

    it('STATUS: FAIL | DESC: Should not match route with different param values', () => {
      const result = matchRoute('/products/123', '/products/456')
      expect(result).toBeNull()
    })
  })

  describe('TestName: normalizeRoute', () => {
    it('STATUS: PASS | DESC: Should add leading slash', () => {
      expect(normalizeRoute('products')).toBe('/products')
    })

    it('STATUS: PASS | DESC: Should keep existing leading slash', () => {
      expect(normalizeRoute('/products')).toBe('/products')
    })

    it('STATUS: PASS | DESC: Should return / for empty string', () => {
      expect(normalizeRoute('')).toBe('/')
    })

    it('STATUS: PASS | DESC: Should trim whitespace', () => {
      expect(normalizeRoute('  /products  ')).toBe('/products')
    })

    it('STATUS: PASS | DESC: Should handle single slash', () => {
      expect(normalizeRoute('/')).toBe('/')
    })
  })

  describe('TestName: routeSegmentCount', () => {
    it('STATUS: PASS | DESC: Should return 0 for root', () => {
      expect(routeSegmentCount('/')).toBe(0)
    })

    it('STATUS: PASS | DESC: Should return 1 for single segment', () => {
      expect(routeSegmentCount('/products')).toBe(1)
    })

    it('STATUS: PASS | DESC: Should return 2 for two segments', () => {
      expect(routeSegmentCount('/products/123')).toBe(2)
    })

    it('STATUS: PASS | DESC: Should return 4 for four segments', () => {
      expect(routeSegmentCount('/shop/abc/product/456')).toBe(4)
    })

    it('STATUS: PASS | DESC: Should handle params correctly', () => {
      expect(routeSegmentCount('/products/:id/variant/:vid')).toBe(4)
    })
  })

  describe('TestName: Frontmatter Edge Cases', () => {
    it('STATUS: PASS | DESC: Should handle route with quotes', () => {
      const input = `---\nroute: "/products/:id"\ndata: [shop, product]\n---`
      const result = parseFrontmatter(input)
      expect(result?.route).toBe('/products/:id')
    })

    it('STATUS: PASS | DESC: Should handle Windows line endings', () => {
      const input = `---\r\nroute: /cart\r\ndata: [shop]\r\n---`
      const result = parseFrontmatter(input)
      expect(result?.route).toBe('/cart')
    })

    it('STATUS: PASS | DESC: Should handle empty data array', () => {
      const input = `---\nroute: /about\ndata: []\n---`
      const result = parseFrontmatter(input)
      expect(result?.data).toEqual([])
    })

    it('STATUS: PASS | DESC: Should handle data with spaces', () => {
      const input = `---\nroute: /test\ndata: [ shop , product ]\n---`
      const result = parseFrontmatter(input)
      expect(result?.data).toEqual(['shop', 'product'])
    })
  })
})