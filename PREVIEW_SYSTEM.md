# Preview System Documentation

## Overview

The Preview System allows you to see exactly how your shop website will look in real-time, similar to Shopify's preview feature. It renders pages dynamically from JSON component definitions stored in the database.

## Architecture

### Backend Services

#### 1. Renderer Service (`/renderer`)
A dedicated Encore service that compiles and serves page data for preview.

**API Endpoints:**
- `GET /renderer/shop/:shopID/page?route=<route>` - Get page data with all components for a specific route
- `GET /renderer/shop/:shopID/pages` - List all pages for a shop
- `GET /renderer/shop/:shopID/components` - Get all available components
- `GET /renderer/config` - Get renderer configuration

**Key Features:**
- Fetches shop's active theme
- Retrieves page structure and components
- Provides global styles (colors, typography, etc.)
- Supports dynamic routes (e.g., `/products/[id]`)

### Frontend Components

#### 1. Component Renderer (`/frontend/lib/component-renderer.tsx`)
Core rendering engine that converts JSON component definitions to React components.

**Supported Components:**
- **Hero** - Full-width hero sections with background images and CTAs
- **Product Card** - Product display cards with images, prices, and actions
- **Product Grid** - Responsive grid layout for products
- **Section** - Container sections with titles and padding
- **Feature Grid** - Grid layout for feature cards
- **Feature Card** - Individual feature display with icon
- **CTA Banner** - Call-to-action banners with gradient backgrounds
- **Container** - Responsive container with max-width control
- **Text** - Generic text component with variants (h1, h2, h3, body)

**Component Registry:**
Each component type is mapped to a React component that accepts:
- `props` - Runtime properties from page_component
- `template` - Component template definition
- `styles` - Custom styles
- `config` - Component configuration

#### 2. Preview Dashboard Page (`/dashboard/[shopId]/preview`)
Full-featured preview interface with:
- **Page Selector** - Dropdown to switch between pages
- **Viewport Controls** - Mobile, tablet, desktop view modes
- **Live Rendering** - Real-time component rendering
- **Route Display** - Current route information
- **Theme Info** - Active theme and component count

#### 3. Standalone Preview Page (`/preview/[shopId]`)
Clean preview page that opens in a new tab:
- No dashboard UI elements
- Full-screen rendering
- Direct route access via query parameter
- Applies global theme styles

## How It Works

### 1. Page Structure
Pages are stored in the `theme_pages` table with:
```sql
- route: URL path (e.g., "/", "/products", "/products/[id]")
- title: Page title
- is_dynamic: Boolean for dynamic routes
- layout_config: JSON layout configuration
- seo_config: JSON SEO metadata
```

### 2. Component Assignment
Components are linked to pages via `page_components` table:
```sql
- page_id: Reference to theme_pages
- component_id: Reference to theme_components
- section: Section name (hero, main, footer, etc.)
- sort_order: Display order within section
- props: Runtime properties (JSON)
```

### 3. Rendering Flow

```
User selects page → Frontend requests page data → Renderer service:
  1. Fetches shop's active theme
  2. Finds page by route
  3. Gets all components for page
  4. Returns structured data

Frontend receives data → Component Renderer:
  1. Groups components by section
  2. Sorts by sort_order
  3. Maps component types to React components
  4. Applies global styles
  5. Renders complete page
```

### 4. Component Template Format

Each component has a JSON template defining its structure:

```json
{
  "type": "hero",
  "props": {
    "title": { "type": "string", "default": "Welcome" },
    "subtitle": { "type": "string", "default": "" },
    "backgroundImage": { "type": "string", "default": "" },
    "ctaText": { "type": "string", "default": "Get Started" },
    "ctaLink": { "type": "string", "default": "/" },
    "alignment": { 
      "type": "string", 
      "default": "center", 
      "options": ["left", "center", "right"] 
    },
    "height": { "type": "string", "default": "600px" }
  },
  "slots": {
    "content": { "description": "Main content area" },
    "actions": { "description": "Call-to-action buttons" }
  },
  "variants": {
    "default": { "background": "gradient", "overlay": "dark" },
    "minimal": { "background": "solid", "overlay": "none" }
  }
}
```

