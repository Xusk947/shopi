import { NextResponse } from 'next/server'
import type { NextRequest } from 'next/server'

const DEFAULT_LOCALE = 'en'

export function middleware (request: NextRequest) {
  const { pathname } = request.nextUrl
  // Match /[shop_id] (single segment, no locale) -> redirect to /[shop_id]/en
  const segments = pathname.split('/').filter(Boolean)
  if (segments.length === 1) {
    const shopId = segments[0]
    if (shopId && shopId !== 'en' && !pathname.startsWith('/_next') && !pathname.startsWith('/favicon')) {
      const url = request.nextUrl.clone()
      url.pathname = `/${shopId}/${DEFAULT_LOCALE}`
      return NextResponse.redirect(url)
    }
  }
  return NextResponse.next()
}

export const config = {
  matcher: ['/((?!_next|favicon|api).*)']
}
