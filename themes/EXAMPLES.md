# Theme Service Usage Examples

## Example 1: Creating a Complete Theme with shadcn Components

### Step 1: Create Base Theme

```bash
curl -X POST http://localhost:4000/themes \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Modern E-commerce Theme",
    "description": "A beautiful modern theme with shadcn components",
    "version": "1.0.0"
  }'
```

Response:
```json
{
  "theme": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Modern E-commerce Theme",
    "version": "1.0.0",
    "is_published": false
  },
  "globals": {
    "colors": { /* default shadcn colors */ },
    "typography": { /* default typography */ }
  }
}
```

### Step 2: Customize Colors (Purple Theme)

```bash
curl -X PATCH http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/globals/colors \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "colors": {
      "primary": "hsl(262.1 83.3% 57.8%)",
      "secondary": "hsl(220 14.3% 95.9%)",
      "accent": "hsl(262.1 83.3% 57.8%)",
      "background": "hsl(0 0% 100%)",
      "foreground": "hsl(224 71.4% 4.1%)",
      "muted": "hsl(220 14.3% 95.9%)",
      "muted_foreground": "hsl(220 8.9% 46.1%)",
      "card": "hsl(0 0% 100%)",
      "card_foreground": "hsl(224 71.4% 4.1%)",
      "border": "hsl(220 13% 91%)",
      "input": "hsl(220 13% 91%)",
      "ring": "hsl(262.1 83.3% 57.8%)",
      "destructive": "hsl(0 84.2% 60.2%)",
      "success": "hsl(142.1 76.2% 36.3%)",
      "warning": "hsl(38 92% 50%)",
      "info": "hsl(199 89% 48%)"
    }
  }'
```

### Step 3: Update Typography

```bash
curl -X PATCH http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/globals/typography \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "typography": {
      "font_family": "Geist Sans, Inter, system-ui, sans-serif",
      "font_family_mono": "Geist Mono, JetBrains Mono, monospace",
      "font_size_base": "16px",
      "font_sizes": {
        "xs": "0.75rem",
        "sm": "0.875rem",
        "base": "1rem",
        "lg": "1.125rem",
        "xl": "1.25rem",
        "2xl": "1.5rem",
        "3xl": "1.875rem",
        "4xl": "2.25rem",
        "5xl": "3rem"
      },
      "font_weights": {
        "light": "300",
        "normal": "400",
        "medium": "500",
        "semibold": "600",
        "bold": "700",
        "extrabold": "800"
      },
      "line_heights": {
        "tight": "1.25",
        "normal": "1.5",
        "relaxed": "1.75",
        "loose": "2"
      }
    }
  }'
```

### Step 4: Add Button Component

```bash
curl -X POST http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/components \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "component_name": "Button",
    "component_type": "button",
    "config": {
      "class_name": "btn",
      "base_styles": {
        "display": "inline-flex",
        "align_items": "center",
        "justify_content": "center",
        "border_radius": "var(--radius)",
        "font_size": "var(--font-size-sm)",
        "font_weight": "var(--font-weight-medium)",
        "transition": "all 0.2s"
      }
    },
    "styles": {
      "padding": "0.5rem 1rem",
      "background": "var(--primary)",
      "color": "var(--primary-foreground)",
      "border": "none"
    },
    "variants": [
      {
        "name": "default",
        "styles": {
          "background": "var(--primary)",
          "color": "var(--primary-foreground)"
        }
      },
      {
        "name": "secondary",
        "styles": {
          "background": "var(--secondary)",
          "color": "var(--secondary-foreground)"
        }
      },
      {
        "name": "outline",
        "styles": {
          "background": "transparent",
          "border": "1px solid var(--border)",
          "color": "var(--foreground)"
        }
      },
      {
        "name": "ghost",
        "styles": {
          "background": "transparent",
          "color": "var(--foreground)"
        }
      },
      {
        "name": "destructive",
        "styles": {
          "background": "var(--destructive)",
          "color": "var(--destructive-foreground)"
        }
      }
    ],
    "default_props": {
      "variant": "default",
      "size": "md"
    },
    "sort_order": 1
  }'
```

