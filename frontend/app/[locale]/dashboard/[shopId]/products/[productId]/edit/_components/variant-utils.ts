import type { products } from "@/lib/client"

type ProductOption = products.ProductOption
type ProductOptionValue = products.ProductOptionValue
type ProductVariant = products.ProductVariant

/**
 * Generates all possible variants from product options using cartesian product
 * Example: Color [Red, Blue] x Size [S, M] = 4 variants (Red/S, Red/M, Blue/S, Blue/M)
 * 
 * IMPORTANT: Every variant MUST have exactly one value for EACH option.
 * Incomplete variants (missing option values) are invalid and will be filtered out.
 */
export function generateVariantsFromOptions(
  options: ProductOption[],
  existingVariants: ProductVariant[]
): ProductVariant[] {
  // Step 1: Get valid options with non-empty values
  const validOptions = options
    .filter(opt => opt.name.trim() !== "")
    .filter(opt => opt.values && opt.values.length > 0)
    .map(opt => ({
      ...opt,
      values: opt.values?.filter(v => v.value.trim() !== "") || []
    }))
    .filter(opt => opt.values.length > 0)
  
  // If no valid options, return empty array
  if (validOptions.length === 0) {
    return []
  }

  const expectedOptionCount = validOptions.length
  
  // Create a map for quick option name lookup by ID (fallback when value IDs are missing)
  const optionIdToName = new Map<string, string>()
  validOptions.forEach(opt => optionIdToName.set(opt.id, opt.name))

  // Step 2: Filter existing variants to only include COMPLETE ones
  // AND build a lookup map based on a normalized key of option names and values
  const existingByKeys = new Map<string, ProductVariant>()
  
  existingVariants.forEach(variant => {
    if (!variant.option_values || variant.option_values.length !== expectedOptionCount) {
      return
    }
    
    // Build a normalized key: prefer option_value IDs to survive value renames
    const keyParts: string[] = []
    let isValid = true
    
    for (const ov of variant.option_values) {
      if (ov.id) {
        keyParts.push(`value:${ov.id}`)
        continue
      }

      const optName = optionIdToName.get(ov.option_id)
      if (!optName) {
        isValid = false
        break
      }
      keyParts.push(`name:${optName}:${ov.value}`)
    }
    
    if (isValid && keyParts.length === expectedOptionCount) {
      const key = keyParts.sort().join("|")
      const existing = existingByKeys.get(key)
      
      // Prefer variants with image_ids when deduplicating
      if (!existing || (!existing.image_ids?.length && variant.image_ids?.length)) {
        existingByKeys.set(key, variant)
      }
    }
  })

  // Step 3: Generate cartesian product of all option values
  const combinations = cartesianProduct(validOptions.map(opt => opt.values))
  
  // Step 4: Create variants from combinations
  const generatedVariants: ProductVariant[] = []
  
  for (let index = 0; index < combinations.length; index++) {
    const combination = combinations[index]
    
    // Build the same normalized key for the combination
    const key = combination.map(v => {
      if (v.id) {
        return `value:${v.id}`
      }
      const opt = validOptions.find(o => o.id === v.option_id)
      return `name:${opt?.name}:${v.value}`
    }).sort().join("|")
    
    // Create variant title from option values
    const title = combination.map(v => v.value).join(" / ")
    
    // Check if this combination already exists in our map
    const existing = existingByKeys.get(key)
    
    if (existing) {
      // Merge combination with existing option_values to preserve IDs
      const mergedOptionValues = combination.map(newOv => {
        const existingOv = existing.option_values?.find(
          eOv => eOv.option_id === newOv.option_id && eOv.value === newOv.value
        )
        return existingOv || newOv
      })
      
      generatedVariants.push({
        ...existing,
        title,
        option_values: mergedOptionValues,
        position: index,
        // Explicitly preserve image_ids from existing variant
        image_ids: existing.image_ids || []
      })
    } else {
      // Create new variant with a STABLE temporary ID based on the combination
      // This prevents auto-save loops by ensuring the same combination always has the same temp ID
      const comboKey = combination.map(v => `${v.option_id}:${v.value}`).sort().join("|")
      // Use a simple hash-like string instead of btoa to avoid Unicode issues
      let hash = 0
      for (let i = 0; i < comboKey.length; i++) {
        hash = ((hash << 5) - hash) + comboKey.charCodeAt(i)
        hash |= 0
      }
      const tempId = `temp-variant-${Math.abs(hash).toString(36)}`

      generatedVariants.push({
        id: tempId,
        product_id: "",
        title,
        sku: "",
        barcode: "",
        price: 0,
        compare_at_price: 0,
        cost_per_item: 0,
        inventory_quantity: 0,
        weight: 0,
        weight_unit: "kg",
        requires_shipping: true,
        is_taxable: true,
        position: index,
        created_at: "2000-01-01T00:00:00Z", // Stable timestamp for temp variants
        updated_at: "2000-01-01T00:00:00Z",
        option_values: combination,
        image_ids: []
      })
    }
  }

  return generatedVariants
}

/**
 * Ensures each option has at least one empty value for the UI
 */
export function normalizeOptions(options: ProductOption[]): ProductOption[] {
  return options.map(option => {
    const values = option.values ? [...option.values] : []
    const hasEmpty = values.some(value => value.value.trim() === "")
    if (!hasEmpty) {
      values.push({
        id: `empty-${option.id}`, // Use a stable ID for the empty field
        option_id: option.id,
        value: "",
        position: values.length,
        image_ids: []
      })
    }
    return { ...option, values }
  })
}

/**
 * Generates cartesian product of arrays
 */
function cartesianProduct<T>(arrays: T[][]): T[][] {
  if (arrays.length === 0) return []
  if (arrays.length === 1) return arrays[0].map(item => [item])
  
  const [first, ...rest] = arrays
  const restProduct = cartesianProduct(rest)
  
  return first.flatMap(item =>
    restProduct.map(combination => [item, ...combination])
  )
}

// Removed findExistingVariant as it's replaced by Map-based matching in generateVariantsFromOptions

/**
 * Inherits images from variants with matching option values
 * Example: Red/XL inherits images from Red/S if Red/S has images
 */
export function inheritVariantImages(
  variant: ProductVariant,
  allVariants: ProductVariant[]
): string[] {
  // If variant already has images, don't inherit
  if (variant.image_ids && variant.image_ids.length > 0) {
    return variant.image_ids
  }

  // Find variants that share at least one option value
  const sharedOptionVariants = allVariants.filter(v => {
    if (v.id === variant.id || !v.image_ids || v.image_ids.length === 0) {
      return false
    }
    
    // Check if they share any option values
    return variant.option_values?.some(optValue =>
      v.option_values?.some(vOptValue => 
        vOptValue.option_id === optValue.option_id && 
        vOptValue.value === optValue.value
      )
    )
  })

  // Sort by number of matching option values (most matches first)
  sharedOptionVariants.sort((a, b) => {
    const aMatches = countMatchingOptions(variant, a)
    const bMatches = countMatchingOptions(variant, b)
    return bMatches - aMatches
  })

  // Return images from the variant with most matching options
  return sharedOptionVariants[0]?.image_ids || []
}

/**
 * Counts how many option values match between two variants
 */
function countMatchingOptions(v1: ProductVariant, v2: ProductVariant): number {
  if (!v1.option_values || !v2.option_values) return 0
  
  return v1.option_values.filter(opt1 =>
    v2.option_values?.some(opt2 => 
      opt2.option_id === opt1.option_id && 
      opt2.value === opt1.value
    )
  ).length
}
