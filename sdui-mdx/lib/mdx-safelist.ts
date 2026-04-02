/**
 * Tailwind v4 safelist for MDX-template classes.
 *
 * MDX page/component bodies are stored in the database and are compiled at runtime.
 * Tailwind's build-time scanner cannot reach DB content, so classes that exist
 * only in MDX templates would be missing from the generated CSS.
 *
 * This file lists every Tailwind class used in the default MDX templates so the
 * scanner includes them.  Update this file whenever you add new classes to the
 * default theme MDX (shop/*, product/*, page templates).
 *
 * DO NOT import this file at runtime -  it is only here for the scanner.
 */

// ─── shop/layout ─────────────────────────────────────────────────────────────
const _layout = 'flex flex-col min-h-screen'

// ─── shop/header ─────────────────────────────────────────────────────────────
const _header = [
  'border-b bg-card',
  'container mx-auto px-4 py-4 flex flex-wrap items-center justify-between gap-4',
  'min-w-0',
  'text-xl font-semibold hover:underline focus:outline-none focus:ring-2 focus:ring-ring rounded',
  'text-muted-foreground text-sm mt-1',
  'flex items-center gap-4',
  'text-sm font-medium underline underline-offset-2 hover:no-underline',
].join(' ')

// ─── shop/footer ─────────────────────────────────────────────────────────────
const _footer = [
  'border-t bg-muted/30 mt-auto',
  'container mx-auto px-4 py-6 text-center text-muted-foreground text-sm',
].join(' ')

// ─── shop/product-card ───────────────────────────────────────────────────────
const _productCard = [
  'block h-full group',
  'h-full overflow-hidden transition-all duration-200 hover:shadow-md hover:bg-muted/30',
  'aspect-square bg-muted relative overflow-hidden',
  'shrink-0 w-10 h-10 rounded-md overflow-hidden border-2 border-transparent hover:border-muted-foreground/40 hover:opacity-90 transition-all',
  'shrink-0 w-10 h-10 rounded-md overflow-hidden border-2 border-primary ring-2 ring-primary/40 transition-all',
  'space-y-1 pb-2',
  'space-y-2 pt-0',
  'inline-flex items-center justify-center rounded-full border-2 border-transparent hover:border-muted-foreground/50 shrink-0 transition-colors focus:outline-none focus:ring-2 focus:ring-primary',
  'inline-flex items-center justify-center rounded-full border-2 border-foreground ring-2 ring-foreground/30 shrink-0 transition-colors focus:outline-none focus:ring-2 focus:ring-primary',
  'flex items-center justify-between pt-2',
  'flex items-center gap-1 shrink-0',
  'min-w-[1.5rem] text-center text-sm tabular-nums',
].join(' ')

// ─── shop/product-card-add-to-cart ───────────────────────────────────────────
const _productCardAddToCart = [
  'shrink-0',
  'flex items-center gap-1 shrink-0',
  'h-9 w-9',
  'min-w-[1.5rem] text-center text-sm tabular-nums',
].join(' ')

// ─── product/image ───────────────────────────────────────────────────────────
const _productImage = [
  'aspect-square bg-muted rounded-lg overflow-hidden flex items-center justify-center text-muted-foreground/50 text-6xl',
  'w-full',
  'aspect-square bg-muted rounded-lg overflow-hidden',
  'object-cover w-full h-full',
  'flex gap-2 mt-2 flex-wrap',
  'block w-14 h-14 shrink-0 aspect-square bg-muted rounded-md overflow-hidden border-2 border-transparent hover:border-muted-foreground/30 transition-colors',
].join(' ')

// ─── product/image-v2 ────────────────────────────────────────────────────────
const _productImageV2 = [
  'aspect-[4/5] max-h-[480px] bg-zinc-900 rounded-3xl flex items-center justify-center text-zinc-500 text-5xl font-light',
  'flex gap-3',
  'flex flex-col gap-2 shrink-0 order-2',
  'block w-12 h-12 rounded-full overflow-hidden ring-2 ring-transparent hover:ring-zinc-400 transition-all',
  'flex-1 min-w-0 order-1',
  'aspect-[4/5] max-h-[480px] bg-zinc-900 rounded-3xl overflow-hidden shadow-2xl',
].join(' ')

