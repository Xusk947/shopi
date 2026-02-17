'use client'

import React, { createContext, useContext, useSyncExternalStore } from 'react'
import Link from 'next/link'
import Image from 'next/image'
import type { CartItem } from '@/lib/cart-store'
import {
  getCart,
  subscribe,
  getCartTotal,
  updateQuantity,
  removeItem
} from '@/lib/cart-store'

/** Стабильные значения для getServerSnapshot (SSR), чтобы избежать бесконечного цикла. */
const EMPTY_CART: CartItem[] = []
const EMPTY_TOTAL = { totalItems: 0, totalPrice: 0 }

function useCartStoreTotalItems (): number {
  const total = useSyncExternalStore(
    subscribe,
    () => getCartTotal().totalItems,
    () => 0
  )
  return total
}

type CartContextValue = {
  items: CartItem[]
  totalItems: number
  totalPrice: number
  updateQuantity: (productId: string, variantId: string, delta: number) => void
  removeItem: (productId: string, variantId: string) => void
}

const CartContext = createContext<CartContextValue | null>(null)

export function useCart () {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart must be used inside CartProvider')
  return ctx
}

/** Provider: подписка на корзину, данные для MDX. */
export function CartProvider ({ children }: { children: React.ReactNode }) {
  const items = useSyncExternalStore(subscribe, getCart, () => EMPTY_CART)
  const { totalItems, totalPrice } = useSyncExternalStore(
    subscribe,
    () => getCartTotal(),
    () => EMPTY_TOTAL
  )
  const value: CartContextValue = {
    items,
    totalItems,
    totalPrice,
    updateQuantity,
    removeItem
  }
  return <CartContext.Provider value={value}>{children}</CartContext.Provider>
}

/**
 * Передаёт store корзины в MDX через render prop.
 * В MDX можно писать условную логику и итерации, имея доступ к items, totalItems, totalPrice, updateQuantity, removeItem.
 * Использование: <CartScope>{({ items, totalItems, totalPrice, updateQuantity, removeItem }) => ( ... )}</CartScope>
 */
export function CartScope ({
  children
}: {
  children: (cart: CartContextValue) => React.ReactNode
}) {
  const cart = useCart()
  return <>{children(cart)}</>
}

/** Пустая корзина — показывать только когда items.length === 0. */
export function CartEmpty ({ children }: { children: React.ReactNode }) {
  const { items } = useCart()
  if (items.length > 0) return null
  return <>{children}</>
}

/** Контент когда в корзине есть товары. */
export function CartHasItems ({ children }: { children: React.ReactNode }) {
  const { items } = useCart()
  if (items.length === 0) return null
  return <>{children}</>
}

/** Итератор: один ребёнок-шаблон, клонируется на каждый item с item, onPlus, onMinus. */
export function CartItemList ({ children }: { children?: React.ReactNode }) {
  const { items, updateQuantity: update } = useCart()
  const template = React.Children.toArray(children)[0] as React.ReactElement<{
    item: CartItem
    onPlus: () => void
    onMinus: () => void
  }> | undefined
  if (!template) return null
  return (
    <>
      {items.map((item) =>
        React.cloneElement(template, {
          key: `${item.productId}-${item.variantId}`,
          item,
          onPlus: () => update(item.productId, item.variantId, 1),
          onMinus: () => update(item.productId, item.variantId, -1)
        })
      )}
    </>
  )
}

/** Одна строка товара в таблице: превью (ссылка на товар), название (ссылка), кол-во +/- , сумма. */
export function CartItemRow ({
  item,
  onPlus,
  onMinus,
  quantityLabel = '',
  totalLabel = '',
  productBaseUrl = '',
  noImageLabel = '?',
  className = ''
}: {
  item: CartItem
  onPlus: () => void
  onMinus: () => void
  quantityLabel?: string
  totalLabel?: string
  productBaseUrl?: string
  noImageLabel?: string
  className?: string
}) {
  const lineTotal = item.price * item.quantity
  const productHref = productBaseUrl ? `${productBaseUrl}/${item.productId}` : '#'
  return (
    <tr className={className}>
      <td className="w-16 sm:w-20 py-3 align-top">
        <Link href={productHref} className="block aspect-square w-full max-w-[4rem] rounded border bg-muted overflow-hidden focus:outline-none focus:ring-2 focus:ring-ring">
          {item.imageUrl ? (
            <Image src={item.imageUrl} alt="" width={80} height={80} className="size-full object-cover" unoptimized />
          ) : (
            <span className="flex size-full items-center justify-center text-muted-foreground text-xs" aria-hidden>{noImageLabel}</span>
          )}
        </Link>
      </td>
      <td className="py-3 pr-2">
        <Link href={productHref} className="font-medium hover:underline">
          {item.title}
        </Link>
        {item.variantTitle ? <span className="text-muted-foreground text-sm block mt-0.5">{item.variantTitle}</span> : null}
      </td>
      <td className="py-3 align-middle">
        <span className="sr-only">{quantityLabel}</span>
        <div className="flex items-center gap-1">
          <button type="button" onClick={onMinus} className="size-8 rounded border flex items-center justify-center hover:bg-muted" aria-label="-">−</button>
          <span className="tabular-nums min-w-[1.5rem] text-center text-sm">{item.quantity}</span>
          <button type="button" onClick={onPlus} className="size-8 rounded border flex items-center justify-center hover:bg-muted" aria-label="+">+</button>
        </div>
      </td>
      <td className="py-3 pl-2 text-right align-middle tabular-nums font-medium">
        {totalLabel} {lineTotal.toFixed(2)}
      </td>
    </tr>
  )
}

/** Итог: кол-во и сумма. Лейблы из MDX. */
export function CartTotal ({
  totalLabel = '',
  totalItemsLabel = '',
  className = ''
}: {
  totalLabel?: string
  totalItemsLabel?: string
  className?: string
}) {
  const { totalItems, totalPrice } = useCart()
  return (
    <div className={className}>
      {totalItemsLabel ? <span>{totalItemsLabel}: {totalItems}</span> : null}
      {totalLabel ? <span>{totalLabel}: {totalPrice.toFixed(2)}</span> : null}
    </div>
  )
}

/** Кнопка «Оформить заказ» / Buy. Только разметка, лейбл из MDX. */
export function CartBuyButton ({
  label,
  className = '',
  disabledWhenEmpty = true
}: {
  label: string
  className?: string
  disabledWhenEmpty?: boolean
}) {
  const { items } = useCart()
  const disabled = disabledWhenEmpty && items.length === 0
  return (
    <button type="button" className={className} disabled={disabled}>
      {label}
    </button>
  )
}

/** Ссылка на корзину (для хедера). Работает без CartProvider — читает store напрямую. */
export function CartLink ({
  href,
  label,
  countLabel,
  className = ''
}: {
  href: string
  label: string
  countLabel?: string
  className?: string
}) {
  const totalItems = useCartStoreTotalItems()
  return (
    <Link href={href} className={className}>
      {label}
      {totalItems > 0 && (
        <span aria-hidden> ({countLabel ? `${countLabel}: ${totalItems}` : totalItems})</span>
      )}
    </Link>
  )
}
