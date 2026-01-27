"use client"

import { useState, useEffect } from "react"
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Plus, Trash2, Image as ImageIcon } from "lucide-react"
import type { products, media } from "@/lib/client"
import { ImageUpload, ImageGallery } from "@/components/image-upload"
import Client, { Local } from "@/lib/client"

type ProductOption = products.ProductOption
type ProductOptionValue = products.ProductOptionValue
type MediaFile = media.MediaFile

interface OptionEditDialogProps {
  option: ProductOption
  open: boolean
  onClose: () => void
  onSave: (option: ProductOption) => void
  shopId: string
  token: string
}

export function OptionEditDialog({ option, open, onClose, onSave, shopId, token }: OptionEditDialogProps) {
  const [editedOption, setEditedOption] = useState<ProductOption>(option)
  const [valueImages, setValueImages] = useState<Record<string, MediaFile[]>>({})
  const [loadingImages, setLoadingImages] = useState<Record<string, boolean>>({})

  const encoreClient = new Client(Local, {
    auth: () => token
  })

  useEffect(() => {
    setEditedOption(option)
    loadAllImages()
  }, [option])

  const loadAllImages = async () => {
    const newValueImages: Record<string, MediaFile[]> = {}
    
    for (const value of option.values || []) {
      if (value.image_ids && value.image_ids.length > 0) {
        setLoadingImages(prev => ({ ...prev, [value.id]: true }))
        try {
          const images = await Promise.all(
            value.image_ids.map(id => encoreClient.media.GetMedia(id))
          )
          newValueImages[value.id] = images
        } catch (err) {
          console.error(`Failed to load images for value ${value.id}:`, err)
        } finally {
          setLoadingImages(prev => ({ ...prev, [value.id]: false }))
        }
      }
    }
    
    setValueImages(newValueImages)
  }

  const updateOptionName = (name: string) => {
    setEditedOption({ ...editedOption, name })
  }

  const addValue = () => {
    const newValue: ProductOptionValue = {
      id: `temp-value-${Date.now()}`,
      option_id: editedOption.id,
      value: "",
      position: (editedOption.values?.length || 0),
      image_ids: []
    }
    setEditedOption({
      ...editedOption,
      values: [...(editedOption.values || []), newValue]
    })
  }

  const updateValue = (index: number, field: keyof ProductOptionValue, value: any) => {
    const values = [...(editedOption.values || [])]
    values[index] = { ...values[index], [field]: value }
    setEditedOption({ ...editedOption, values })
  }

  const removeValue = (index: number) => {
    const valueId = editedOption.values?.[index]?.id
    if (valueId) {
      const newValueImages = { ...valueImages }
      delete newValueImages[valueId]
      setValueImages(newValueImages)
    }
    
    setEditedOption({
      ...editedOption,
      values: editedOption.values?.filter((_, i) => i !== index) || []
    })
  }

  const handleImageUpload = (valueId: string, media: MediaFile) => {
    setValueImages(prev => ({
      ...prev,
      [valueId]: [...(prev[valueId] || []), media]
    }))

    const valueIndex = editedOption.values?.findIndex(v => v.id === valueId)
    if (valueIndex !== undefined && valueIndex !== -1) {
      const values = [...(editedOption.values || [])]
      values[valueIndex] = {
        ...values[valueIndex],
        image_ids: [...(values[valueIndex].image_ids || []), media.id]
      }
      setEditedOption({ ...editedOption, values })
    }
  }

  const handleImageRemove = async (valueId: string, mediaId: string) => {
    try {
      await encoreClient.media.DeleteMedia(mediaId)
      
      setValueImages(prev => ({
        ...prev,
        [valueId]: (prev[valueId] || []).filter(img => img.id !== mediaId)
      }))

      const valueIndex = editedOption.values?.findIndex(v => v.id === valueId)
      if (valueIndex !== undefined && valueIndex !== -1) {
        const values = [...(editedOption.values || [])]
        values[valueIndex] = {
          ...values[valueIndex],
          image_ids: (values[valueIndex].image_ids || []).filter(id => id !== mediaId)
        }
        setEditedOption({ ...editedOption, values })
      }
    } catch (err) {
      console.error("Failed to delete image:", err)
    }
  }

  const handleSave = () => {
    onSave(editedOption)
  }

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent className="max-w-3xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>Edit Option</DialogTitle>
        </DialogHeader>

        <div className="space-y-6 py-4">
          <div className="space-y-2">
            <Label htmlFor="option-name">Option Name</Label>
            <Input
              id="option-name"
              value={editedOption.name}
              onChange={(e) => updateOptionName(e.target.value)}
              placeholder="e.g., Size, Color, Material"
            />
          </div>

          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <Label>Option Values</Label>
              <Button onClick={addValue} size="sm" variant="outline">
                <Plus className="h-4 w-4 mr-2" />
                Add Value
              </Button>
            </div>

            {editedOption.values && editedOption.values.length > 0 ? (
              <div className="space-y-4">
                {editedOption.values.map((value, index) => (
                  <div key={value.id} className="p-4 border rounded-lg space-y-4">
                    <div className="flex items-start gap-3">
                      <div className="flex-1">
                        <Label className="text-xs text-muted-foreground">Value</Label>
                        <Input
                          value={value.value}
                          onChange={(e) => updateValue(index, "value", e.target.value)}
                          placeholder="e.g., Small, Red, Cotton"
                          className="mt-1"
                        />
                      </div>
                      <Button
                        size="icon"
                        variant="ghost"
                        onClick={() => removeValue(index)}
                        className="mt-5"
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </div>

                    <div className="space-y-2">
                      <Label className="text-xs text-muted-foreground flex items-center gap-2">
                        <ImageIcon className="h-3 w-3" />
                        Images for this value
                      </Label>
                      
                      <ImageUpload
                        shopId={shopId}
                        token={token}
                        onUploadComplete={(media) => handleImageUpload(value.id, media)}
                      />

                      {valueImages[value.id] && valueImages[value.id].length > 0 && (
                        <ImageGallery
                          images={valueImages[value.id]}
                          onRemove={(mediaId) => handleImageRemove(value.id, mediaId)}
                        />
                      )}
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div className="text-center py-8 text-muted-foreground border-2 border-dashed rounded-lg">
                <p>No values yet. Click "Add Value" to create one.</p>
              </div>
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
