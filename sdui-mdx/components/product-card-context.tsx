'use client'

import React, {
  createContext,
  useContext,
  useState,
  useCallback,
  useMemo
} from 'react'
import type { products } from '@/lib/client'
import type { ProductWithListingImages } from '@/lib/shop-api'
import {
  AddToCart,
  AddToCartWhenEmpty,
  AddToCartWhenAdded,
  AddToCartStepperMinus,
  AddToCartStepperPlus,
  AddToCartStepperQuantity
} from '@/components/product/add-to-cart-button'

type ProductOptionValue = products.ProductOptionValue
type ProductVariant = products.ProductVariant

function getOptionValuesWithVariants (
  product: ProductWithListingImages,
  optionName: string
): Array<{ value: ProductOptionValue; variant: ProductVariant }> {
  const option = product.options?.find(
    (o) => o.name?.toLowerCase() === optionName.toLowerCase()
  ) ?? product.options?.[0]
  const variants = product.variants ?? []
  if (!option?.values?.length || !variants.length) return []

  return option.values
    .map((ov) => {
      const variant = variants.find((v) =>
        v.option_values?.some((o) => o.id === ov.id)
      )
      return variant ? { value: ov, variant } : null
    })
    .filter((v): v is { value: ProductOptionValue; variant: ProductVariant } => v != null)
}

export interface ProductCardContextValue {
  product: ProductWithListingImages
  productHref: string
  priceStr: string
  optionName: string
  noImageLabel: string
  viewLabel: string
  addToCartLabel: string
  photoLabel: string
  optionValues: Array<{ value: ProductOptionValue; variant: ProductVariant }>
  selectedVariantId: string | null
  selectedImageIndex: number
  currentUrls: string[]
  currentImage: string | null
  selectedOptionLabel: string | null
  setSelectedVariantId: (id: string) => void
  setSelectedImageIndex: (i: number) => void
  handleSwatchClick: (e: React.MouseEvent, variantId: string) => void
  handleDotClick: (e: React.MouseEvent, index: number) => void
}

const ProductCardContext = createContext<ProductCardContextValue | null>(null)

export function useProductCard () {
  const ctx = useContext(ProductCardContext)
  if (!ctx) throw new Error('useProductCard must be used inside ProductCardProvider')
  return ctx
}

export interface ProductCardProviderProps {
  product: ProductWithListingImages
  productHref: string
  priceStr: string
  optionName?: string
  noImageLabel?: string
  viewLabel?: string
  addToCartLabel?: string
  photoLabel?: string
  children: React.ReactNode
}

/**
 * Base loader: holds state and computed variables. MDX consumes them via primitives below.
 */
export function ProductCardProvider ({
  product,
  productHref,
  priceStr,
  optionName = 'Color',
  noImageLabel = '?',
  viewLabel = 'View',
  addToCartLabel = 'Add to cart',
  photoLabel = 'Photo',
  children
}: ProductCardProviderProps) {
  const optionValues = useMemo(
    () => getOptionValuesWithVariants(product, optionName),
    [product, optionName]
  )
  const [selectedVariantId, setSelectedVariantId] = useState<string | null>(
    product.variants?.[0]?.id ?? null
  )
  const [selectedImageIndex, setSelectedImageIndex] = useState(0)

  const variantImageUrls = product.variantImageUrls ?? {}
  const productImageUrls = product.imageUrls ?? []
  const currentUrls =
    (selectedVariantId && variantImageUrls[selectedVariantId]?.length)
      ? variantImageUrls[selectedVariantId]
      : productImageUrls
  const currentImage = currentUrls[selectedImageIndex] ?? currentUrls[0] ?? null
  const selectedOptionLabel =
    optionValues.find((o) => o.variant.id === selectedVariantId)?.value.value ?? null

  const handleSwatchClick = useCallback(
    (e: React.MouseEvent, variantId: string) => {
      e.preventDefault()
      e.stopPropagation()
      setSelectedVariantId(variantId)
      setSelectedImageIndex(0)
    },
    []
  )
  const handleDotClick = useCallback((e: React.MouseEvent, index: number) => {
    e.preventDefault()
    e.stopPropagation()
    setSelectedImageIndex(index)
  }, [])

  const value: ProductCardContextValue = useMemo(
    () => ({
      product,
      productHref,
      priceStr,
      optionName,
      noImageLabel,
      viewLabel,
      addToCartLabel,
      photoLabel,
      optionValues,
      selectedVariantId,
      selectedImageIndex,
      currentUrls,
      currentImage,
      selectedOptionLabel,
      setSelectedVariantId,
      setSelectedImageIndex,
      handleSwatchClick,
      handleDotClick
    }),
    [
      product,
      productHref,
      priceStr,
      optionName,
      noImageLabel,
      viewLabel,
      addToCartLabel,
      photoLabel,
      optionValues,
      selectedVariantId,
      selectedImageIndex,
      currentUrls,
      currentImage,
      selectedOptionLabel,
      handleSwatchClick,
      handleDotClick
    ]
  )

  return (
    <ProductCardContext.Provider value={value}>
      {children}
    </ProductCardContext.Provider>
  )
}

