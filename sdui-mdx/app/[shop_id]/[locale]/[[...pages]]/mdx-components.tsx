import React from 'react'
import Link from 'next/link'
import { compileMDX } from 'next-mdx-remote/rsc'
import { getMdxComponentBodies, getMdxComponentKeys } from '@/lib/mdx-pages'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardHeader,
  CardTitle,
  CardContent,
  CardFooter
} from '@/components/ui/card'
import { VariantSelector } from '@/components/product/variant-selector'
import {
  ProductGallery,
  ProductGalleryWhenEmpty,
  ProductGalleryWhenHasImages,
  ProductGalleryMain,
  ProductGalleryThumbList
} from '@/components/product/product-gallery'
import { ShoppingCart, Plus, Minus } from 'lucide-react'
import {
  AddToCart,
  AddToCartWhenEmpty,
  AddToCartWhenAdded,
  AddToCartStepperMinus,
  AddToCartStepperPlus,
  AddToCartStepperQuantity
} from '@/components/product/add-to-cart-button'
import {
  ProductCardProvider,
  ProductCardImage,
  ProductCardDots,
  ProductCardDotsItem,
  ProductCardSwatches,
  ProductCardSwatchItem,
  ProductCardVendor,
  ProductCardTitle,
  ProductCardDescription,
  ProductCardPrice,
  ProductCardViewButton
} from '@/components/product-card-context'
import { ClientBoundary } from '@/components/client-boundary'
import {
  CartProvider,
  CartEmpty,
  CartHasItems,
  CartItemList,
  CartItemRow,
  CartTotal,
  CartBuyButton,
  CartLink
} from '@/components/cart-page'

const baseMdxComponents = {
  Button,
  Card,
  CardHeader,
  CardTitle,
  CardContent,
  CardFooter
}

const baseComponentsForFragments = {
  ...baseMdxComponents,
  Link,
  ClientBoundary,
  ProductCardProvider,
  ProductCardImage,
  ProductCardDots,
  ProductCardDotsItem,
  ProductCardSwatches,
  ProductCardSwatchItem,
  ProductCardVendor,
  ProductCardTitle,
  ProductCardDescription,
  ProductCardPrice,
  ProductCardViewButton,
  Card,
  CardHeader,
  CardTitle,
  CardContent,
  CardFooter,
  VariantSelector,
  ProductGallery,
  ProductGalleryWhenEmpty,
  ProductGalleryWhenHasImages,
  ProductGalleryMain,
  ProductGalleryThumbList,
  AddToCart,
  AddToCartWhenEmpty,
  AddToCartWhenAdded,
  AddToCartStepperMinus,
  AddToCartStepperPlus,
  AddToCartStepperQuantity,
  ShoppingCart,
  Plus,
  Minus,
  CartProvider,
  CartEmpty,
  CartHasItems,
  CartItemList,
  CartItemRow,
  CartTotal,
  CartBuyButton,
  CartLink
}

export async function buildMdxComponents (
  scope: Record<string, unknown>,
  shopId: string,
  editorMode = false
) {
  const fragmentBodies = await getMdxComponentBodies(shopId)
  // In editor mode, map PascalCase names → original component_key for data attributes
  const componentKeys = editorMode ? await getMdxComponentKeys(shopId) : {}

  const fragmentComponents: Record<string, (props: Record<string, unknown>) => Promise<React.ReactElement>> = {}
  for (const [name, body] of Object.entries(fragmentBodies)) {
    const originalKey = componentKeys[name] ?? name
    fragmentComponents[name] = async (props) => {
      const { content } = await compileMDX({
        source: body,
        options: { scope: props },
        components: { ...baseComponentsForFragments, ...fragmentComponents }
      })
      if (editorMode) {
        // Wrap with display:contents so layout is not affected but events bubble correctly
        return React.createElement(
          'div',
          {
            'data-theme-editor-key': originalKey,
            'data-theme-editor-name': name,
            style: { display: 'contents' }
          },
          content
        ) as React.ReactElement
      }
      return content
    }
  }

  const t = typeof scope.t === 'function' ? (scope.t as (key: string) => string) : undefined
  const layoutStrings = t
    ? {
        footerCopyright: t('footer.copyright').replace('{year}', String(new Date().getFullYear())),
        cartLinkLabel: t('cart.link'),
        cartCountLabel: t('cart.totalItems'),
        productsLinkLabel: t('shop.products')
      }
    : {}

  const ShopLayoutFragment = fragmentComponents.ShopLayout
  const wrappedShopLayout = ShopLayoutFragment
    ? async (props: Record<string, unknown>) => {
        const merged = {
          ...props,
          shop: props.shop ?? scope.shop,
          shopId: props.shopId ?? scope.shopId,
          locale: props.locale ?? scope.locale,
          footerCopyright: props.footerCopyright ?? scope.footerCopyright ?? layoutStrings.footerCopyright,
          afterFooter: props.afterFooter ?? null,
          children: props.children,
          ...layoutStrings
        }
        return ShopLayoutFragment(merged)
      }
    : undefined

  return {
    ...baseComponentsForFragments,
    ...fragmentComponents,
    ...(wrappedShopLayout && { ShopLayout: wrappedShopLayout })
  }
}
