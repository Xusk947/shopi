'use client'

/**
 * SDUI Option Selector -  compound components for MDX-first product variant selection.
 *
 * All business logic (URL building, variant matching, selected state) lives here in TypeScript.
 * All visual design (classes, layout, markup) lives in the theme's MDX files.
 *
 * Usage in MDX (zero TypeScript needed):
 *
 * <OptionList product={product} selectedVariantId={selectedVariantId} productBaseUrl={productBaseUrl} className="space-y-3">
 *   <OptionGroup>
 *     <p className="text-sm font-medium text-muted-foreground mb-2">
 *       <OptionGroupLabel />
 *     </p>
 *     <OptionValueList className="flex flex-wrap gap-2">
 *       <OptionValueLink
 *         className="inline-flex items-center justify-center min-w-[2.5rem] px-3 py-2 rounded-md text-sm font-medium border transition-colors"
 *         activeClassName="border-foreground bg-foreground text-background"
 *         inactiveClassName="border-input bg-background hover:bg-muted hover:border-muted-foreground/30"
 *       />
 *     </OptionValueList>
 *   </OptionGroup>
 * </OptionList>
 */

import React, { createContext, useContext } from 'react'
import Link from 'next/link'

// ─── Types ───────────────────────────────────────────────────────────────────

type OptionValue = {
  id: string
  value: string
}

type ProductOption = {
  id: string
  name: string
  values?: OptionValue[]
}

type ProductVariant = {
  id: string
  option_values?: Array<{ id: string; option_id: string }>
}

type Product = {
  variants?: ProductVariant[]
  options?: ProductOption[]
}

// ─── Context types ────────────────────────────────────────────────────────────

type OptionListCtxValue = {
  selectedVariant: ProductVariant | undefined
  productBaseUrl: string
  getVariantForValue: (optionId: string, optionValueId: string) => ProductVariant | undefined
}

type OptionGroupCtxValue = {
  option: ProductOption
}

type OptionValueCtxValue = {
  optionValue: OptionValue
  variant: ProductVariant
  isSelected: boolean
  href: string
}

// ─── Contexts ─────────────────────────────────────────────────────────────────

const OptionListCtx = createContext<OptionListCtxValue | null>(null)
const OptionGroupCtx = createContext<OptionGroupCtxValue | null>(null)
const OptionValueCtx = createContext<OptionValueCtxValue | null>(null)

function useOptionList () {
  const ctx = useContext(OptionListCtx)
  if (!ctx) throw new Error('<OptionGroupLabel>, <OptionValueList> etc. must be inside <OptionList>')
  return ctx
}

function useOptionGroup () {
  const ctx = useContext(OptionGroupCtx)
  if (!ctx) throw new Error('<OptionGroupLabel>, <OptionValueList> must be inside <OptionGroup>')
  return ctx
}

function useOptionValue () {
  const ctx = useContext(OptionValueCtx)
  if (!ctx) throw new Error('<OptionValueLink>, <OptionValueText> etc. must be inside <OptionValueList>')
  return ctx
}

// ─── Components ───────────────────────────────────────────────────────────────

/**
 * Root container. Provides variant selection logic via context.
 * Iterates over all product options and renders `children` once per option
 * (each pass has a different `OptionGroupCtx` so <OptionGroupLabel /> shows the right name).
 *
 * Renders nothing when the product has only a single variant (no selection needed).
 */
