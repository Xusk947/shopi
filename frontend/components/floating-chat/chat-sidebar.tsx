'use client'

import { cn } from '@/lib/utils'
import type { StoredChat } from './types'

interface ChatSidebarProps {
  chats: StoredChat[]
  activeId: string | null
  onSelect: (id: string) => void
}

export function ChatSidebar({ chats, activeId, onSelect }: ChatSidebarProps) {
  return (
    <div className="w-56 min-w-0 shrink-0 border-r border-border flex flex-col bg-muted/20 overflow-hidden">
      <div className="p-2 text-xs font-medium text-muted-foreground uppercase tracking-wider shrink-0">
        Chats
      </div>
      <div className="flex-1 overflow-y-auto min-h-0">
        <div className="space-y-0.5 p-2 pb-3">
          {chats.map((c) => (
            <button
              key={c.id}
              type="button"
              onClick={() => onSelect(c.id)}
              className={cn(
                'w-full rounded-lg px-2.5 py-2 text-left text-xs min-w-0 overflow-hidden',
                'break-words line-clamp-3 min-h-[2.5rem]',
                activeId === c.id
                  ? 'bg-accent text-accent-foreground'
                  : 'text-muted-foreground hover:bg-muted hover:text-foreground'
              )}
              title={c.title || 'Untitled'}
            >
              {c.title || 'Untitled'}
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}
