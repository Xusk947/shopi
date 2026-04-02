import { Local } from '@/lib/client'

/** Base URL for Encore API: API_URL (server) or NEXT_PUBLIC_API_URL (browser) or Local. Used in Docker (app:8080) and local (localhost:4000/8080). */
export function getApiBaseUrl (): string {
  if (typeof process !== 'undefined' && process.env.API_URL) return process.env.API_URL
  if (typeof process !== 'undefined' && process.env.NEXT_PUBLIC_API_URL) return process.env.NEXT_PUBLIC_API_URL
  return Local
}
