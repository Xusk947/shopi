'use client'

import { useEffect } from 'react'

/**
 * When the theme preview page renders successfully, tell the parent so it can clear
 * any previously stored render error (so the AI doesn't keep seeing an old error).
 */
export function ThemePreviewMounted () {
  useEffect(() => {
    if (typeof window !== 'undefined' && window.parent !== window) {
      window.parent.postMessage({ type: 'theme-render-ok' }, '*')
    }
  }, [])
  return null
}
