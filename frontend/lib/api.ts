import type Client from '@/lib/client'
import { callApi } from '@/lib/api-server'

/**
 * Typed API proxy: same interface as the generated Client, but every method
 * runs via the callApi server action so requests go server-side (no client XHR to Encore).
 * Use this instead of `new Client(Local, { auth: ... })` in app code.
 */
function createApi(): Client {
  return new Proxy({} as Client, {
    get(_, service: string) {
      return new Proxy(
        {},
        {
          get(_, method: string) {
            return (...args: unknown[]) =>
              callApi(service, method, args) as Promise<unknown>
          },
        }
      )
    },
  })
}

export const api = createApi()