## Usage

### Creating a Page

1. **Via API:**
```typescript
const page = await themes.CreatePage(ctx, themeID, {
  route: "/products",
  title: "Products",
  description: "Browse our products",
  is_dynamic: false,
  sort_order: 0
});
```

2. **Via AI Agent:**
```
"Create a products page at /products with a hero section and product grid"
```

### Adding Components to Page

```typescript
await themes.AddComponentToPage(ctx, pageID, {
  component_id: heroComponentID,
  section: "hero",
  sort_order: 0,
  props: {
    title: "Welcome to Our Store",
    ctaText: "Shop Now"
  }
});
```

### Viewing Preview

1. **In Dashboard:**
   - Navigate to `/dashboard/[shopId]/preview`
   - Select page from dropdown
   - Switch viewport sizes
   - See live rendering

2. **Standalone:**
   - Open `/preview/[shopId]?route=/products`
   - Full-screen preview
   - Share URL with others

## Dynamic Routes

Dynamic routes use brackets for parameters:

- `/products/[id]` - Product detail page
- `/blog/[slug]` - Blog post page
- `/category/[category]/[subcategory]` - Nested dynamic routes

The renderer handles parameter extraction and passes them to components.

## Global Styles

Global styles are applied from `theme_globals`:

```json
{
  "colors": {
    "primary": "#667eea",
    "secondary": "#764ba2",
    "background": "#ffffff",
    "foreground": "#000000"
  },
  "typography": {
    "font_family": "Inter, sans-serif",
    "font_size_base": "16px"
  }
}
```

These are automatically applied to the preview via CSS variables.

## Adding New Components

1. **Define Component in Registry:**
```typescript
// In component-renderer.tsx
const MyNewComponent: React.FC<ComponentProps> = ({ props = {} }) => {
  const { title = 'Default' } = props;
  return <div>{title}</div>;
};

// Add to registry
const COMPONENT_REGISTRY = {
  ...
  'my-component': MyNewComponent,
};
```

2. **Create Component Template:**
```json
{
  "type": "my-component",
  "props": {
    "title": { "type": "string", "default": "Default Title" }
  }
}
```

3. **Store in Database:**
```typescript
await themes.CreateComponent(ctx, themeID, {
  component_name: "my-component",
  component_type: "my-component",
  template: templateJSON
});
```

## Best Practices

1. **Component Design:**
   - Keep components generic and reusable
   - Use props for customization
   - Support responsive design
   - Handle missing data gracefully

2. **Performance:**
   - Lazy load images
   - Minimize component complexity
   - Cache page data when possible
   - Use proper React keys

3. **Styling:**
   - Use Tailwind classes for consistency
   - Respect global theme styles
   - Support dark mode if needed
   - Test across viewport sizes

4. **Testing:**
   - Test all component variants
   - Verify dynamic routes work
   - Check mobile responsiveness
   - Validate with real data

## Troubleshooting

**Component not rendering:**
- Check if component type exists in COMPONENT_REGISTRY
- Verify component template is valid JSON
- Check browser console for errors

**Page not found:**
- Verify page exists in database
- Check route matches exactly
- Ensure shop has active theme

**Styles not applying:**
- Check theme_globals has valid JSON
- Verify CSS variables are set
- Inspect element styles in browser

## Future Enhancements

- [ ] Component drag-and-drop editor
- [ ] Live editing in preview
- [ ] Version history and rollback
- [ ] A/B testing support
- [ ] Performance analytics
- [ ] SEO preview and validation
- [ ] Mobile app preview
- [ ] Collaborative editing
