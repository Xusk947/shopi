'use client'

import { useState, useTransition } from 'react'
import type { shops } from '@/lib/client'
import { resetShopToTheme } from '../actions'
import { toast } from 'sonner'
import { cn } from '@/lib/utils'

type Props = {
  shopId: string
  currentThemeName: string
  themesList: shops.ThemeRecord[]
  onDone?: () => void
}

export function ThemeImporter ({ shopId, currentThemeName, themesList, onDone }: Props) {
  const [pending, startTransition] = useTransition()
  const [confirmName, setConfirmName] = useState<string | null>(null)

  if (themesList.length === 0) return null

  function handleImport (themeName: string) {
    startTransition(async () => {
      const res = await resetShopToTheme(shopId, currentThemeName, themeName)
      if ('error' in res) {
        toast.error(res.error)
      } else {
        toast.success(`Imported "${themeName}" -  reloading…`)
        setConfirmName(null)
        // Full page reload: theme pages/components changed, sidebar + preview both need fresh data
        setTimeout(() => window.location.reload(), 800)
      }
    })
  }

  return (
    <div className="space-y-2">
      <p className="text-[10px] text-muted-foreground uppercase tracking-wider">Templates</p>

      <div className="space-y-1.5">
        {themesList.map(theme => (
          <div
            key={theme.name}
            className={cn(
              'flex items-center justify-between rounded-md border border-border px-3 py-2 text-sm',
              theme.name === currentThemeName && 'bg-muted'
            )}
          >
            <span className="font-medium capitalize">{theme.name}</span>

            {confirmName === theme.name ? (
              <div className="flex items-center gap-1.5">
                <span className="text-[11px] text-muted-foreground">Reset all?</span>
                <button
                  type="button"
                  disabled={pending}
                  onClick={() => handleImport(theme.name)}
                  className="text-[11px] text-destructive font-medium hover:underline disabled:opacity-50"
                >
                  {pending ? 'Importing…' : 'Yes'}
                </button>
                <button
                  type="button"
                  onClick={() => setConfirmName(null)}
                  className="text-[11px] text-muted-foreground hover:underline"
                >
                  No
                </button>
              </div>
            ) : (
              <button
                type="button"
                onClick={() => setConfirmName(theme.name)}
                className="text-[11px] text-primary hover:underline"
              >
                Import
              </button>
            )}
          </div>
        ))}
      </div>

      <p className="text-[10px] text-muted-foreground leading-snug">
        Overwrites all pages, components and colors with the template defaults.
      </p>
    </div>
  )
}
