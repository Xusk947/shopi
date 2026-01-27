"use client"

import { useEffect, useRef } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Plus, Trash2, X, GripVertical } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import type { products } from "@/lib/client"

type ProductOption = products.ProductOption
type ProductOptionValue = products.ProductOptionValue

interface ProductOptionsProps {
  options: ProductOption[]
  onChange: (options: ProductOption[]) => void
  onVariantsGenerate: (options?: ProductOption[]) => void
}

export function ProductOptions({ options, onChange, onVariantsGenerate }: ProductOptionsProps) {
  // Logic for automatically adding empty values has been moved to normalizeOptions 
  // and explicit user actions to prevent auto-save loops.

  const addOption = () => {
    const optionId = `temp-${Date.now()}`
    const emptyValue: ProductOptionValue = {
      id: `temp-value-${Date.now()}`,
      option_id: optionId,
      value: "",
      position: 0,
      image_ids: []
    }
    
    const newOption: ProductOption = {
      id: optionId,
      product_id: "",
      name: "",
      position: options.length,
      values: [emptyValue],
      created_at: new Date().toISOString()
    }
    onChange([...options, newOption])
  }

  const updateOption = (index: number, field: keyof ProductOption, value: any) => {
    const updated = [...options]
    updated[index] = { ...updated[index], [field]: value }
    onChange(updated)
    onVariantsGenerate(updated)
  }

  const removeOption = (index: number) => {
    const updated = options.filter((_, i) => i !== index)
    onChange(updated)
    onVariantsGenerate(updated)
  }

  const addValue = (optionIndex: number) => {
    const updated = [...options]
    const newValue: ProductOptionValue = {
      id: `temp-value-${Date.now()}`,
      option_id: updated[optionIndex].id,
      value: "",
      position: updated[optionIndex].values?.length || 0,
      image_ids: []
    }
    updated[optionIndex] = {
      ...updated[optionIndex],
      values: [...(updated[optionIndex].values || []), newValue]
    }
    onChange(updated)
  }

  const updateValue = (optionIndex: number, valueIndex: number, newValue: string) => {
    const updated = [...options]
    const values = [...(updated[optionIndex].values || [])]
    values[valueIndex] = { ...values[valueIndex], value: newValue }
    
    // Ensure there's always an empty field at the bottom
    const hasEmptyField = values.some((v, idx) => idx !== valueIndex && v.value.trim() === "")
    if (!hasEmptyField) {
      const newEmptyValue: ProductOptionValue = {
        id: `temp-value-${Date.now()}`,
        option_id: updated[optionIndex].id,
        value: "",
        position: values.length,
        image_ids: []
      }
      values.push(newEmptyValue)
    }
    
    updated[optionIndex] = { ...updated[optionIndex], values }
    onChange(updated)
    
    // Only regenerate variants if value is not empty
    if (newValue.trim()) {
      onVariantsGenerate(updated)
    }
  }

  const removeValue = (optionIndex: number, valueIndex: number) => {
    const updated = [...options]
    const values = (updated[optionIndex].values || []).filter((_, i) => i !== valueIndex)
    
    // Ensure at least one empty value remains
    if (values.length === 0 || values.every(v => v.value.trim())) {
      const newEmptyValue: ProductOptionValue = {
        id: `temp-value-${Date.now()}`,
        option_id: updated[optionIndex].id,
        value: "",
        position: values.length,
        image_ids: []
      }
      values.push(newEmptyValue)
    }
    
    updated[optionIndex] = { ...updated[optionIndex], values }
    onChange(updated)
    onVariantsGenerate(updated)
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold">Product Options</h2>
          <p className="text-sm text-muted-foreground">
            Add options like Size, Color, Material. Variants will be auto-generated.
          </p>
        </div>
        <Button onClick={addOption} size="sm" variant="outline">
          <Plus className="h-4 w-4 mr-2" />
          Add Option
        </Button>
      </div>

      {options.length === 0 ? (
        <div className="text-center py-8 text-muted-foreground border-2 border-dashed rounded-lg">
          <p>No options yet. Add options to automatically generate variants.</p>
        </div>
      ) : (
        <div className="space-y-3">
          {options.map((option, optionIndex) => (
            <div
              key={option.id}
              className="border rounded-lg bg-card"
            >
              <div className="flex items-start gap-3 p-4">
                <GripVertical className="h-5 w-5 text-muted-foreground mt-2 cursor-move" />
                
                <div className="flex-1 space-y-3">
                  <div className="flex items-center gap-3">
                    <div className="flex-1">
                      <Input
                        value={option.name}
                        onChange={(e) => updateOption(optionIndex, "name", e.target.value)}
                        placeholder="e.g., Size, Color, Material"
                        className="font-medium"
                      />
                    </div>
                  </div>

                  <div className="space-y-2 pt-2 border-t">
                    <Label className="text-sm">Values</Label>
                    
                    <div className="space-y-2">
                      {option.values && option.values.map((value, valueIndex) => (
                        <div key={value.id} className="flex items-center gap-2">
                          <Input
                            value={value.value}
                            onChange={(e) => updateValue(optionIndex, valueIndex, e.target.value)}
                            placeholder="e.g., Small, Red, Cotton"
                            className="flex-1"
                          />
                          {value.value.trim() && (
                            <Button
                              size="icon"
                              variant="ghost"
                              onClick={() => removeValue(optionIndex, valueIndex)}
                            >
                              <X className="h-4 w-4" />
                            </Button>
                          )}
                        </div>
                      ))}
                    </div>
                  </div>
                </div>

                <Button
                  size="icon"
                  variant="ghost"
                  onClick={() => removeOption(optionIndex)}
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