export function OptionList ({
  product,
  selectedVariantId,
  productBaseUrl,
  children,
  className
}: {
  product: Product
  selectedVariantId?: string | null
  productBaseUrl: string
  children: React.ReactNode
  className?: string
}) {
  const variants = product.variants ?? []
  const options = product.options ?? []

  if (variants.length <= 1 || options.length === 0) return null

  const selectedVariant = variants.find(v => v.id === selectedVariantId) ?? variants[0]

  function getVariantForValue (optionId: string, optionValueId: string): ProductVariant | undefined {
    // Keep the currently-selected values for all OTHER options so picking one
    // option doesn't reset the rest (e.g. picking Size keeps the selected Color).
    const otherSelectedIds =
      selectedVariant?.option_values
        ?.filter(ov => ov.option_id !== optionId)
        .map(ov => ov.id) ?? []

    return variants.find(
      v =>
        v.option_values?.some(ov => ov.id === optionValueId) &&
        otherSelectedIds.every(id => v.option_values?.some(ov => ov.id === id))
    )
  }

  return (
    <OptionListCtx.Provider value={{ selectedVariant, productBaseUrl, getVariantForValue }}>
      <div className={className}>
        {options.map(option => (
          <OptionGroupCtx.Provider key={option.id} value={{ option }}>
            {children}
          </OptionGroupCtx.Provider>
        ))}
      </div>
    </OptionListCtx.Provider>
  )
}

/**
 * Wraps the markup for a single option group (e.g. Color, Size).
 * Gets its data from `OptionGroupCtx` -  just a layout wrapper, no logic.
 */
export function OptionGroup ({
  children,
  className
}: {
  children: React.ReactNode
  className?: string
}) {
  return <div className={className}>{children}</div>
}

/**
 * Renders the option group name (e.g. "Color", "Size").
 * Must be used inside <OptionGroup>.
 */
export function OptionGroupLabel ({ className }: { className?: string }) {
  const { option } = useOptionGroup()
  return <span className={className}>{option.name}</span>
}

/**
 * Iterates over all values of the current option group.
 * Renders `children` once per value, each with its own `OptionValueCtx`.
 * Must be used inside <OptionGroup>.
 */
export function OptionValueList ({
  children,
  className
}: {
  children: React.ReactNode
  className?: string
}) {
  const { option } = useOptionGroup()
  const { selectedVariant, productBaseUrl, getVariantForValue } = useOptionList()

  return (
    <div className={className}>
      {option.values?.map(ov => {
        const variant = getVariantForValue(option.id, ov.id)
        if (!variant) return null
        const isSelected = variant.id === selectedVariant?.id
        const href = `${productBaseUrl}?variant=${variant.id}`

        return (
          <OptionValueCtx.Provider key={ov.id} value={{ optionValue: ov, variant, isSelected, href }}>
            {children}
          </OptionValueCtx.Provider>
        )
      })}
    </div>
  )
}

/**
 * A navigable link for selecting an option value (changes ?variant= in the URL).
 * If no `children` are provided, the option value text is rendered automatically.
 *
 * Props:
 *   className       -  always applied
 *   activeClassName -  applied when this value is currently selected
 *   inactiveClassName -  applied when not selected
 *   children        -  optional inner markup; defaults to the value text
 */
export function OptionValueLink ({
  className,
  activeClassName,
  inactiveClassName,
  children
}: {
  className?: string
  activeClassName?: string
  inactiveClassName?: string
  children?: React.ReactNode
}) {
  const { optionValue, isSelected, href } = useOptionValue()
  const stateClass = isSelected ? (activeClassName ?? '') : (inactiveClassName ?? '')

  return (
    <Link
      href={href}
      className={[className, stateClass].filter(Boolean).join(' ')}
      aria-pressed={isSelected}
    >
      {children ?? optionValue.value}
    </Link>
  )
}

/**
 * Renders just the text of the current option value.
 * Useful when building custom link wrappers where the text goes inside an inner element.
 */
export function OptionValueText ({ className }: { className?: string }) {
  const { optionValue } = useOptionValue()
  return <span className={className}>{optionValue.value}</span>
}

/**
 * Renders its children only when this option value IS currently selected.
 * Useful for adding a checkmark, ring, or other selected-state indicator.
 */
export function OptionValueWhenSelected ({ children }: { children: React.ReactNode }) {
  const { isSelected } = useOptionValue()
  return isSelected ? <>{children}</> : null
}

/**
 * Renders its children only when this option value is NOT currently selected.
 */
export function OptionValueWhenUnselected ({ children }: { children: React.ReactNode }) {
  const { isSelected } = useOptionValue()
  return !isSelected ? <>{children}</> : null
}
