"use client"

import { useEffect, useState, useCallback } from "react"
import { authClient } from "@/lib/auth-client"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { ArrowLeft, Loader2 } from "lucide-react"
import { useTranslations } from "next-intl"
import Client, { Local } from "@/lib/client"
import type { products, media } from "@/lib/client"
import { ImageUpload, ImageGallery } from "@/components/image-upload"
import { useAutoSave } from "./_components/use-auto-save"
import { AutoSaveIndicator } from "./_components/auto-save-indicator"
import { ProductBasicInfo } from "./_components/product-basic-info"
import { ProductTags } from "./_components/product-tags"
import { ProductOptions } from "./_components/product-options"
import { ProductVariants } from "./_components/product-variants"
import { generateVariantsFromOptions, normalizeOptions } from "./_components/variant-utils"

type Product = products.Product
type MediaFile = media.MediaFile
type ProductOption = products.ProductOption
type ProductVariant = products.ProductVariant

export default function ProductEditPage() {
  const { data: session, isPending } = authClient.useSession()
  const router = useRouter()
  const params = useParams()
  const locale = params.locale as string
  const shopId = params.shopId as string
  const productId = params.productId as string
  const t = useTranslations('ProductEdit')

  const [product, setProduct] = useState<Product | null>(null)
  const [loading, setLoading] = useState(true)
  const [aiStreaming, setAiStreaming] = useState(false)
  const [images, setImages] = useState<MediaFile[]>([])
  const [loadingImages, setLoadingImages] = useState(false)

  useEffect(() => {
    window.dispatchEvent(new CustomEvent('chat-context-update', {
      detail: { type: 'product_editor', product_id: productId }
    }))
    return () => {
      window.dispatchEvent(new CustomEvent('chat-context-update', { detail: undefined }))
    }
  }, [productId])

  const [formData, setFormData] = useState({
    title: "",
    slug: "",
    description: "",
    vendor: "",
    product_type: "",
    status: "draft" as products.ProductStatus,
    tags: [] as string[],
    options: [] as ProductOption[],
    variants: [] as ProductVariant[]
  })

  const encoreClient = new Client(Local, {
    auth: () => session?.session.token || ""
  })

  useEffect(() => {
    if (!isPending && !session) {
      router.push(`/${locale}`)
    } else if (session) {
      fetchProduct()
    }
  }, [session, isPending, router, locale, productId])

  // When the AI updates this product via chat, refetch so form shows AI changes and auto-save does not overwrite them
  useEffect(() => {
    const onEntityUpdated = (e: CustomEvent<{ entity: string; id: string }>) => {
      if (e.detail?.entity === 'product' && e.detail?.id === productId) {
        fetchProduct()
      }
    }
    window.addEventListener('chat-entity-updated', onEntityUpdated as EventListener)
    return () => window.removeEventListener('chat-entity-updated', onEntityUpdated as EventListener)
  }, [productId])

  const fetchProduct = async () => {
    try {
      const data = await encoreClient.products.GetProduct(productId)

      const options = data.options || []
      const variants = data.variants || []

      // Always synchronize variants with options to filter out incomplete/duplicate ones from DB
      const initialVariants = generateVariantsFromOptions(options, variants)

      // Normalize options to ensure they have empty fields for UI without triggering auto-save
      const normalizedOptions = normalizeOptions(options)

      // Sync the "original" product state with normalized data to prevent auto-save from detecting a "change" 
      // immediately after loading (since formData will contain these empty fields/synced variants).
      const syncedProduct = {
        ...data,
        options: normalizedOptions,
        variants: initialVariants
      }
      setProduct(syncedProduct)

      // Delete duplicate variants from database
      const validVariantIds = new Set(initialVariants.map(v => v.id))
      const duplicateVariants = variants.filter(v => !validVariantIds.has(v.id))

      if (duplicateVariants.length > 0) {
        console.log('🗑️ [CLEANUP] Deleting duplicate variants:', duplicateVariants.map(v => v.title))
        await Promise.all(
          duplicateVariants.map(v => encoreClient.products.DeleteVariant(v.id).catch(err =>
            console.error(`Failed to delete variant ${v.id}:`, err)
          ))
        )
      }

      setFormData({
        title: data.title,
        slug: data.slug || "",
        description: data.description || "",
        vendor: data.vendor || "",
        product_type: data.product_type || "",
        status: data.status,
        tags: data.tags || [],
        options: normalizedOptions,
        variants: initialVariants
      })

      if (data.image_ids && data.image_ids.length > 0) {
        await fetchImages(data.image_ids)
      }
    } catch (err) {
      console.error(err)
      router.push(`/${locale}/dashboard/${shopId}`)
    } finally {
      setLoading(false)
    }
  }

  const fetchImages = async (imageIds: string[]) => {
    setLoadingImages(true)
    try {
      const imagePromises = imageIds.map(id =>
        encoreClient.media.GetMedia(id)
      )
      const loadedImages = await Promise.all(imagePromises)
      setImages(loadedImages)
    } catch (err) {
      console.error('Failed to load images:', err)
    } finally {
      setLoadingImages(false)
    }
  }

  useEffect(() => {
    const onStreamStart = () => setAiStreaming(true)
    const onStreamDone = () => setAiStreaming(false)
    window.addEventListener('chat-stream-start', onStreamStart)
    window.addEventListener('chat-stream-done', onStreamDone)
    return () => {
      window.removeEventListener('chat-stream-start', onStreamStart)
      window.removeEventListener('chat-stream-done', onStreamDone)
    }
  }, [])

  const handleAutoSave = useCallback(async () => {
    if (!product || !formData.title || loading || aiStreaming) return

    // Helper to compare objects ignoring timestamps and internal IDs
    const isSame = (a: any, b: any) => {
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      const scrub = (obj: any): any => {
        if (!obj || typeof obj !== 'object') return obj;

        // Handle arrays
        if (Array.isArray(obj)) {
          return obj.map(scrub);
        }

        const newObj = { ...obj };
        // Remove volatile fields
        delete newObj.created_at;
        delete newObj.updated_at;

        // Recursively scrub known nested structures
        if (newObj.values) newObj.values = newObj.values.map(scrub);
        if (newObj.option_values) newObj.option_values = newObj.option_values.map(scrub);

        return newObj;
      };

      const scrubbedA = scrub(a);
      const scrubbedB = scrub(b);
      return JSON.stringify(scrubbedA) === JSON.stringify(scrubbedB);
    };

    // Check product basic info
    const productChanged =
      formData.title !== product.title ||
      formData.slug !== (product.slug || "") ||
      formData.description !== (product.description || "") ||
      formData.vendor !== (product.vendor || "") ||
      formData.product_type !== (product.product_type || "") ||
      formData.status !== product.status ||
      JSON.stringify(formData.tags?.sort()) !== JSON.stringify((product.tags || []).sort()) ||
      JSON.stringify(images.map(img => img.id).sort()) !== JSON.stringify((product.image_ids || []).sort());

    const optionsChanged = !isSame(formData.options, product.options || []);
    const variantsChanged = !isSame(formData.variants, product.variants || []);

    if (!productChanged && !optionsChanged && !variantsChanged) {
      return;
    }

    // Identify exactly what changed for logging and targeted updates
    const changedOptions = formData.options.filter(opt => {
      const original = product.options?.find(o => o.id === opt.id);
      return !original || !isSame(opt, original);
    });

    const changedVariants = formData.variants.filter(v => {
      const original = product.variants?.find(ov => ov.id === v.id);
      return !original || !isSame(v, original);
    });

    console.log("💾 [AUTOSAVE] Saving changes:", {
      product: productChanged,
      options: changedOptions.length,
      variants: changedVariants.length
    });

    try {
      // 1. Update basic product info if changed
      if (productChanged) {
        await encoreClient.products.UpdateProduct(productId, {
          title: formData.title,
          description: formData.description,
          slug: formData.slug.trim() || (product.slug ?? ''),
          status: formData.status,
          vendor: formData.vendor,
          product_type: formData.product_type,
          tags: formData.tags,
          image_ids: images.map(img => img.id)
        })
      }

      // 2. Handle options persistence - only for changed options
      let needsRefetch = false
      const currentOptions = [...formData.options]

      for (const option of changedOptions) {
        const optionIndex = formData.options.findIndex(o => o.id === option.id);
        const validValues = option.values?.filter(v => v.value.trim()) || []

        if (option.id.startsWith('temp-')) {
          const resp = await encoreClient.products.CreateOption(productId, {
            product_id: productId,
            name: option.name,
            position: option.position,
            values: validValues.map(v => ({
              value: v.value,
              image_ids: v.image_ids || []
            }))
          })
          currentOptions[optionIndex] = resp.option!
          needsRefetch = true
        } else {
          const updatedOption = await encoreClient.products.UpdateOption(option.id, {
            name: option.name,
            position: option.position,
            values: validValues.map(v => ({
              value: v.value,
              image_ids: v.image_ids || []
            }))
          })
          currentOptions[optionIndex] = updatedOption
        }
      }

      // 3. Handle variants persistence - only for changed variants
      if (!needsRefetch) {
        const validOptionsCount = currentOptions.filter(opt =>
          opt.values && opt.values.length > 0
        ).length

        for (const variant of changedVariants) {
          if (!variant.option_values || variant.option_values.length !== validOptionsCount) {
            continue
          }

          const validOptionValueIds: string[] = []
          let hasTempId = false

          variant.option_values?.forEach(ov => {
            if (ov.id.startsWith('temp-') || ov.id.startsWith('empty-')) {
              const parentOption = currentOptions.find(o => o.name === formData.options.find(opt => opt.values?.some(v => v.id === ov.id))?.name)
              const realValue = parentOption?.values?.find(v => v.value === ov.value)
              if (realValue && !realValue.id.startsWith('empty-')) {
                validOptionValueIds.push(realValue.id)
              } else {
                hasTempId = true
              }
            } else {
              validOptionValueIds.push(ov.id)
            }
          })

          if (hasTempId || validOptionValueIds.length !== validOptionsCount) {
            continue
          }

          if (variant.id.startsWith('temp-')) {
            await encoreClient.products.CreateVariant(productId, {
              product_id: productId,
              title: variant.title,
              sku: variant.sku || "",
              barcode: variant.barcode || "",
              price: variant.price || 0,
              compare_at_price: variant.compare_at_price || 0,
              cost_per_item: variant.cost_per_item || 0,
              inventory_quantity: variant.inventory_quantity || 0,
              weight: variant.weight || 0,
              weight_unit: variant.weight_unit || "kg",
              requires_shipping: variant.requires_shipping || false,
              is_taxable: variant.is_taxable || false,
              position: variant.position || 0,
              option_value_ids: validOptionValueIds,
              image_ids: variant.image_ids || []
            })
          } else {
            await encoreClient.products.UpdateVariant(variant.id, {
              title: variant.title || "",
              sku: variant.sku || "",
              barcode: variant.barcode || "",
              price: typeof variant.price === 'number' ? variant.price : 0,
              compare_at_price: variant.compare_at_price || 0,
              cost_per_item: variant.cost_per_item || 0,
              inventory_quantity: typeof variant.inventory_quantity === 'number' ? variant.inventory_quantity : 0,
              weight: variant.weight || 0,
              weight_unit: variant.weight_unit || "kg",
              requires_shipping: variant.requires_shipping || false,
              is_taxable: variant.is_taxable || false,
              position: variant.position || 0,
              option_value_ids: validOptionValueIds,
              image_ids: variant.image_ids || []
            })
          }
        }
      }

      // 4. Final sync
      const refreshed = await encoreClient.products.GetProduct(productId)
      const refreshedOptions = refreshed.options || []
      const refreshedVariants = refreshed.variants || []
      const normalizedOptions = normalizeOptions(refreshedOptions)
      const syncedVariants = generateVariantsFromOptions(normalizedOptions, refreshedVariants)

      const syncedProduct = {
        ...refreshed,
        options: normalizedOptions,
        variants: syncedVariants
      }
      setProduct(syncedProduct)

      setFormData(prev => ({
        ...prev,
        options: normalizedOptions,
        variants: syncedVariants
      }))
    } catch (err) {
      console.error('Auto-save failed:', err)
      throw err
    }
  }, [productId, product, formData, images, loading, encoreClient, aiStreaming])

  const { status: autoSaveStatus } = useAutoSave({
    data: formData,
    onSave: handleAutoSave,
    delay: 1500,
    enabled: !!product && !!formData.title && !loading && !aiStreaming
  })

  const updateFormField = (field: string, value: any) => {
    console.log(`📝 [FORM] Updating field "${field}":`, value);
    setFormData(prev => ({ ...prev, [field]: value }))
  }

  const handleVariantsGenerate = (newOptions?: ProductOption[]) => {
    const optionsToUse = newOptions || formData.options
    const newVariants = generateVariantsFromOptions(optionsToUse, formData.variants)
    setFormData(prev => ({ ...prev, options: optionsToUse, variants: newVariants }))
  }

  const handleImageUpload = (media: MediaFile) => {
    setImages(prev => [...prev, media])
    updateFormField('image_ids', [...images.map(img => img.id), media.id])
  }

  const handleImageReorder = (newImages: MediaFile[]) => {
    setImages(newImages)
    updateFormField('image_ids', newImages.map(img => img.id))
  }

  const handleImageRemove = async (mediaId: string) => {
    try {
      await encoreClient.media.DeleteMedia(mediaId)
      setImages(prev => prev.filter(img => img.id !== mediaId))
    } catch (err) {
      console.error(err)
    }
  }

  if (isPending || loading) {
    return (
      <div className="flex h-[calc(100vh-64px)] items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-primary" />
      </div>
    )
  }

  if (!product) {
    return null
  }

  return (
    <div className="container mx-auto py-6 px-4 max-w-7xl">
      <div className="mb-6">
        <Button
          variant="ghost"
          onClick={() => router.push(`/${locale}/dashboard/${shopId}`)}
          className="mb-4"
        >
          <ArrowLeft className="h-4 w-4 mr-2" />
          Back to Shop
        </Button>

        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold tracking-tight">Edit Product</h1>
            <p className="text-muted-foreground">Manage all aspects of your product</p>
          </div>

          <AutoSaveIndicator status={autoSaveStatus} />
        </div>
      </div>

      <div className="max-w-5xl">
        <div className="space-y-8">
          <div>
            <ProductBasicInfo
              formData={{
                title: formData.title,
                slug: formData.slug,
                description: formData.description,
                vendor: formData.vendor,
                product_type: formData.product_type,
                status: formData.status
              }}
              onChange={updateFormField}
            />
          </div>

          <Separator className="my-8" />

          <div>
            <h2 className="text-sm font-medium mb-4 text-muted-foreground uppercase tracking-wider">Product Images</h2>
            <div className="space-y-4">
              {session?.session.token && (
                <ImageUpload
                  shopId={shopId}
                  token={session.session.token}
                  onUploadComplete={handleImageUpload}
                />
              )}

              {loadingImages ? (
                <div className="flex items-center justify-center py-8">
                  <Loader2 className="h-6 w-6 animate-spin" />
                </div>
              ) : (
                <ImageGallery
                  images={images}
                  onRemove={handleImageRemove}
                  onReorder={handleImageReorder}
                />
              )}
            </div>
          </div>

          <Separator className="my-8" />

          <div>
            <ProductTags
              tags={formData.tags}
              onChange={(tags) => updateFormField('tags', tags)}
            />
          </div>

          <Separator className="my-8" />

          <div>
            <ProductOptions
              options={formData.options}
              onChange={(options) => updateFormField('options', options)}
              onVariantsGenerate={handleVariantsGenerate}
            />
          </div>

          <Separator className="my-8" />

          <div>
            {session?.session.token && (
              <ProductVariants
                variants={formData.variants}
                options={formData.options}
                onChange={(variants) => updateFormField('variants', variants)}
                shopId={shopId}
                token={session.session.token}
              />
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
