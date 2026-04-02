/**
 * Client-side cart store (localStorage). Used by AddToCart and cart page.
 * getCart/getCartTotal return cached refs so useSyncExternalStore doesn't loop.
 */

const CART_KEY = 'sdui-cart'
const CART_UPDATE_EVENT = 'sdui-cart-update'
const listeners = new Set<() => void>()

let lastRaw: string | null = null
let lastCart: CartItem[] = []
let lastTotal: { totalItems: number; totalPrice: number } = { totalItems: 0, totalPrice: 0 }

export type CartItem = {
  productId: string
  variantId: string
  title: string
  variantTitle: string
  price: number
  quantity: number
  /** URL of the first product image (used for cart preview). */
  imageUrl?: string
}

export function getCart (): CartItem[] {
  if (typeof window === 'undefined') return []
  try {
    const raw = localStorage.getItem(CART_KEY)
    if (raw === lastRaw) return lastCart
    lastRaw = raw
    lastCart = raw ? JSON.parse(raw) : []
    return lastCart
  } catch {
    lastRaw = null
    lastCart = []
    return lastCart
  }
}

function setCart (items: CartItem[]) {
  if (typeof window === 'undefined') return
  try {
    const raw = JSON.stringify(items)
    lastCart = items
    lastRaw = raw
    const totalItems = items.reduce((s, i) => s + i.quantity, 0)
    const totalPrice = items.reduce((s, i) => s + i.price * i.quantity, 0)
    lastTotal = { totalItems, totalPrice }
    localStorage.setItem(CART_KEY, raw)
    notify()
    try {
      window.dispatchEvent(new CustomEvent(CART_UPDATE_EVENT))
    } catch {}
  } catch {}
}

export function notify () {
  listeners.forEach((cb) => cb())
}

export function subscribe (cb: () => void) {
  listeners.add(cb)
  const onStorageUpdate = () => {
    lastRaw = null
    cb()
  }
  try {
    window.addEventListener(CART_UPDATE_EVENT, onStorageUpdate)
  } catch {}
  return () => {
    listeners.delete(cb)
    try {
      window.removeEventListener(CART_UPDATE_EVENT, onStorageUpdate)
    } catch {}
  }
}

function sameId (a: unknown, b: unknown): boolean {
  return String(a) === String(b)
}

export function getQuantityInCart (productId: string, variantId: string): number {
  const item = getCart().find((i) => sameId(i.productId, productId) && sameId(i.variantId, variantId))
  return item?.quantity ?? 0
}

export function addToCart (item: Omit<CartItem, 'quantity'> & { quantity?: number }) {
  const cart = getCart()
  const existing = cart.findIndex((i) => sameId(i.productId, item.productId) && sameId(i.variantId, item.variantId))
  const qty = item.quantity ?? 1
  if (existing >= 0) {
    cart[existing].quantity += qty
  } else {
    cart.push({ ...item, quantity: qty })
  }
  setCart(cart)
}

export function updateQuantity (productId: string, variantId: string, delta: number) {
  const cart = getCart()
  const idx = cart.findIndex((i) => sameId(i.productId, productId) && sameId(i.variantId, variantId))
  if (idx < 0) return
  cart[idx].quantity += delta
  if (cart[idx].quantity <= 0) cart.splice(idx, 1)
  setCart(cart)
}

export function removeItem (productId: string, variantId: string) {
  setCart(getCart().filter((i) => !(sameId(i.productId, productId) && sameId(i.variantId, variantId))))
}

/** Removal by index (reliable regardless of IDs). */
export function removeItemAt (index: number) {
  const cart = getCart()
  if (index < 0 || index >= cart.length) return
  const next = cart.slice(0, index).concat(cart.slice(index + 1))
  setCart(next)
}

export function getCartTotal (): { totalItems: number; totalPrice: number } {
  const cart = getCart()
  const totalItems = cart.reduce((s, i) => s + i.quantity, 0)
  const totalPrice = cart.reduce((s, i) => s + i.price * i.quantity, 0)
  if (lastTotal.totalItems === totalItems && lastTotal.totalPrice === totalPrice) return lastTotal
  lastTotal = { totalItems, totalPrice }
  return lastTotal
}
