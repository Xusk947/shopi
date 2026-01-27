"use client"

import { useState, useEffect } from "react"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Loader2 } from "lucide-react"
import type { products, media } from "@/lib/client"
import { ImageUpload, ImageGallery } from "@/components/image-upload"
import Client, { Local } from "@/lib/client"

type ProductVariant = products.ProductVariant
type MediaFile = media.MediaFile

interface VariantEditDialogProps {
  variant: ProductVariant
  open: boolean
  onClose: () => void
  onSave: (variant: ProductVariant) => void
  shopId: string
  token: string
}

export function VariantEditDialog({ variant, open, onClose, onSave, shopId, token }: VariantEditDialogProps) {
  const [editedVariant, setEditedVariant] = useState<ProductVariant>(variant)
  const [images, setImages] = useState<MediaFile[]>([])
  const [loadingImages, setLoadingImages] = useState(false)

  const encoreClient = new Client(Local, {
    auth: () => token
  })

  useEffect(() => {
    setEditedVariant(variant)
    loadImages()
  }, [variant])

  const loadImages = async () => {
    if (variant.image_ids && variant.image_ids.length > 0) {
      setLoadingImages(true)
      try {
        const loadedImages = await Promise.all(
          variant.image_ids.map(id => encoreClient.media.GetMedia(id))
        )
        setImages(loadedImages)
      } catch (err) {
        console.error("Failed to load images:", err)
      } finally {
        setLoadingImages(false)
      }
    }
  }

  const updateField = (field: keyof ProductVariant, value: any) => {
    setEditedVariant({ ...editedVariant, [field]: value })
  }

  const handleImageUpload = (media: MediaFile) => {
    setImages(prev => [...prev, media])
    setEditedVariant({
      ...editedVariant,
      image_ids: [...(editedVariant.image_ids || []), media.id]
    })
  }

  const handleImageRemove = async (mediaId: string) => {
    try {
      await encoreClient.media.DeleteMedia(mediaId)
      setImages(prev => prev.filter(img => img.id !== mediaId))
      setEditedVariant({
        ...editedVariant,
        image_ids: (editedVariant.image_ids || []).filter(id => id !== mediaId)
      })
    } catch (err) {
      console.error("Failed to delete image:", err)
    }
  }

  const handleSave = () => {
    onSave(editedVariant)
  }

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="max-w-3xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Edit Variant</DialogTitle>
        </DialogHeader>

        <div className="space-y-6 py-4">
          <div className="space-y-2">
            <Label htmlFor="variant-title">Title *</Label>
            <Input
              id="variant-title"
              value={editedVariant.title}
              onChange={(e) => updateField("title", e.target.value)}
              placeholder="Variant title"
            />
          </div>

          <div className="grid gap-4 md:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="sku">SKU</Label>
              <Input
                id="sku"
                value={editedVariant.sku || ""}
                onChange={(e) => updateField("sku", e.target.value)}
                placeholder="Stock keeping unit"
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="barcode">Barcode</Label>
              <Input
                id="barcode"
                value={editedVariant.barcode || ""}
                onChange={(e) => updateField("barcode", e.target.value)}
                placeholder="Barcode"
              />
            </div>
          </div>

          <div className="space-y-4">
            <h3 className="font-semibold">Pricing</h3>
            <div className="grid gap-4 md:grid-cols-3">
              <div className="space-y-2">
                <Label htmlFor="price">Price *</Label>
                <Input
                  id="price"
                  type="number"
                  step="0.01"
                  value={editedVariant.price || ""}
                  onChange={(e) => updateField("price", parseFloat(e.target.value) || 0)}
                  placeholder="0.00"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="compare_at_price">Compare at Price</Label>
                <Input
                  id="compare_at_price"
                  type="number"
                  step="0.01"
                  value={editedVariant.compare_at_price || ""}
                  onChange={(e) => updateField("compare_at_price", parseFloat(e.target.value) || 0)}
                  placeholder="0.00"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="cost_per_item">Cost per Item</Label>
                <Input
                  id="cost_per_item"
                  type="number"
                  step="0.01"
                  value={editedVariant.cost_per_item || ""}
                  onChange={(e) => updateField("cost_per_item", parseFloat(e.target.value) || 0)}
                  placeholder="0.00"
                />
              </div>
            </div>
          </div>

          <div className="space-y-4">
            <h3 className="font-semibold">Inventory</h3>
            <div className="space-y-2">
              <Label htmlFor="inventory_quantity">Quantity</Label>
              <Input
                id="inventory_quantity"
                type="number"
                value={editedVariant.inventory_quantity || 0}
                onChange={(e) => updateField("inventory_quantity", parseInt(e.target.value) || 0)}
                placeholder="0"
              />
            </div>
          </div>

          <div className="space-y-4">
            <h3 className="font-semibold">Shipping</h3>
            <div className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="weight">Weight</Label>
                <Input
                  id="weight"
                  type="number"
                  step="0.01"
                  value={editedVariant.weight || ""}
                  onChange={(e) => updateField("weight", parseFloat(e.target.value) || 0)}
                  placeholder="0.00"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="weight_unit">Weight Unit</Label>
                <Input
                  id="weight_unit"
                  value={editedVariant.weight_unit}
                  onChange={(e) => updateField("weight_unit", e.target.value)}
                  placeholder="kg"
                />
              </div>
            </div>

            <div className="flex items-center space-x-2">
              <input
                type="checkbox"
                id="requires_shipping"
                checked={editedVariant.requires_shipping}
                onChange={(e) => updateField("requires_shipping", e.target.checked)}
                className="h-4 w-4"
              />
              <Label htmlFor="requires_shipping" className="cursor-pointer">
                This variant requires shipping
              </Label>
            </div>

            <div className="flex items-center space-x-2">
              <input
                type="checkbox"
                id="is_taxable"
                checked={editedVariant.is_taxable}
                onChange={(e) => updateField("is_taxable", e.target.checked)}
                className="h-4 w-4"
              />
              <Label htmlFor="is_taxable" className="cursor-pointer">
                Charge tax on this variant
              </Label>
            </div>
          </div>

          <div className="space-y-4">
            <h3 className="font-semibold">Images</h3>
            <ImageUpload
              shopId={shopId}
              token={token}
              onUploadComplete={handleImageUpload}
            />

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

        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            Cancel
          </Button>
          <Button onClick={handleSave}>
            Save Changes
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
