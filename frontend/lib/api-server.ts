'use server'

import Client, { isAPIError } from '@/lib/client'
import { getApiBaseUrl } from '@/lib/api-base-url'
import { getClient } from '@/lib/auth-server'

/**
 * Single server action: runs any Encore API method on the server (cookie auth).
 * Used by the typed api proxy so all GET/POST/etc go server-side without per-method boilerplate.
 */
export async function callApi(
  service: string,
  method: string,
  args: unknown[] = []
): Promise<unknown> {
  const isPublicAuth =
    service === 'auth' && (method === 'Login' || method === 'Register')

  const client: Client | null = isPublicAuth
    ? new Client(getApiBaseUrl())
    : await getClient()

  if (!client) {
    throw new Error('Unauthorized')
  }

  const svc = (client as unknown as Record<string, unknown>)[service] as Record<
    string,
    (...a: unknown[]) => Promise<unknown>
  >
  if (!svc || typeof svc[method] !== 'function') {
    throw new Error(`Unknown API: ${service}.${method}`)
  }

  try {
    return await svc[method](...args)
  } catch (err) {
    // Encore 401 (session expired / unauthenticated) → plain Error so Next.js doesn't 500
    if (isAPIError(err) && err.status === 401) {
      throw new Error('Unauthorized')
    }
    throw err
  }
}