/** Primitives for MDX: read from context and render. */

export function ProductCardImage () {
  const { product, currentImage, noImageLabel } = useProductCard()
  if (currentImage) {
    return (
      <img
        src={currentImage}
        alt={product.title}
        className="object-cover w-full h-full group-hover:scale-[1.02] transition-transform duration-300"
      />
    )
  }
  return (
    <div className="w-full h-full flex items-center justify-center text-muted-foreground/50 text-4xl">
      {noImageLabel}
    </div>
  )
}

/**
 * Iterates over images and renders the single child template for each.
 * Child receives: url, index, isSelected. Use ProductCardDotsItem as the child
 * to get the button + handler; style the slot in MDX.
 */
export function ProductCardDots ({ children }: { children?: React.ReactNode }) {
  const { currentUrls, selectedImageIndex, photoLabel } = useProductCard()
  if (currentUrls.length <= 1) return null
  const child = React.Children.toArray(children)[0] as React.ReactElement<{
    url: string
    index: number
    isSelected: boolean
  }> | undefined
  if (!child) return null
  return (
    <div
      className="absolute bottom-2 left-2 right-2 flex justify-center gap-2 flex-wrap"
      onClick={(e) => e.stopPropagation()}
      role="tablist"
      aria-label={photoLabel}
    >
      {currentUrls.map((url, i) =>
        React.cloneElement(child, {
          key: i,
          url,
          index: i,
          isSelected: i === selectedImageIndex
        })
      )}
    </div>
  )
}

/**
 * Wrapper for one image preview: adds button + handler.
 * Style from MDX via className (unselected) and classNameSelected (selected).
 */
export function ProductCardDotsItem ({
  url,
  index,
  isSelected,
  className = '',
  classNameSelected = '',
  children
}: {
  url: string
  index: number
  isSelected: boolean
  className?: string
  classNameSelected?: string
  children?: React.ReactNode
}) {
  const { photoLabel, handleDotClick } = useProductCard()
  const resolvedClass = isSelected ? classNameSelected : className
  return (
    <button
      type="button"
      role="tab"
      aria-selected={isSelected}
      aria-label={`${photoLabel} ${index + 1}`}
      className={`focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 ${resolvedClass}`.trim()}
      onClick={(e) => handleDotClick(e, index)}
      onMouseEnter={(e) => handleDotClick(e, index)}
    >
      {children ?? (
        <img
          src={url}
          alt=""
          className="w-full h-full object-cover pointer-events-none"
        />
      )}
    </button>
  )
}

/**
 * Iterates over option values and renders the single child template for each.
 * Child receives: value, variant, isSelected, swatchColor (CSS color or null), swatchLabel.
 * Use ProductCardSwatchItem as the child; style the slot in MDX.
 */
