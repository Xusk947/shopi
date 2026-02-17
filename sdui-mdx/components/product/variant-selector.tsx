'use client'

import Link from 'next/link'
import type { products } from '@/lib/client'

type Product = products.Product

interface VariantSelectorProps {
  product: Product
  selectedVariantId: string | null
  productBaseUrl: string
}

/**
 * Client component: variant switcher with shareable URLs (?variant=id).
 * Each variant link is server-navigable and shareable (Nike-style).
 * For multiple options (e.g. Color + Size), picking a value keeps other options from current variant.
 */
export function VariantSelector ({
  product,
  selectedVariantId,
  productBaseUrl
}: VariantSelectorProps) {
  const variants = product.variants ?? []
  const options = product.options ?? []

  if (variants.length <= 1) return null

  const selectedVariant = variants.find(v => v.id === selectedVariantId) ?? variants[0]

  function variantForOptionValue (optionId: string, optionValueId: string) {
    const otherSelectedIds =
      selectedVariant?.option_values
        ?.filter(ov => ov.option_id !== optionId)
        .map(ov => ov.id) ?? []
    return variants.find(
      (v) =>
        v.option_values?.some(ov => ov.id === optionValueId) &&
        otherSelectedIds.every(id => v.option_values?.some(ov => ov.id === id))
    )
  }

  return (
    <div className="space-y-3">
      {options.map((opt) => (
        <div key={opt.id}>
          <p className="text-sm font-medium text-muted-foreground mb-2">{opt.name}</p>
          <div className="flex flex-wrap gap-2">
            {opt.values?.map((ov) => {
              const variantForValue = variantForOptionValue(opt.id, ov.id)
              if (!variantForValue) return null
              const isSelected = variantForValue.id === selectedVariant?.id
              const href = `${productBaseUrl}?variant=${variantForValue.id}`

              return (
                <Link
                  key={ov.id}
                  href={href}
                  className={`inline-flex items-center justify-center min-w-[2.5rem] px-3 py-2 rounded-md text-sm font-medium border transition-colors ${
                    isSelected
                      ? 'border-foreground bg-foreground text-background'
                      : 'border-input bg-background hover:bg-muted hover:border-muted-foreground/30'
                  }`}
                >
                  {ov.value}
                </Link>
              )
            })}
          </div>
        </div>
      ))}
    </div>
  )
}