// ─── product/details ─────────────────────────────────────────────────────────
const _productDetails = 'space-y-4'

// ─── product/title ───────────────────────────────────────────────────────────
const _productTitle = 'text-2xl font-semibold'

// ─── product/vendor ──────────────────────────────────────────────────────────
const _productVendor = 'text-muted-foreground text-sm uppercase tracking-wide'

// ─── product/price ───────────────────────────────────────────────────────────
const _productPrice = 'text-xl font-semibold'

// ─── product/price-v2 ────────────────────────────────────────────────────────
const _productPriceV2 = 'text-3xl font-bold tracking-tight text-zinc-900'

// ─── product/description ─────────────────────────────────────────────────────
const _productDescription = 'text-muted-foreground whitespace-pre-wrap pt-2'

// ─── product/meta ────────────────────────────────────────────────────────────
const _productMeta = [
  'text-sm text-muted-foreground',
  'flex flex-wrap gap-1',
  'inline-flex items-center px-2 py-0.5 rounded-full bg-muted text-xs',
].join(' ')

// ─── product/add-to-cart-block ───────────────────────────────────────────────
const _addToCartBlock = [
  'h-10 w-full min-w-[12rem] max-w-[20rem]',
  'h-10 w-full gap-2 rounded-md',
  'flex h-12 w-full items-center justify-between rounded-full bg-secondary px-4 text-sm font-medium',
  'flex size-8 items-center justify-center rounded-full hover:bg-background transition-colors text-lg',
  'text-base font-semibold tabular-nums',
].join(' ')

// ─── Pages ───────────────────────────────────────────────────────────────────
const _pages = [
  // landing (/) and products-page (/products)
  'flex-1 flex flex-col',
  'container mx-auto px-4 py-16 sm:py-24 text-center max-w-2xl',
  'text-3xl sm:text-4xl font-bold tracking-tight text-foreground mb-4',
  'text-muted-foreground text-lg mb-8',
  'font-medium',
  'border-t border-border/50',
  'text-xl font-semibold text-foreground mb-3',
  'text-muted-foreground text-base leading-relaxed',
  'container mx-auto px-4 py-8 flex-1',
  'text-lg font-medium mb-4',
  'text-muted-foreground py-8 text-center',
  'grid gap-4 sm:grid-cols-2 lg:grid-cols-3',
  // product-page (/products/:id)
  'container mx-auto px-4 py-8 flex-1 max-w-4xl',
  'text-sm text-muted-foreground hover:underline mb-4 inline-block',
  'grid gap-8 md:grid-cols-2',
  // cart-page (/cart)
  'overflow-x-auto rounded-md border',
  'w-full min-w-[32rem] text-left text-sm',
  'border-b bg-muted/50',
  'w-16 sm:w-20 py-3 px-2 font-medium text-muted-foreground',
  'py-3 px-2 font-medium',
  'py-3 px-2 font-medium w-28',
  'py-3 px-2 font-medium text-right w-24',
  'border-b last:border-0',
  'mt-6 text-lg font-medium space-x-4',
  'mt-4 rounded-md bg-primary text-primary-foreground px-4 py-2 font-medium hover:opacity-90 disabled:opacity-50',
].join(' ')

// Export a single string so the scanner picks up every token.
// eslint-disable-next-line @typescript-eslint/no-unused-vars
export const _mdxSafelist = [
  _layout, _header, _footer, _productCard, _productCardAddToCart, _productImage, _productImageV2,
  _productDetails, _productTitle, _productVendor, _productPrice, _productPriceV2,
  _productDescription, _productMeta, _addToCartBlock, _pages,
].join(' ')
