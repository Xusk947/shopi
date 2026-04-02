"use client"

import { api } from "@/lib/api"
import {
  getStoredSession,
  setStoredSession,
  clearAuthCookie,
  type Session,
} from "@/lib/auth-storage"
import { useSession, getSessionSetterRef } from "@/lib/session-context"

export const authClient = {
  useSession,

  signUp: {
    email: async (params: { email: string; password: string; name?: string }) => {
      try {
        const response = await api.auth.Register({
          email: params.email,
          password: params.password,
        })
        const session: Session = {
          user: response.user,
          session: { token: response.token },
        }
        setStoredSession(session)
        getSessionSetterRef().current?.(session)
        return { data: response, error: null }
      } catch (error: unknown) {
        return { data: null, error }
      }
    },
  },

  signIn: {
    email: async (params: { email: string; password: string }) => {
      try {
        const response = await api.auth.Login({
          email: params.email,
          password: params.password,
        })
        const session: Session = {
          user: response.user,
          session: { token: response.token },
        }
        setStoredSession(session)
        getSessionSetterRef().current?.(session)
        return { data: response, error: null }
      } catch (error: unknown) {
        return { data: null, error }
      }
    },
  },

  signOut: async () => {
    const session = getStoredSession()
    if (session) {
      try {
        await api.auth.Logout()
      } catch (error) {
        console.error("Logout error:", error)
      }
    }
    clearAuthCookie()
    setStoredSession(null)
    getSessionSetterRef().current?.(null)
    if (typeof window !== "undefined") {
      window.location.href = "/"
    }
  },
}
