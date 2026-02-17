"use client"

import { useState, useRef, useEffect, Fragment } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Image as ImageIcon, Upload, Filter, X, Copy, Trash2 } from "lucide-react"
import type { products, media } from "@/lib/client"
import Client, { Local } from "@/lib/client"
import { inheritVariantImages } from "./variant-utils"

type ProductVariant = products.ProductVariant
type MediaFile = media.MediaFile
type ProductOption = products.ProductOption

interface ProductVariantsProps {
  variants: ProductVariant[]
  options: ProductOption[]
  onChange: (variants: ProductVariant[]) => void
  shopId: string
  token: string
}

export function ProductVariants({ variants, options, onChange, shopId, token }: ProductVariantsProps) {
  const [variantImages, setVariantImages] = useState<Record<string, MediaFile[]>>({})
  const [uploadingImages, setUploadingImages] = useState<Record<string, boolean>>({})
  const [uploadProgress, setUploadProgress] = useState<Record<string, number>>({})
  const [groupByOptionId, setGroupByOptionId] = useState<string | null>(null)
  const [hasInitializedGrouping, setHasInitializedGrouping] = useState(false)
  const fileInputRefs = useRef<Record<string, HTMLInputElement>>({})
  const variantsRef = useRef(variants)
  variantsRef.current = variants

  const encoreClient = new Client(Local, {
    auth: () => token
  })

  // Load images for variants that have them
  useEffect(() => {
    const loadImages = async () => {
      const imageMap: Record<string, MediaFile[]> = {}
      
      for (const variant of variants) {
        if (variant.image_ids && variant.image_ids.length > 0) {
          const currentImages = variantImages[variant.id] || []
          const currentIds = currentImages.map(img => img.id).join(',')
          const newIds = variant.image_ids.join(',')
          
          // Only reload if image_ids changed
          if (currentIds !== newIds) {
            try {
              const images = await Promise.all(
                variant.image_ids.map(id => encoreClient.media.GetMedia(id))
              )
              imageMap[variant.id] = images
            } catch (err) {
              console.error(`Failed to load images for variant ${variant.id}:`, err)
              imageMap[variant.id] = currentImages
            }
          } else {
            imageMap[variant.id] = currentImages
          }
        }
      }

      setVariantImages(imageMap)
    }
    loadImages()
  }, [variants])

  // Get unique options that have valid names and values for grouping
  const groupableOptions = options.filter(opt => 
    opt.name.trim() !== "" && 
    opt.values && 
    opt.values.some(v => v.value.trim() !== "")
  )

  // Set default grouping to first option on initial load
  useEffect(() => {
    if (!hasInitializedGrouping && groupableOptions.length > 0 && !groupByOptionId) {
      setGroupByOptionId(groupableOptions[0].id)
      setHasInitializedGrouping(true)
    }
  }, [groupableOptions, groupByOptionId, hasInitializedGrouping])

  // Group variants based on selected option
  const groupedVariants = (() => {
    if (!groupByOptionId || groupByOptionId === "none") {
      return { "": variants }
    }

    const groups: Record<string, ProductVariant[]> = {}
    const selectedOption = options.find(o => o.id === groupByOptionId)
    
    if (!selectedOption) return { "": variants }

    variants.forEach(v => {
      const optionValue = v.option_values?.find(ov => ov.option_id === groupByOptionId)
      const groupKey = optionValue?.value || "Unassigned"
      if (!groups[groupKey]) groups[groupKey] = []
      groups[groupKey].push(v)
    })

    return groups
  })()

  const updateVariant = (index: number, field: keyof ProductVariant, value: any) => {
    const updated = [...variants]
    updated[index] = { ...updated[index], [field]: value }
    onChange(updated)
  }

  const handleImageUpload = (variantId: string, media: MediaFile, replaceIndex?: number) => {
    const variantIndex = variants.findIndex(v => v.id === variantId)
    if (variantIndex !== -1) {
      const updated = [...variants]
      const currentIds = updated[variantIndex].image_ids || []
      const currentImages = variantImages[variantId] || []

      if (replaceIndex !== undefined && currentIds[replaceIndex]) {
        const nextIds = [...currentIds]
        const nextImages = [...currentImages]
        nextIds[replaceIndex] = media.id
        nextImages[replaceIndex] = media

        updated[variantIndex] = {
          ...updated[variantIndex],
          image_ids: nextIds
        }

        setVariantImages(prev => ({
          ...prev,
          [variantId]: nextImages
        }))
      } else {
        updated[variantIndex] = {
          ...updated[variantIndex],
          image_ids: [...currentIds, media.id]
        }

        setVariantImages(prev => ({
          ...prev,
          [variantId]: [...(prev[variantId] || []), media]
        }))
      }
      
      onChange(updated)
    }
  }

  const handleImageUploadClick = async (variantId: string, replaceIndex?: number) => {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = 'image/*'
    input.multiple = true
    input.onchange = async (e) => {
        const fileList = (e.target as HTMLInputElement).files
        if (!fileList || fileList.length === 0) return
        const files = Array.from(fileList)
        const toUpload = replaceIndex !== undefined ? files.slice(0, 1) : files
        setUploadingImages(prev => ({ ...prev, [variantId]: true }))
        setUploadProgress(prev => ({ ...prev, [variantId]: 0 }))

        try {
          const uploadedMedia: MediaFile[] = []
          for (let i = 0; i < toUpload.length; i++) {
            const file = toUpload[i]
            const progressBase = (i / toUpload.length) * 100
            const progressSpan = 100 / toUpload.length
            setUploadProgress(prev => ({ ...prev, [variantId]: Math.round(progressBase + 0.1 * progressSpan) }))
            const uploadUrlResponse = await encoreClient.media.CreateUploadURL({
              shop_id: shopId,
              filename: file.name,
              mime_type: file.type,
              file_size: file.size
            })
            setUploadProgress(prev => ({ ...prev, [variantId]: Math.round(progressBase + 0.35 * progressSpan) }))
            const uploadResponse = await fetch(uploadUrlResponse.upload_url, {
              method: 'PUT',
              body: file,
              headers: { 'Content-Type': file.type }
            })
            if (!uploadResponse.ok) throw new Error('Storage upload failed')
            setUploadProgress(prev => ({ ...prev, [variantId]: Math.round(progressBase + 0.7 * progressSpan) }))
            const completeResponse = await encoreClient.media.CompleteUpload({
              session_id: uploadUrlResponse.session_id,
              alt_text: file.name,
              original_filename: file.name
            })
            setUploadProgress(prev => ({ ...prev, [variantId]: Math.round(progressBase + progressSpan) }))

            if (replaceIndex !== undefined) {
              const existingImages = variantImages[variantId] || []
              const oldMediaId = existingImages[replaceIndex]?.id
              handleImageUpload(variantId, completeResponse.media, replaceIndex)
              if (oldMediaId) {
                await encoreClient.media.DeleteMedia(oldMediaId)
              }
            } else {
              uploadedMedia.push(completeResponse.media)
            }
          }
          if (uploadedMedia.length > 0) {
            const currentVariants = variantsRef.current
            const variantIndex = currentVariants.findIndex(v => v.id === variantId)
            if (variantIndex !== -1) {
              const updated = [...currentVariants]
              const currentIds = updated[variantIndex].image_ids || []
              const newIds = [...currentIds, ...uploadedMedia.map(m => m.id)]
              updated[variantIndex] = {
                ...updated[variantIndex],
                image_ids: newIds
              }
              setVariantImages(prev => ({
                ...prev,
                [variantId]: [...(prev[variantId] || []), ...uploadedMedia]
              }))
              onChange(updated)
            }
          }
        } catch (err) {
          console.error('Failed to upload variant image:', err)
        } finally {
          setTimeout(() => {
            setUploadingImages(prev => ({ ...prev, [variantId]: false }))
            setUploadProgress(prev => ({ ...prev, [variantId]: 0 }))
          }, 500)
        }
        input.value = ''
      }
    input.click()
  }

  const handleImageRemove = async (variantId: string, imageIndex: number) => {
    const variantIndex = variants.findIndex(v => v.id === variantId)
    if (variantIndex === -1) return

    const updated = [...variants]
    const currentIds = updated[variantIndex].image_ids || []
    const currentImages = variantImages[variantId] || []
    const mediaId = currentIds[imageIndex]

    updated[variantIndex] = {
      ...updated[variantIndex],
      image_ids: currentIds.filter((_, idx) => idx !== imageIndex)
    }

    setVariantImages(prev => ({
      ...prev,
      [variantId]: currentImages.filter((_, idx) => idx !== imageIndex)
    }))

    onChange(updated)

    if (mediaId) {
      try {
        await encoreClient.media.DeleteMedia(mediaId)
      } catch (err) {
        console.error('Failed to delete variant image:', err)
      }
    }
  }

  const handleApplyImagesToGroup = (variantId: string, groupName: string) => {
    const sourceVariant = variants.find(v => v.id === variantId)
    if (!sourceVariant || !groupByOptionId) return
    const sourceImageIds = sourceVariant.image_ids || []
    const sourceImages = variantImages[variantId] || []
    const groupVariants = (groupedVariants[groupName] || []).filter(v => v.id !== variantId)
    if (groupVariants.length === 0) return

    const updated = variants.map(v => {
      if (!groupVariants.some(gv => gv.id === v.id)) return v
      return { ...v, image_ids: [...sourceImageIds] }
    })
    const newImageMap = { ...variantImages }
    for (const v of groupVariants) {
      newImageMap[v.id] = [...sourceImages]
    }
    setVariantImages(newImageMap)
    onChange(updated)
  }

  const handleClearImagesInGroup = (groupName: string) => {
    const groupVariants = groupedVariants[groupName] || []
    if (groupVariants.length === 0) return
    const ids = new Set(groupVariants.map(v => v.id))
    const updated = variants.map(v =>
      ids.has(v.id) ? { ...v, image_ids: [] } : v
    )
    const newImageMap = { ...variantImages }
    for (const v of groupVariants) {
      newImageMap[v.id] = []
    }
    setVariantImages(newImageMap)
    onChange(updated)
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold">Product Variants</h2>
          <p className="text-sm text-muted-foreground">
            Manage pricing, inventory, and images for each variant.
          </p>
        </div>
        
        <div className="flex items-center gap-2">
          <Select 
            value={groupByOptionId || "none"} 
            onValueChange={(val) => setGroupByOptionId(val === "none" ? null : val)}
          >
            <SelectTrigger className="w-[200px]">
              <Filter className="h-4 w-4 mr-2" />
              <SelectValue placeholder="Group by option..." />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="none">No Grouping</SelectItem>
              {groupableOptions.map(opt => (
                <SelectItem key={opt.id} value={opt.id}>Group by {opt.name}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>

      {variants.length === 0 ? (
        <div className="text-center py-12 text-muted-foreground border-2 border-dashed rounded-lg bg-muted/10">
          <ImageIcon className="h-12 w-12 mx-auto mb-3 opacity-20" />
          <p>No variants yet. Add options to generate them.</p>
        </div>
      ) : (
        <div className="border rounded-lg overflow-hidden shadow-sm">
          <Table>
            <TableHeader className="bg-muted/50">
              <TableRow>
                <TableHead className="w-[220px]">Variant</TableHead>
                <TableHead className="w-[140px]">Price</TableHead>
                <TableHead className="w-[140px]">SKU</TableHead>
                <TableHead className="w-[100px]">Stock</TableHead>
                <TableHead className="w-[140px]">Barcode</TableHead>
                <TableHead className="w-[80px] text-center">Image</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {Object.entries(groupedVariants).map(([groupName, groupVariants]) => (
                <Fragment key={groupName}>
                  {groupName && (
                    <TableRow className="bg-muted/30 hover:bg-muted/30 border-y">
                      <TableCell colSpan={6} className="py-2 px-4">
                        <div className="flex items-center justify-between">
                          <Badge variant="outline" className="font-semibold uppercase tracking-wider text-[10px] bg-background text-primary">
                            {groupName}
                          </Badge>
                          {(groupVariants.some(v => (variantImages[v.id] || []).length > 0)) && (
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className="h-8 text-muted-foreground hover:text-destructive"
                              title={`Remove images from all ${groupName} variants`}
                              onClick={() => handleClearImagesInGroup(groupName)}
                            >
                              <Trash2 className="h-4 w-4 mr-1" />
                              Clear images in group
                            </Button>
                          )}
                        </div>
                      </TableCell>
                    </TableRow>
                  )}
                  {groupVariants.map((variant) => {
                    const originalIndex = variants.findIndex(v => v.id === variant.id)
                    const images = variantImages[variant.id] || []
                    const mainImage = images[0]
                    const isUploading = uploadingImages[variant.id]
                    const progress = uploadProgress[variant.id] || 0

                    return (
                      <TableRow key={variant.id} className="hover:bg-muted/5 transition-colors">
                        <TableCell>
                          <div className="space-y-1.5">
                            <div className="font-medium text-sm">{variant.title || "Untitled"}</div>
                            {variant.option_values && variant.option_values.length > 0 && (
                              <div className="flex gap-1 flex-wrap">
                                {variant.option_values.map((ov) => (
                                  <Badge key={ov.id} variant="secondary" className="text-[9px] px-1.5 py-0 h-4 font-normal">
                                    {ov.value}
                                  </Badge>
                                ))}
                              </div>
                            )}
                          </div>
                        </TableCell>
                        <TableCell>
                          <div className="relative">
                            <span className="absolute left-2.5 top-1/2 -translate-y-1/2 text-muted-foreground text-xs">$</span>
                            <Input
                              type="number"
                              step="0.01"
                              value={variant.price || ""}
                              onChange={(e) => updateVariant(originalIndex, "price", parseFloat(e.target.value) || 0)}
                              placeholder="0.00"
                              className="h-9 pl-6 text-sm"
                            />
                          </div>
                        </TableCell>
                        <TableCell>
                          <Input
                            value={variant.sku || ""}
                            onChange={(e) => updateVariant(originalIndex, "sku", e.target.value)}
                            placeholder="SKU"
                            className="h-9 text-sm"
                          />
                        </TableCell>
                        <TableCell>
                          <Input
                            type="number"
                            value={variant.inventory_quantity || 0}
                            onChange={(e) => updateVariant(originalIndex, "inventory_quantity", parseInt(e.target.value) || 0)}
                            placeholder="0"
                            className="h-9 text-sm"
                          />
                        </TableCell>
                        <TableCell>
                          <Input
                            value={variant.barcode || ""}
                            onChange={(e) => updateVariant(originalIndex, "barcode", e.target.value)}
                            placeholder="Barcode"
                            className="h-9 text-sm"
                          />
                        </TableCell>
                        <TableCell>
                          <div className="flex justify-center">
                            {isUploading ? (
                              <div className="relative h-10 w-10 flex items-center justify-center">
                                <svg className="h-full w-full -rotate-90">
                                  <circle
                                    cx="20"
                                    cy="20"
                                    r="16"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="3"
                                    className="text-muted"
                                  />
                                  <circle
                                    cx="20"
                                    cy="20"
                                    r="16"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="3"
                                    strokeDasharray={100.5}
                                    strokeDashoffset={100.5 - (100.5 * progress) / 100}
                                    className="text-primary transition-all duration-300 ease-in-out"
                                  />
                                </svg>
                                <span className="absolute text-[9px] font-bold">{progress}%</span>
                              </div>
                            ) : (
                              <div className="flex items-center gap-1">
                                {images.map((image, imageIndex) => (
                                  <div
                                    key={image.id}
                                    className="relative h-10 w-10 rounded-md border shadow-sm overflow-hidden group/img"
                                  >
                                    <img
                                      src={image.url}
                                      alt={variant.title}
                                      className="h-full w-full object-cover"
                                    />
                                    <div className="absolute inset-0 bg-black/50 flex items-center justify-center gap-1 opacity-0 group-hover/img:opacity-100 transition-opacity">
                                      <button
                                        onClick={() => handleImageUploadClick(variant.id, imageIndex)}
                                        className="h-6 w-6 rounded-full bg-white/90 text-slate-900 flex items-center justify-center"
                                      >
                                        <Upload className="h-3 w-3" />
                                      </button>
                                      <button
                                        onClick={() => handleImageRemove(variant.id, imageIndex)}
                                        className="h-6 w-6 rounded-full bg-white/90 text-slate-900 flex items-center justify-center"
                                      >
                                        <X className="h-3 w-3" />
                                      </button>
                                    </div>
                                  </div>
                                ))}
                                <Button
                                  size="icon"
                                  variant="ghost"
                                  className="h-10 w-10 border border-dashed rounded-md bg-muted/20 hover:bg-muted/40 hover:border-primary/50 transition-all"
                                  onClick={() => handleImageUploadClick(variant.id)}
                                >
                                  <Upload className="h-4 w-4 text-muted-foreground" />
                                </Button>
                                {groupName && images.length > 0 && (
                                  <Button
                                    size="icon"
                                    variant="ghost"
                                    className="h-10 w-10 shrink-0"
                                    title={`Apply these images to all ${groupName} variants`}
                                    onClick={() => handleApplyImagesToGroup(variant.id, groupName)}
                                  >
                                    <Copy className="h-4 w-4 text-muted-foreground" />
                                  </Button>
                                )}
                              </div>
                            )}
                          </div>
                        </TableCell>
                      </TableRow>
                    )
                  })}
                </Fragment>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  )
}
