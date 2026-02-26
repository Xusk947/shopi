'use client'

import { useEffect } from 'react'

type Props = {
  error: Error & { digest?: string }
  reset: () => void
}

/**
 * When the storefront page throws (e.g. MDX "Expected component `X` to be defined"),
 * report the error to the parent window so the theme editor can send it to the backend
 * and the design AI can see and fix it.
 */
export default function StorefrontError ({ error, reset }: Props) {
  useEffect(() => {
    const message = error?.message ?? String(error)
    if (message && typeof window !== 'undefined' && window.parent !== window) {
      window.parent.postMessage(
        { type: 'theme-render-error', message },
        '*'
      )
    }
  }, [error])

  return (
    <div className="min-h-[200px] flex flex-col items-center justify-center p-6 bg-destructive/10 border border-destructive/30 rounded-lg">
      <p className="text-sm font-medium text-destructive mb-1">Preview error</p>
      <p className="text-xs text-muted-foreground text-center max-w-md mb-3">
        {error?.message ?? String(error)}
      </p>
      <button
        type="button"
        onClick={reset}
        className="text-xs px-3 py-1.5 rounded border border-border bg-background hover:bg-muted"
      >
        Try again
      </button>
    </div>
  )
}
