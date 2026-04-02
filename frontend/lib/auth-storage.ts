import type { auth } from "@/lib/client"
import { AUTH_COOKIE_NAME, AUTH_COOKIE_MAX_AGE_DAYS } from "@/lib/auth-constants"

export type Session = {
  user: auth.User
  session: { token: string }
}

export const SESSION_KEY = "encore_session"

export function getStoredSession(): Session | null {
  if (typeof window === "undefined") return null
  const stored = localStorage.getItem(SESSION_KEY)
  return stored ? JSON.parse(stored) : null
}

export function setAuthCookie(token: string) {
  if (typeof document === "undefined") return
  const maxAge = AUTH_COOKIE_MAX_AGE_DAYS * 24 * 60 * 60
  document.cookie = `${AUTH_COOKIE_NAME}=${encodeURIComponent(token)}; path=/; max-age=${maxAge}; samesite=lax`
}

export function clearAuthCookie() {
  if (typeof document === "undefined") return
  document.cookie = `${AUTH_COOKIE_NAME}=; path=/; max-age=0`
}

export function setStoredSession(session: Session | null) {
  if (typeof window === "undefined") return
  if (session) {
    localStorage.setItem(SESSION_KEY, JSON.stringify(session))
    setAuthCookie(session.session.token)
  } else {
    localStorage.removeItem(SESSION_KEY)
    clearAuthCookie()
  }
}
