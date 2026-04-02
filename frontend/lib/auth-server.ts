import { cookies } from 'next/headers'
import Client from '@/lib/client'
import { getApiBaseUrl } from '@/lib/api-base-url'
import { AUTH_COOKIE_NAME } from '@/lib/auth-constants'

/**
 * Server-only auth: read Encore token from cookie (set by auth-client on login/session restore).
 * Use in Server Components and Server Actions.
 */
export async function getAuth (): Promise<{ token: string } | null> {
  const store = await cookies()
  const token = store.get(AUTH_COOKIE_NAME)?.value
  if (!token) return null
  return { token }
}

/**
 * Returns Encore API client with auth from cookie, or null if not authenticated.
 */
export async function getClient (): Promise<Client | null> {
  const auth = await getAuth()
  if (!auth) return null
  return new Client(getApiBaseUrl(), { auth: auth.token })
}