### Step 5: Add Card Component

```bash
curl -X POST http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/components \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "component_name": "Card",
    "component_type": "container",
    "config": {
      "class_name": "card",
      "base_styles": {
        "border_radius": "var(--radius-lg)",
        "border": "1px solid var(--border)",
        "background": "var(--card)",
        "color": "var(--card-foreground)",
        "box_shadow": "var(--shadow-sm)"
      }
    },
    "styles": {
      "padding": "1.5rem"
    },
    "variants": [
      {
        "name": "default",
        "styles": {
          "background": "var(--card)"
        }
      },
      {
        "name": "elevated",
        "styles": {
          "box_shadow": "var(--shadow-lg)"
        }
      }
    ],
    "default_props": {
      "variant": "default"
    },
    "sort_order": 2
  }'
```

### Step 6: Add Input Component

```bash
curl -X POST http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/components \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "component_name": "Input",
    "component_type": "input",
    "config": {
      "class_name": "input",
      "base_styles": {
        "display": "flex",
        "width": "100%",
        "border_radius": "var(--radius-md)",
        "border": "1px solid var(--input)",
        "background": "var(--background)",
        "padding": "0.5rem 0.75rem",
        "font_size": "var(--font-size-sm)",
        "transition": "all 0.2s"
      }
    },
    "styles": {
      "focus": {
        "outline": "none",
        "ring": "2px solid var(--ring)",
        "border_color": "var(--ring)"
      }
    },
    "variants": [],
    "default_props": {},
    "sort_order": 3
  }'
```

### Step 7: Publish Theme

```bash
curl -X PATCH http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "is_published": true
  }'
```

## Example 2: Assigning Theme to Shop

### Assign Theme

```bash
curl -X POST http://localhost:4000/shop-themes \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "shop_id": "123e4567-e89b-12d3-a456-426614174000",
    "theme_id": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

### Activate Theme

```bash
curl -X POST http://localhost:4000/shop-themes/activate \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "shop_id": "123e4567-e89b-12d3-a456-426614174000",
    "theme_id": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

### Get Active Theme for Shop

```bash
curl http://localhost:4000/shop-themes/123e4567-e89b-12d3-a456-426614174000/full
```

Response:
```json
{
  "theme": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Modern E-commerce Theme",
    "version": "1.0.0"
  },
  "globals": {
    "colors": { /* custom colors */ },
    "typography": { /* custom typography */ }
  },
  "components": [
    { /* Button component */ },
    { /* Card component */ },
    { /* Input component */ }
  ]
}
```

## Example 3: Version Control

### Create Version Snapshot

```bash
curl -X POST http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/versions \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "version": "1.0.0",
    "created_by": "admin@example.com"
  }'
```

### List All Versions

```bash
curl http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/versions
```

### Restore Previous Version

```bash
curl -X POST http://localhost:4000/themes/550e8400-e29b-41d4-a716-446655440000/versions/VERSION_ID/restore \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## Example 4: Frontend Integration (React/Next.js)

### Fetch and Apply Theme

```typescript
// lib/theme.ts
export async function fetchShopTheme(shopId: string) {
  const response = await fetch(`/api/shop-themes/${shopId}/full`);
  const data = await response.json();
  return data;
}

export function applyTheme(globals: any) {
  const root = document.documentElement;
  
  // Apply colors
  Object.entries(globals.colors).forEach(([key, value]) => {
    root.style.setProperty(`--${key.replace(/_/g, '-')}`, value as string);
  });
  
  // Apply typography
  root.style.setProperty('--font-family', globals.typography.font_family);
  root.style.setProperty('--font-family-mono', globals.typography.font_family_mono);
  
  // Apply spacing
  Object.entries(globals.spacing.scale).forEach(([key, value]) => {
    root.style.setProperty(`--spacing-${key}`, value as string);
  });
}

