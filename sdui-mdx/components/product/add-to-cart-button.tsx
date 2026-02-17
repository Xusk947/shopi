'use client'

import React, { createContext, useContext, useSyncExternalStore } from 'react'
import type { products } from '@/lib/client'
import {
  subscribe,
  notify,
  getQuantityInCart,
  addToCart as storeAddToCart,
  updateQuantity as storeUpdateQuantity
} from '@/lib/cart-store'

type ProductVariant = products.ProductVariant

type AddToCartContextValue = {
  variant: ProductVariant | null
  productId: string
  productTitle: string
  cartQuantity: number
  refreshQuantity: () => void
  addOne: () => void
  increase: () => void
  decrease: () => void
}

const AddToCartContext = createContext<AddToCartContextValue | null>(null)

function useAddToCart () {
  return useContext(AddToCartContext)
}

/** Provider: логика корзины. cartQuantity = сколько этого варианта в корзине (0 → кнопка, >0 → степпер). */
export function AddToCart ({
  variant,
  productId,
  productTitle,
  imageUrl,
  children
}: {
  variant: ProductVariant | null
  productId: string
  productTitle: string
  imageUrl?: string
  children: React.ReactNode
}) {
  const cartQuantity = useSyncExternalStore(
    subscribe,
    () => (variant ? getQuantityInCart(productId, variant.id) : 0),
    () => 0
  )

  const refreshQuantity = () => notify()

  const addOne = () => {
    if (!variant) return
    storeAddToCart({
      productId,
      variantId: variant.id,
      title: productTitle,
      variantTitle: variant.title,
      price: Number(variant.price ?? 0),
      quantity: 1,
      imageUrl: imageUrl ?? undefined
    })
  }

  const increase = () => {
    if (!variant) return
    storeUpdateQuantity(productId, variant.id, 1)
  }

  const decrease = () => {
    if (!variant) return
    storeUpdateQuantity(productId, variant.id, -1)
  }

  const value: AddToCartContextValue = {
    variant,
    productId,
    productTitle,
    cartQuantity,
    refreshQuantity,
    addOne,
    increase,
    decrease
  }

  if (!variant) return null

  return (
    <AddToCartContext.Provider value={value}>
      {children}
    </AddToCartContext.Provider>
  )
}

/** Показываем только когда в корзине 0 — кнопка «Добавить в корзину». */
export function AddToCartWhenEmpty ({ children }: { children: React.ReactNode }) {
  const ctx = useAddToCart()
  if (!ctx || ctx.cartQuantity > 0) return null
  const child = firstElementChild(children)
  if (!child) return null
  const c = child as React.ReactElement<Record<string, unknown>>
  return React.cloneElement(c, { onClick: ctx.addOne })
}

/** Показываем только когда в корзине > 0 — степпер (минус / кол-во / плюс). */
export function AddToCartWhenAdded ({ children }: { children: React.ReactNode }) {
  const ctx = useAddToCart()
  if (!ctx || ctx.cartQuantity === 0) return null
  return <>{children}</>
}

function firstElementChild (children: React.ReactNode): React.ReactElement | null {
  let found: React.ReactElement | null = null
  React.Children.forEach(children, (child) => {
    if (found == null && React.isValidElement(child)) found = child as React.ReactElement
  })
  return found
}

/** Слот: кнопка минус в степпере. */
export function AddToCartStepperMinus ({ children }: { children: React.ReactNode }) {
  const ctx = useAddToCart()
  if (!ctx) return null
  const child = firstElementChild(children)
  if (!child) return null
  const c = child as React.ReactElement<Record<string, unknown>>
  return React.cloneElement(c, { onClick: ctx.decrease, type: 'button' })
}

/** Слот: отображает текущее количество в корзине. */
export function AddToCartStepperQuantity ({ children }: { children?: React.ReactNode }) {
  const ctx = useAddToCart()
  if (!ctx) return null
  const child = children ? firstElementChild(children) : null
  if (child) {
    const c = child as React.ReactElement<Record<string, unknown> & { children?: React.ReactNode }>
    return React.cloneElement(c, { children: ctx.cartQuantity })
  }
  return <span>{ctx.cartQuantity}</span>
}

/** Слот: кнопка плюс в степпере. */
export function AddToCartStepperPlus ({ children }: { children: React.ReactNode }) {
  const ctx = useAddToCart()
  if (!ctx) return null
  const child = firstElementChild(children)
  if (!child) return null
  const c = child as React.ReactElement<Record<string, unknown>>
  return React.cloneElement(c, { onClick: ctx.increase, type: 'button' })
}
