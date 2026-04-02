"use client"

import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react"
import { api } from "@/lib/api"
import {
  getStoredSession,
  setAuthCookie,
  setStoredSession,
  type Session,
} from "@/lib/auth-storage"

const SessionContext = createContext<{
  data: Session | null
  isPending: boolean
} | null>(null)

const sessionSetterRef = { current: null as ((s: Session | null) => void) | null }

/** Used by auth-client signIn/signUp to update context after login without extra Me() call */
export function getSessionSetterRef() {
  return sessionSetterRef
}

export function SessionProvider({ children }: { children: ReactNode }) {
  const [data, setData] = useState<Session | null>(null)
  const [isPending, setIsPending] = useState(true)
  const didRun = useRef(false)

  useEffect(() => {
    if (didRun.current) return
    didRun.current = true
    sessionSetterRef.current = (s) => {
      setData(s)
      setIsPending(false)
    }

    const stored = getStoredSession()
    if (stored) {
      api.auth
        .Me()
        .then((user) => {
          const session: Session = { user, session: stored.session }
          setAuthCookie(stored.session.token)
          setData(session)
          setIsPending(false)
        })
        .catch(() => {
          setStoredSession(null)
          setData(null)
          setIsPending(false)
        })
    } else {
      queueMicrotask(() => setIsPending(false))
    }

    return () => {
      sessionSetterRef.current = null
    }
  }, [])

  return (
    <SessionContext.Provider value={{ data, isPending }}>
      {children}
    </SessionContext.Provider>
  )
}

export function useSession() {
  const ctx = useContext(SessionContext)
  if (!ctx) throw new Error("useSession must be used within SessionProvider")
  return ctx
}