// app/[shopSlug]/layout.tsx
export default async function ShopLayout({ params }: { params: { shopSlug: string } }) {
  const theme = await fetchShopTheme(params.shopSlug);
  
  return (
    <html>
      <head>
        <style dangerouslySetInnerHTML={{
          __html: generateThemeCSS(theme.globals)
        }} />
      </head>
      <body>
        <ThemeProvider theme={theme}>
          {children}
        </ThemeProvider>
      </body>
    </html>
  );
}
```

### Component Registry

```typescript
// components/ThemeButton.tsx
import { useTheme } from '@/lib/theme-context';

export function ThemeButton({ variant = 'default', children, ...props }) {
  const { components } = useTheme();
  const buttonConfig = components.find(c => c.component_name === 'Button');
  
  const variantStyles = buttonConfig?.variants.find(v => v.name === variant)?.styles || {};
  
  return (
    <button
      className="theme-button"
      style={{
        ...buttonConfig?.styles,
        ...variantStyles
      }}
      {...props}
    >
      {children}
    </button>
  );
}
```

## Example 5: Dark Mode Support

### Create Dark Theme Variant

```bash
curl -X POST http://localhost:4000/themes \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Modern E-commerce Theme (Dark)",
    "description": "Dark mode variant",
    "version": "1.0.0"
  }'
```

### Update with Dark Colors

```bash
curl -X PATCH http://localhost:4000/themes/DARK_THEME_ID/globals/colors \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "colors": {
      "primary": "hsl(263.4 70% 50.4%)",
      "secondary": "hsl(240 3.7% 15.9%)",
      "background": "hsl(224 71.4% 4.1%)",
      "foreground": "hsl(210 20% 98%)",
      "muted": "hsl(240 3.7% 15.9%)",
      "muted_foreground": "hsl(240 5% 64.9%)",
      "card": "hsl(224 71.4% 4.1%)",
      "card_foreground": "hsl(210 20% 98%)",
      "border": "hsl(240 3.7% 15.9%)",
      "input": "hsl(240 3.7% 15.9%)",
      "ring": "hsl(263.4 70% 50.4%)"
    }
  }'
```

## Example 6: Updating Existing Components

### Update Button Component Styles

```bash
curl -X PATCH http://localhost:4000/themes/THEME_ID/components/BUTTON_COMPONENT_ID \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "styles": {
      "padding": "0.625rem 1.25rem",
      "border_radius": "0.5rem",
      "font_weight": "600"
    }
  }'
```

### Add New Variant to Existing Component

```bash
curl -X PATCH http://localhost:4000/themes/THEME_ID/components/BUTTON_COMPONENT_ID \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "variants": [
      {
        "name": "default",
        "styles": { "background": "var(--primary)" }
      },
      {
        "name": "link",
        "styles": {
          "background": "transparent",
          "text_decoration": "underline",
          "padding": "0"
        }
      }
    ]
  }'
```

## Testing Workflow

1. Create theme in development
2. Test with a development shop
3. Create version snapshot
4. Make changes
5. Test changes
6. If good: publish and activate
7. If bad: restore previous version

## CSS Generation Example

```typescript
function generateThemeCSS(globals: ThemeGlobals): string {
  return `
    :root {
      /* Colors */
      ${Object.entries(JSON.parse(globals.colors))
        .map(([key, value]) => `--${key.replace(/_/g, '-')}: ${value};`)
        .join('\n      ')}
      
      /* Typography */
      --font-family: ${JSON.parse(globals.typography).font_family};
      --font-family-mono: ${JSON.parse(globals.typography).font_family_mono};
      
      /* Spacing */
      ${Object.entries(JSON.parse(globals.spacing).scale)
        .map(([key, value]) => `--spacing-${key}: ${value};`)
        .join('\n      ')}
      
      /* Borders */
      ${Object.entries(JSON.parse(globals.borders).radius)
        .map(([key, value]) => `--radius-${key}: ${value};`)
        .join('\n      ')}
      
      /* Shadows */
      ${Object.entries(JSON.parse(globals.shadows))
        .map(([key, value]) => `--shadow-${key}: ${value};`)
        .join('\n      ')}
    }
  `;
}
```
