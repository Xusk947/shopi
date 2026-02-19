import type { StoredChat } from './types'

const KEY_PREFIX = 'shopi_floating_chats'

export const MAX_TITLE_LEN = 40
export const MAX_CHAT_IMAGES = 10

export function getStorageKey(shopId: string): string {
  return shopId ? `${KEY_PREFIX}:${shopId}` : KEY_PREFIX
}

export function loadChats(shopId: string): StoredChat[] {
  if (typeof window === 'undefined') return []
  try {
    const raw = localStorage.getItem(getStorageKey(shopId))
    if (!raw) return []
    const parsed = JSON.parse(raw) as StoredChat[]
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function saveChatsToStorage(shopId: string, chats: StoredChat[]): void {
  if (typeof window === 'undefined') return
  try {
    localStorage.setItem(getStorageKey(shopId), JSON.stringify(chats))
  } catch {}
}

export function generateId(): string {
  return Math.random().toString(36).slice(2) + Date.now().toString(36)
}

export function truncateTitle(text: string): string {
  const t = text.trim()
  if (t.length <= MAX_TITLE_LEN) return t || 'Новый чат'
  return t.slice(0, MAX_TITLE_LEN).trim() + '…'
}
