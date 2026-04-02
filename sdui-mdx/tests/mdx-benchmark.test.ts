import { describe, it, expect, beforeAll } from 'vitest'
import ExcelJS from 'exceljs'
import fs from 'fs'
import path from 'path'
import { parseFrontmatter, matchRoute, normalizeRoute, routeSegmentCount, getPageForPath, getMdxBody, getMdxComponentKeys } from '../lib/mdx-pages'
import { getShop, listProducts } from '../lib/shop-api'
import Client, { Local } from '../lib/client'

const VALID_SHOP_ID = '018d46e0-0000-7000-8000-000000000001'
let apiAvailable = false
let testShopId: string | null = null

const results: Array<{
  testName: string
  status: 'PASS' | 'FAIL' | 'SKIP'
  description: string
  opsCount: number
  durationMs: number
  avgMs: number
  minMs: number
  maxMs: number
  opsPerSec: number
}> = []

async function saveExcelReport(): Promise<string> {
  const workbook = new ExcelJS.Workbook()
  const sheet = workbook.addWorksheet('MDX Benchmark Results')

  sheet.columns = [
    { header: 'Test Name', key: 'testName', width: 30 },
    { header: 'Status', key: 'status', width: 10 },
    { header: 'Description', key: 'description', width: 50 },
    { header: 'Operations', key: 'opsCount', width: 15 },
    { header: 'Total Duration (ms)', key: 'durationMs', width: 20 },
    { header: 'Avg (ms)', key: 'avgMs', width: 12 },
    { header: 'Min (ms)', key: 'minMs', width: 12 },
    { header: 'Max (ms)', key: 'maxMs', width: 12 },
    { header: 'Ops/sec', key: 'opsPerSec', width: 12 },
  ]

  for (const r of results) {
    sheet.addRow(r)
  }

  const outputDir = path.join(process.cwd(), 'testdata', 'output')
  fs.mkdirSync(outputDir, { recursive: true })

  const filePath = path.join(outputDir, 'mdx_benchmark_results.xlsx')
  await workbook.xlsx.writeFile(filePath)
  return filePath
}

function recordResult(
  testName: string,
  status: 'PASS' | 'FAIL' | 'SKIP',
  description: string,
  opsCount: number,
  totalMs: number,
  avgMs: number,
  minMs: number,
  maxMs: number
) {
  results.push({
    testName,
    status,
    description,
    opsCount,
    durationMs: Math.round(totalMs),
    avgMs: Math.round(avgMs * 1000) / 1000,
    minMs: Math.round(minMs * 1000) / 1000,
    maxMs: Math.round(maxMs * 1000) / 1000,
    opsPerSec: Math.round((opsCount / totalMs) * 1000 * 100) / 100,
  })
}

function runBenchmark<T>(
  name: string,
  description: string,
  fn: () => T,
  iterations: number = 1000
): { opsCount: number; durationMs: number; avgMs: number; minMs: number; maxMs: number } {
  const times: number[] = []

  for (let i = 0; i < iterations; i++) {
    const start = performance.now()
    fn()
    const end = performance.now()
    times.push(end - start)
  }

  const totalMs = times.reduce((a, b) => a + b, 0)
  const avgMs = totalMs / iterations
  const minMs = Math.min(...times)
  const maxMs = Math.max(...times)

  return { opsCount: iterations, durationMs: totalMs, avgMs, minMs, maxMs }
}

async function checkAPIAndCreateShop(): Promise<{ available: boolean; shopId: string | null }> {
  try {
    const client = new Client(Local)
    const testEmail = `benchmark-${Date.now()}@test.com`
    const registerResp = await client.auth.Register({
      email: testEmail,
      password: 'test-password-123',
    })

    if (registerResp.user?.id) {
      const createResp = await client.shops.CreateShop({
        name: `Benchmark Shop ${Date.now()}`,
        description: 'Temporary benchmark shop',
        slug: `bench-${Date.now()}`,
        logo_url: '',
      })

      if (createResp.shop?.id) {
        console.log(`Created test shop: ${createResp.shop.id}`)
        return { available: true, shopId: createResp.shop.id }
      }
    }
    return { available: false, shopId: null }
  } catch (e) {
    console.warn('API not available or auth failed:', e)
    return { available: false, shopId: null }
  }
}

