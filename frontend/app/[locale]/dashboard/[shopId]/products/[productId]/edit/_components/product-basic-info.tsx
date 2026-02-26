"use client"

import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

interface ProductBasicInfoProps {
  formData: {
    title: string
    slug: string
    description: string
    vendor: string
    product_type: string
    status: string
  }
  onChange: (field: string, value: string) => void
}

export function ProductBasicInfo({ formData, onChange }: ProductBasicInfoProps) {
  return (
    <div className="space-y-6">
      <div>

        <div className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="title">Title *</Label>
            <Input
              id="title"
              value={formData.title}
              onChange={(e) => onChange("title", e.target.value)}
              placeholder="Product title"
              autoFocus
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="slug">URL handle (slug)</Label>
            <Input
              id="slug"
              value={formData.slug}
              onChange={(e) => onChange("slug", e.target.value)}
              placeholder="product-url-handle"
              className="font-mono text-sm"
            />
            <p className="text-xs text-muted-foreground">
              Used in the product page URL. Only letters, numbers, and hyphens. Leave empty to auto-generate from title.
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="description">Description</Label>
            <Textarea
              id="description"
              value={formData.description}
              onChange={(e) => onChange("description", e.target.value)}
              placeholder="Product description"
              rows={4}
            />
          </div>

          <div className="grid gap-4 md:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="vendor">Vendor</Label>
              <Input
                id="vendor"
                value={formData.vendor}
                onChange={(e) => onChange("vendor", e.target.value)}
                placeholder="Vendor name"
              />
            </div>

            <div className="space-y-2">
              <Label htmlFor="product_type">Product Type</Label>
              <Input
                id="product_type"
                value={formData.product_type}
                onChange={(e) => onChange("product_type", e.target.value)}
                placeholder="e.g., Clothing, Electronics"
              />
            </div>
          </div>

          <div className="space-y-2">
            <Label htmlFor="status">Status</Label>
            <Select value={formData.status} onValueChange={(value: string) => onChange("status", value)}>
              <SelectTrigger id="status">
                <SelectValue placeholder="Select status" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="draft">Draft</SelectItem>
                <SelectItem value="active">Active</SelectItem>
                <SelectItem value="archived">Archived</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>
      </div>
    </div>
  )
}
