'use client'

import React from 'react'

/**
 * Client boundary for SDUI/MDX.
 * Wrap content in <ClientBoundary> when the subtree needs client state, events,
 * or hooks. Without it, MDX rendered from a server page stays server by default.
 * To keep a fragment server-only, don't wrap it in ClientBoundary and don't use
 * client-only primitives (e.g. ProductCardProvider) inside it.
 */
export function ClientBoundary ({ children }: { children: React.ReactNode }) {
  return <>{children}</>
}