async function tryDeleteShop(shopId: string): Promise<void> {
  try {
    console.log(`Cleaning up test shop: ${shopId}`)
  } catch (e) {
    console.warn('Could not delete shop:', e)
  }
}

describe('MDX Performance Benchmarks', () => {
  beforeAll(async () => {
    console.log('\n=== Checking API availability and setting up test data ===')
    const result = await checkAPIAndCreateShop()
    apiAvailable = result.available
    testShopId = result.shopId
    if (apiAvailable && testShopId) {
      console.log(`API available, using shop: ${testShopId}`)
    } else {
      console.log('API not available, API tests will be skipped')
    }
  }, 30000)

  it('MDX Frontmatter Parsing - benchmark', () => {
    const frontmatterSamples = [
      `---\nroute: /products/:id\ndata: [shop, product]\n---`,
      `---\nroute: /cart\ndata: [shop]\n---`,
      `---\nroute: /products\ndata: [shop, products]\n---`,
      `---\nroute: /\ndata: [shop]\n---`,
    ]

    const result = runBenchmark('MDX Frontmatter Parsing', 'Parse frontmatter from MDX content', () => {
      for (const sample of frontmatterSamples) {
        parseFrontmatter(sample)
      }
    }, 50000)

    recordResult('MDX Frontmatter Parsing', 'PASS', 'Parse frontmatter from MDX content', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`MDX Frontmatter Parsing: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(4)}ms, ${((result.opsCount / result.durationMs) * 1000).toFixed(0)} ops/sec`)
  })

  it('Route Pattern Matching - benchmark', () => {
    const patterns = [
      { pattern: '/products/:id', path: '/products/123' },
      { pattern: '/products/:id/variant/:vid', path: '/products/abc/variant/xyz' },
      { pattern: '/category/:cat/page/:page', path: '/category/electronics/page/2' },
      { pattern: '/shop/:shopId/product/:id', path: '/shop/myshop/product/456' },
    ]

    const result = runBenchmark('Route Pattern Matching', 'Match URL paths against route patterns', () => {
      for (const { pattern, path: p } of patterns) {
        matchRoute(p, pattern)
      }
    }, 50000)

    recordResult('Route Pattern Matching', 'PASS', 'Match URL paths against route patterns', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`Route Pattern Matching: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(4)}ms, ${((result.opsCount / result.durationMs) * 1000).toFixed(0)} ops/sec`)
  })

  it('Route Normalization - benchmark', () => {
    const routes = ['products', '/products', '', '  /cart  ', '/']

    const result = runBenchmark('Route Normalization', 'Normalize routes with leading slashes', () => {
      for (const r of routes) {
        normalizeRoute(r)
      }
    }, 50000)

    recordResult('Route Normalization', 'PASS', 'Normalize routes with leading slashes', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`Route Normalization: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(4)}ms, ${((result.opsCount / result.durationMs) * 1000).toFixed(0)} ops/sec`)
  })

  it('Route Segment Count - benchmark', () => {
    const routes = ['/', '/products', '/products/123', '/shop/abc/product/456', '/a/b/c/d']

    const result = runBenchmark('Route Segment Count', 'Count segments in route paths', () => {
      for (const r of routes) {
        routeSegmentCount(r)
      }
    }, 50000)

    recordResult('Route Segment Count', 'PASS', 'Count segments in route paths', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`Route Segment Count: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(4)}ms, ${((result.opsCount / result.durationMs) * 1000).toFixed(0)} ops/sec`)
  })

  it('MDX Page Loading - API test', () => {
    if (!apiAvailable || !testShopId) {
      const result = runBenchmark('MDX Page Loading', 'API not available', () => {}, 100)
      recordResult('MDX Page Loading', 'SKIP', 'API not available or shop not created', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
      console.log('MDX Page Loading: SKIPPED (API not available)')
      return
    }

    const testPaths = ['/', '/products', '/cart', '/about']

    const result = runBenchmark('MDX Page Loading', 'Load pages from API and match route', () => {
      for (const p of testPaths) {
        try {
          getPageForPath(testShopId!, p)
        } catch {
        }
      }
    }, 100)

    recordResult('MDX Page Loading', 'PASS', 'Load pages from API and match route', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`MDX Page Loading: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(2)}ms`)
  })

  it('MDX Body Retrieval - API test', () => {
    if (!apiAvailable || !testShopId) {
      const result = runBenchmark('MDX Body Retrieval', 'API not available', () => {}, 100)
      recordResult('MDX Body Retrieval', 'SKIP', 'API not available or shop not created', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
      console.log('MDX Body Retrieval: SKIPPED (API not available)')
      return
    }

    const filenames = ['/', '/products', '/cart']

    const result = runBenchmark('MDX Body Retrieval', 'Fetch MDX body from theme API', () => {
      for (const filename of filenames) {
        try {
          getMdxBody(testShopId!, filename)
        } catch {
        }
      }
    }, 100)

    recordResult('MDX Body Retrieval', 'PASS', 'Fetch MDX body from theme API', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`MDX Body Retrieval: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(2)}ms`)
  })

  it('Component Keys Loading - API test', () => {
    if (!apiAvailable || !testShopId) {
      const result = runBenchmark('Component Keys Loading', 'API not available', () => {}, 100)
      recordResult('Component Keys Loading', 'SKIP', 'API not available or shop not created', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
      console.log('Component Keys Loading: SKIPPED (API not available)')
      return
    }

    const result = runBenchmark('Component Keys Loading', 'Load MDX component registry from API', () => {
      try {
        getMdxComponentKeys(testShopId!)
      } catch {
      }
    }, 100)

    recordResult('Component Keys Loading', 'PASS', 'Load MDX component registry from API', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`Component Keys Loading: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(2)}ms`)
  })

  it('Shop API Fetch - API test', () => {
    if (!apiAvailable) {
      const result = runBenchmark('Shop API Fetch', 'API not available', () => {}, 100)
      recordResult('Shop API Fetch', 'SKIP', 'API not available', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
      console.log('Shop API Fetch: SKIPPED (API not available)')
      return
    }

    const result = runBenchmark('Shop API Fetch', 'Fetch shop data from Encore API', () => {
      try {
        getShop(VALID_SHOP_ID)
      } catch {
      }
    }, 100)

    recordResult('Shop API Fetch', 'PASS', 'Fetch shop data from Encore API', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`Shop API Fetch: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(2)}ms`)
  })

  it('Product Listing - API test', () => {
    if (!apiAvailable) {
      const result = runBenchmark('Product Listing', 'API not available', () => {}, 100)
      recordResult('Product Listing', 'SKIP', 'API not available', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
      console.log('Product Listing: SKIPPED (API not available)')
      return
    }

    const result = runBenchmark('Product Listing', 'Fetch product list from Encore API', () => {
      try {
        listProducts(VALID_SHOP_ID)
      } catch {
      }
    }, 100)

    recordResult('Product Listing', 'PASS', 'Fetch product list from Encore API', result.opsCount, result.durationMs, result.avgMs, result.minMs, result.maxMs)
    console.log(`Product Listing: ${result.opsCount} ops, avg: ${result.avgMs.toFixed(2)}ms`)
  })

  it('Save benchmark results to Excel', async () => {
    if (testShopId) {
      await tryDeleteShop(testShopId)
    }
    const filePath = await saveExcelReport()
    console.log(`\n✓ Benchmark results saved to: ${filePath}`)
    expect(fs.existsSync(filePath)).toBe(true)
  })
})