export function ProductCardSwatches ({ children }: { children?: React.ReactNode }) {
  const {
    optionName,
    optionValues,
    selectedVariantId,
    selectedOptionLabel
  } = useProductCard()
  if (optionValues.length === 0) return null
  const child = React.Children.toArray(children)[0] as React.ReactElement<{
    value: ProductOptionValue
    variant: ProductVariant
    isSelected: boolean
    swatchColor: string | null
    swatchLabel: string
  }> | undefined
  if (!child) return null
  return (
    <div className="flex flex-wrap gap-1.5 items-center">
      {optionName ? (
        <span className="text-muted-foreground text-xs sr-only">{optionName}:</span>
      ) : null}
      {optionValues.map(({ value, variant }) => {
        const isColor = /^(red|blue|green|black|white|navy|grey|gray|pink|yellow|orange|purple|brown|beige)$/i.test(
          value?.value?.toLowerCase() ?? ''
        )
        const swatchColor = isColor
          ? (value.value?.toLowerCase().replace('grey', 'gray') ?? null)
          : null
        const isSelected = variant.id === selectedVariantId
        const swatchLabel = value.value ?? ''
        return React.cloneElement(child, {
          key: value.id,
          value,
          variant,
          isSelected,
          swatchColor,
          swatchLabel
        })
      })}
      {selectedOptionLabel ? (
        <span className="text-muted-foreground text-xs ml-0.5">
          {selectedOptionLabel}
        </span>
      ) : null}
    </div>
  )
}

/**
 * Wrapper for one swatch: adds button + handler.
 * Style from MDX via className (unselected) and classNameSelected (selected).
 */
export function ProductCardSwatchItem ({
  value: _value,
  variant,
  isSelected,
  swatchColor,
  swatchLabel,
  className = '',
  classNameSelected = '',
  children
}: {
  value: ProductOptionValue
  variant: ProductVariant
  isSelected: boolean
  swatchColor: string | null
  swatchLabel: string
  className?: string
  classNameSelected?: string
  children?: React.ReactNode
}) {
  const { handleSwatchClick } = useProductCard()
  const resolvedClass = isSelected ? classNameSelected : className
  const sizeClass = swatchColor ? 'w-5 h-5' : 'w-auto min-w-[1.25rem] h-5 px-1.5 text-xs'
  return (
    <button
      type="button"
      className={`${sizeClass} ${resolvedClass}`.trim()}
      style={swatchColor ? { backgroundColor: swatchColor } : undefined}
      title={swatchLabel || undefined}
      onClick={(e) => handleSwatchClick(e, variant.id)}
      onMouseEnter={(e) => handleSwatchClick(e, variant.id)}
      aria-label={swatchLabel || undefined}
      aria-pressed={isSelected}
    >
      {children ?? (swatchColor ? null : swatchLabel)}
    </button>
  )
}

export function ProductCardVendor () {
  const { product } = useProductCard()
  if (!product.vendor) return null
  return (
    <p className="text-muted-foreground text-xs uppercase tracking-wide">
      {product.vendor}
    </p>
  )
}

export function ProductCardTitle () {
  const { product } = useProductCard()
  return (
    <span className="text-base leading-tight line-clamp-2">
      {product.title}
    </span>
  )
}

export function ProductCardDescription () {
  const { product } = useProductCard()
  return (
    <p className="text-muted-foreground text-sm line-clamp-2">
      {product.description || '- '}
    </p>
  )
}

export function ProductCardPrice () {
  const { priceStr } = useProductCard()
  return <span className="font-semibold">{priceStr}</span>
}

export function ProductCardViewButton () {
  const { viewLabel } = useProductCard()
  return (
    <span className="inline-flex items-center justify-center rounded-md text-sm font-medium border border-input bg-background hover:bg-accent hover:text-accent-foreground h-9 px-4 py-2">
      {viewLabel}
    </span>
  )
}

/** Renders addToCartLabel from context. Use in MDX (e.g. inside ProductCardAddToCart visual). */
export function ProductCardAddToCartLabel () {
  const { addToCartLabel } = useProductCard()
  return <>{addToCartLabel}</>
}

/** Wraps AddToCart with product/variant from context. Visual (button + stepper) lives in MDX (e.g. shop/product-card-add-to-cart). */
export function ProductCardAddToCart ({ children }: { children?: React.ReactNode }) {
  const { product } = useProductCard()
  const variant = product.variants?.[0] ?? null
  const imageUrl = product.imageUrls?.[0] ?? product.variantImageUrls?.[variant?.id ?? '']?.[0] ?? undefined
  if (!variant) return null
  return (
    <AddToCart
      variant={variant}
      productId={product.id}
      productTitle={product.title ?? ''}
      imageUrl={imageUrl}
    >
      {children}
    </AddToCart>
  )
}
