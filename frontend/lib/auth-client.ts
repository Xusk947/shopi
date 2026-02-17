"use client"

import { useState, useEffect } from "react"
import Client, { Local } from "@/lib/client"
import type { auth } from "@/lib/client"
import { AUTH_COOKIE_NAME, AUTH_COOKIE_MAX_AGE_DAYS } from "@/lib/auth-constants"

const encoreClient = new Client(Local)

type Session = {
  user: auth.User
  session: {
    token: string
  }
}

const SESSION_KEY = "encore_session"

function getStoredSession(): Session | null {
  if (typeof window === "undefined") return null
  const stored = localStorage.getItem(SESSION_KEY)
  return stored ? JSON.parse(stored) : null
}

function setAuthCookie(token: string) {
  if (typeof document === "undefined") return
  const maxAge = AUTH_COOKIE_MAX_AGE_DAYS * 24 * 60 * 60
  document.cookie = `${AUTH_COOKIE_NAME}=${encodeURIComponent(token)}; path=/; max-age=${maxAge}; samesite=lax`
}

function clearAuthCookie() {
  if (typeof document === "undefined") return
  document.cookie = `${AUTH_COOKIE_NAME}=; path=/; max-age=0`
}

function setStoredSession(session: Session | null) {
  if (typeof window === "undefined") return
  if (session) {
    localStorage.setItem(SESSION_KEY, JSON.stringify(session))
    setAuthCookie(session.session.token)
  } else {
    localStorage.removeItem(SESSION_KEY)
    clearAuthCookie()
  }
}

export const authClient = {
  useSession: () => {
    const [session, setSession] = useState<Session | null>(null)
    const [isPending, setIsPending] = useState(true)

    useEffect(() => {
      const stored = getStoredSession()
      if (stored) {
        const client = new Client(Local, { auth: stored.session.token })
        client.auth.Me()
          .then(user => {
            setSession({ user, session: stored.session })
            setAuthCookie(stored.session.token)
            setIsPending(false)
          })
          .catch(() => {
            setStoredSession(null)
            setSession(null)
            setIsPending(false)
          })
      } else {
        setIsPending(false)
      }
    }, [])

    return { data: session, isPending }
  },

  signUp: {
    email: async (params: { email: string; password: string; name?: string }) => {
      try {
        const response = await encoreClient.auth.Register({
          email: params.email,
          password: params.password,
        })
        const session: Session = {
          user: response.user,
          session: { token: response.token },
        }
        setStoredSession(session)
        return { data: response, error: null }
      } catch (error: any) {
        return { data: null, error }
      }
    },
  },

  signIn: {
    email: async (params: { email: string; password: string }) => {
      try {
        const response = await encoreClient.auth.Login({
          email: params.email,
          password: params.password,
        })
        const session: Session = {
          user: response.user,
          session: { token: response.token },
        }
        setStoredSession(session)
        return { data: response, error: null }
      } catch (error: any) {
        return { data: null, error }
      }
    },
  },

  signOut: async () => {
    const session = getStoredSession()
    if (session) {
      try {
        const client = new Client(Local, { auth: session.session.token })
        await client.auth.Logout()
      } catch (error) {
        console.error("Logout error:", error)
      }
    }
    clearAuthCookie()
    setStoredSession(null)
    if (typeof window !== "undefined") {
      window.location.href = "/"
    }
  },
}
