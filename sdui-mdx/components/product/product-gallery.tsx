'use client'

import React, { createContext, useContext, useState } from 'react'

type GalleryContextValue = {
  imageUrls: string[]
  alt: string
  selectedIndex: number
  setSelectedIndex: (i: number) => void
  photoAriaLabels?: string[]
}

const ProductGalleryContext = createContext<GalleryContextValue | null>(null)

function useProductGallery () {
  return useContext(ProductGalleryContext)
}

function firstElementChild (children: React.ReactNode): React.ReactElement | null {
  let found: React.ReactElement | null = null
  React.Children.forEach(children, (child) => {
    if (found == null && React.isValidElement(child)) found = child as React.ReactElement
  })
  return found
}

/** Инжектирует src/alt в первый <img> в дереве (только первый). */
function injectFirstImg (
  child: React.ReactNode,
  src: string,
  alt: string
): { node: React.ReactNode; done: boolean } {
  if (!React.isValidElement(child)) return { node: child, done: false }
  if ((child.type as string) === 'img') {
    return { node: React.cloneElement(child, { src, alt } as Record<string, unknown>), done: true }
  }
  const ch = (child.props as { children?: React.ReactNode }).children
  if (ch == null) return { node: child, done: false }
  let done = false
  const newCh = React.Children.map(ch, (c) => {
    if (done) return c
    const res = injectFirstImg(c, src, alt)
    if (res.done) done = true
    return res.node
  })
  return { node: React.cloneElement(child, { children: newCh } as Record<string, unknown>), done }
}

/** Provider: состояние галереи (текущее фото, список URL). */
export function ProductGallery ({
  imageUrls,
  alt,
  photoAriaLabels,
  children
}: {
  imageUrls: string[]
  alt: string
  photoAriaLabels?: string[]
  children: React.ReactNode
}) {
  const [selectedIndex, setSelectedIndex] = useState(0)
  const value: GalleryContextValue = {
    imageUrls,
    alt,
    selectedIndex,
    setSelectedIndex,
    photoAriaLabels
  }
  return (
    <ProductGalleryContext.Provider value={value}>
      {children}
    </ProductGalleryContext.Provider>
  )
}

/** Показываем только когда картинок нет — плейсхолдер. */
export function ProductGalleryWhenEmpty ({ children }: { children: React.ReactNode }) {
  const ctx = useProductGallery()
  if (!ctx || ctx.imageUrls.length > 0) return null
  return <>{children}</>
}

/** Показываем только когда есть хотя бы одна картинка. */
export function ProductGalleryWhenHasImages ({ children }: { children: React.ReactNode }) {
  const ctx = useProductGallery()
  if (!ctx || ctx.imageUrls.length === 0) return null
  return <>{children}</>
}

/** Слот: главное фото. Один ребёнок (контейнер с <img> или сам <img>), подставляем текущие src и alt. */
export function ProductGalleryMain ({ children }: { children: React.ReactNode }) {
  const ctx = useProductGallery()
  if (!ctx || ctx.imageUrls.length === 0) return null
  const child = firstElementChild(children)
  if (!child) return null
  const url = ctx.imageUrls[ctx.selectedIndex] ?? ctx.imageUrls[0]
  const { node } = injectFirstImg(child, url, ctx.alt)
  return <>{node}</>
}

/** Слот: список миниатюр. Один ребёнок — шаблон <li> с кнопкой и <img> внутри. Рендерим по одному на каждое фото, подставляем src и onClick. Обёртку <ul> задаёшь в MDX. */
export function ProductGalleryThumbList ({ children }: { children: React.ReactNode }) {
  const ctx = useProductGallery()
  if (!ctx || ctx.imageUrls.length <= 1) return null
  const liTemplate = firstElementChild(children)
  if (!liTemplate) return null
  const liEl = liTemplate as React.ReactElement<Record<string, unknown> & { children?: React.ReactNode }>
  const button = firstElementChild(liEl.props.children)
  const img = button && React.isValidElement(button)
    ? firstElementChild((button as React.ReactElement<{ children?: React.ReactNode }>).props.children)
    : null

  return (
    <>
      {ctx.imageUrls.map((url, i) => {
        const isSelected = ctx.selectedIndex === i
        const clonedImg = img && React.isValidElement(img)
          ? React.cloneElement(img as React.ReactElement<Record<string, unknown>>, { src: url, alt: '' })
          : null
        const clonedButton = button && React.isValidElement(button)
          ? React.cloneElement(button as React.ReactElement<Record<string, unknown>>, {
              type: 'button',
              onClick: () => ctx.setSelectedIndex(i),
              onMouseEnter: () => ctx.setSelectedIndex(i),
              'aria-label': ctx.photoAriaLabels?.[i] ?? `Photo ${i + 1}`,
              'data-selected': isSelected,
              ...(clonedImg != null && { children: clonedImg })
            })
          : null
        return React.cloneElement(liEl, { key: i }, clonedButton ?? null)
      })}
    </>
  )
}
