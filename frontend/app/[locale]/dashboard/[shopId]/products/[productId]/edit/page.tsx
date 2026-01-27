"use client"

import { useEffect, useState } from "react"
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
  const [images, setImages] = useState<MediaFile[]>([])
  const [loadingImages, setLoadingImages] = useState(false)
  
  const [formData, setFormData] = useState({
    title: "",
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

  const fetchProduct = async () => {
    try {
      const data = await encoreClient.products.GetProduct(productId)
      setProduct(data)
      
      const options = data.options || []
      const variants = data.variants || []
      
      // Always synchronize variants with options to filter out incomplete/duplicate ones from DB
      const initialVariants = generateVariantsFromOptions(options, variants)
      
      // Normalize options to ensure they have empty fields for UI without triggering auto-save
      const normalizedOptions = normalizeOptions(options)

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

  const handleAutoSave = async () => {
    if (!product || !formData.title || loading) return
    
    // Check if anything actually changed to avoid unnecessary API calls
    const productChanged = 
      formData.title !== product.title ||
      formData.description !== (product.description || "") ||
      formData.vendor !== (product.vendor || "") ||
      formData.product_type !== (product.product_type || "") ||
      formData.status !== product.status ||
      JSON.stringify(formData.tags) !== JSON.stringify(product.tags || []) ||
      JSON.stringify(images.map(img => img.id)) !== JSON.stringify(product.image_ids || []);

    const optionsChanged = JSON.stringify(formData.options) !== JSON.stringify(product.options || []);
    const variantsChanged = JSON.stringify(formData.variants) !== JSON.stringify(product.variants || []);

    if (!productChanged && !optionsChanged && !variantsChanged) {
      console.log("💾 [AUTOSAVE] No changes detected, skipping API calls");
      return;
    }

    try {
      // 1. Update basic product info
      await encoreClient.products.UpdateProduct(productId, {
        title: formData.title,
        description: formData.description,
        slug: product.slug,
        status: formData.status,
        vendor: formData.vendor,
        product_type: formData.product_type,
        tags: formData.tags,
        image_ids: images.map(img => img.id)
      })

      // 2. Handle options persistence
      let needsRefetch = false
      const currentOptions = [...formData.options]
      
      for (let i = 0; i < currentOptions.length; i++) {
        const option = currentOptions[i]
        const validValues = option.values?.filter(v => v.value.trim()) || []
        if (validValues.length === 0) continue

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
          // Update temp ID with real ID from the response
          currentOptions[i] = resp.option!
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
          currentOptions[i] = updatedOption
        }
      }

      // 3. Handle variants persistence
      // If we just created options, we must wait for the refetch to get real IDs for variant option values
      if (!needsRefetch) {
        // Count valid options to ensure variants are complete
        const validOptionsCount = currentOptions.filter(opt => 
          opt.values && opt.values.length > 0
        ).length
        
        for (let i = 0; i < formData.variants.length; i++) {
          const variant = formData.variants[i]
          
          // CRITICAL: Skip incomplete variants
          // A variant MUST have exactly one value for EACH option
          if (!variant.option_values || variant.option_values.length !== validOptionsCount) {
            console.warn(`Skipping incomplete variant: ${variant.title} (has ${variant.option_values?.length || 0} values, needs ${validOptionsCount})`)
            continue
          }
          
          // Map option values to their real IDs from currentOptions
          const validOptionValueIds: string[] = []
          let hasTempId = false

          variant.option_values?.forEach(ov => {
            if (ov.id.startsWith('temp-')) {
              // Find the real ID from currentOptions
              const parentOption = currentOptions.find(o => o.name === formData.options.find(opt => opt.values?.some(v => v.id === ov.id))?.name)
              const realValue = parentOption?.values?.find(v => v.value === ov.value)
              if (realValue) {
                validOptionValueIds.push(realValue.id)
              } else {
                hasTempId = true
              }
            } else {
              validOptionValueIds.push(ov.id)
            }
          })
          
          // Skip if we couldn't resolve all option value IDs
          if (hasTempId || validOptionValueIds.length !== validOptionsCount) {
            console.warn(`Skipping variant with unresolved IDs: ${variant.title}`)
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

      // 4. Final sync if needed
      if (needsRefetch) {
        const refreshed = await encoreClient.products.GetProduct(productId)
        setProduct(refreshed)
        
        const refreshedOptions = refreshed.options || []
        const refreshedVariants = refreshed.variants || []
        
        // Normalize options so the UI is consistent and doesn't trigger auto-save immediately
        const normalizedOptions = normalizeOptions(refreshedOptions)
        
        // Always synchronize variants with options to filter out duplicates/incomplete ones
        const syncedVariants = generateVariantsFromOptions(normalizedOptions, refreshedVariants)
        
        setFormData(prev => ({
          ...prev,
          options: normalizedOptions,
          variants: syncedVariants.length ? syncedVariants : prev.variants
        }))
      }
    } catch (err) {
      console.error('Auto-save failed:', err)
      throw err
    }
  }

  const { status: autoSaveStatus } = useAutoSave({
    data: formData,
    onSave: handleAutoSave,
    delay: 1500,
    enabled: !!product && !!formData.title
  })

  const updateFormField = (field: string, value: any) => {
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
          <div className="bg-card border rounded-lg p-6">
            <ProductBasicInfo
              formData={{
                title: formData.title,
                description: formData.description,
                vendor: formData.vendor,
                product_type: formData.product_type,
                status: formData.status
              }}
              onChange={updateFormField}
            />
          </div>

          <Separator />

          <div className="bg-card border rounded-lg p-6">
            <h2 className="text-lg font-semibold mb-4">Product Images</h2>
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
                />
              )}
            </div>
          </div>

          <Separator />

          <div className="bg-card border rounded-lg p-6">
            <ProductTags
              tags={formData.tags}
              onChange={(tags) => updateFormField('tags', tags)}
            />
          </div>

          <Separator />

          <div className="bg-card border rounded-lg p-6">
            <ProductOptions
              options={formData.options}
              onChange={(options) => updateFormField('options', options)}
              onVariantsGenerate={handleVariantsGenerate}
            />
          </div>

          <Separator />

          <div className="bg-card border rounded-lg p-6">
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
