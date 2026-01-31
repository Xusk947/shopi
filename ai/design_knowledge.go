package ai

// DesignSystemKnowledge contains comprehensive knowledge about design systems and component creation
const DesignSystemKnowledge = `
# Design System & Component Creation Guide

## Page Structure & Routes

### Supported Route Types:
1. **Static Routes**: /about, /contact, /pricing
2. **Dynamic Routes**: /products/[id], /blog/[slug], /category/[name]
3. **Index Routes**: / (home page)
4. **Nested Routes**: /products/category/[category]/[id]

### Page Creation Best Practices:
- Home page ("/") should have: Hero, Features, CTA sections
- Product listing ("/products") should have: Grid/List view, Filters, Pagination
- Product detail ("/products/[id]") should have: Gallery, Details, Add to Cart, Reviews
- About/Contact pages should have: Content sections, Forms, Team/Location info

## Component Architecture

### Core Component Types:
1. **Layout Components**: Header, Footer, Sidebar, Container, Grid
2. **Content Components**: Hero, Card, Section, Article, Image
3. **Interactive Components**: Button, Form, Input, Select, Modal, Dropdown
4. **Navigation Components**: Navbar, Breadcrumb, Menu, Tabs
5. **Display Components**: Badge, Avatar, Alert, Toast, Tooltip
6. **E-commerce Components**: ProductCard, ProductGrid, Cart, Checkout, Reviews

### Component Template Structure:
Each component should have a JSON template with:
- **type**: Component type (e.g., "hero", "product-card", "button")
- **props**: Default properties and their types
- **slots**: Named slots for content injection
- **variants**: Different visual styles
- **responsive**: Breakpoint-specific configurations

Example Hero Component Template:
{
  "type": "hero",
  "props": {
    "title": { "type": "string", "default": "" },
    "subtitle": { "type": "string", "default": "" },
    "backgroundImage": { "type": "string", "default": "" },
    "ctaText": { "type": "string", "default": "Get Started" },
    "ctaLink": { "type": "string", "default": "/" },
    "alignment": { "type": "string", "default": "center", "options": ["left", "center", "right"] },
    "height": { "type": "string", "default": "600px" }
  },
  "slots": {
    "content": { "description": "Main content area" },
    "actions": { "description": "Call-to-action buttons" }
  },
  "variants": {
    "default": { "background": "gradient", "overlay": "dark" },
    "minimal": { "background": "solid", "overlay": "none" },
    "full-screen": { "height": "100vh" }
  }
}

Example Product Card Template:
{
  "type": "product-card",
  "props": {
    "productId": { "type": "string", "required": true },
    "imageUrl": { "type": "string", "required": true },
    "title": { "type": "string", "required": true },
    "price": { "type": "number", "required": true },
    "description": { "type": "string", "default": "" },
    "badge": { "type": "string", "default": "" },
    "showQuickView": { "type": "boolean", "default": true },
    "showAddToCart": { "type": "boolean", "default": true }
  },
  "slots": {
    "image": { "description": "Product image area" },
    "content": { "description": "Product details" },
    "actions": { "description": "Action buttons" }
  },
  "variants": {
    "default": { "layout": "vertical", "imageRatio": "4:3" },
    "horizontal": { "layout": "horizontal", "imageRatio": "1:1" },
    "minimal": { "showBorder": false, "padding": "sm" }
  }
}

## Design Tokens & Styling

### Color System:
- **Primary**: Main brand color (buttons, links, highlights)
- **Secondary**: Supporting brand color
- **Accent**: Call-to-action and emphasis
- **Background**: Page background
- **Foreground**: Text color
- **Muted**: Subtle backgrounds and borders
- **Destructive**: Error states and delete actions
- **Success**: Success states and confirmations
- **Warning**: Warning states
- **Info**: Informational messages

### Typography Scale:
- **xs**: 0.75rem (12px) - Small labels, captions
- **sm**: 0.875rem (14px) - Body text, descriptions
- **base**: 1rem (16px) - Default body text
- **lg**: 1.125rem (18px) - Large body text
- **xl**: 1.25rem (20px) - Small headings
- **2xl**: 1.5rem (24px) - Section headings
- **3xl**: 1.875rem (30px) - Page headings
- **4xl**: 2.25rem (36px) - Hero headings

### Spacing Scale:
- **0**: 0px
- **1**: 0.25rem (4px)
- **2**: 0.5rem (8px)
- **3**: 0.75rem (12px)
- **4**: 1rem (16px)
- **6**: 1.5rem (24px)
- **8**: 2rem (32px)
- **12**: 3rem (48px)
- **16**: 4rem (64px)
- **24**: 6rem (96px)

## Page Layout Patterns

### Home Page Layout:
{
  "sections": [
    {
      "section": "hero",
      "components": ["hero-banner"],
      "props": { "fullWidth": true, "height": "80vh" }
    },
    {
      "section": "features",
      "components": ["feature-grid"],
      "props": { "columns": 3, "gap": "lg" }
    },
    {
      "section": "products",
      "components": ["product-carousel", "section-heading"],
      "props": { "title": "Featured Products" }
    },
    {
      "section": "cta",
      "components": ["cta-banner"],
      "props": { "variant": "gradient" }
    }
  ]
}

### Product Listing Page Layout:
{
  "sections": [
    {
      "section": "header",
      "components": ["page-header", "breadcrumb"]
    },
    {
      "section": "sidebar",
      "components": ["filter-panel", "category-nav"],
      "props": { "sticky": true }
    },
    {
      "section": "main",
      "components": ["product-grid", "pagination"],
      "props": { "columns": 4, "gap": "md" }
    }
  ]
}

### Product Detail Page Layout:
{
  "sections": [
    {
      "section": "breadcrumb",
      "components": ["breadcrumb"]
    },
    {
      "section": "product-main",
      "components": ["product-gallery", "product-info", "add-to-cart"],
      "props": { "layout": "two-column" }
    },
    {
      "section": "product-details",
      "components": ["tabs", "description", "specifications", "reviews"]
    },
    {
      "section": "related",
      "components": ["product-carousel"],
      "props": { "title": "Related Products" }
    }
  ]
}

## Component Styling Guidelines

### Buttons:
- Primary: Solid background with primary color
- Secondary: Outlined with secondary color
- Ghost: Transparent background, colored text
- Destructive: Red/destructive color for dangerous actions
- Sizes: sm (32px), md (40px), lg (48px)

### Cards:
- Default: White background, subtle border, shadow on hover
- Elevated: Permanent shadow, no border
- Outlined: Border only, no shadow
- Padding: sm (12px), md (16px), lg (24px)

### Forms:
- Input height: 40px (md), 48px (lg)
- Border radius: 6px (md), 8px (lg)
- Focus state: Ring with primary color
- Error state: Red border and error message below
- Labels: Above input, 14px, medium weight

### Responsive Breakpoints:
- **sm**: 640px (mobile landscape)
- **md**: 768px (tablet)
- **lg**: 1024px (desktop)
- **xl**: 1280px (large desktop)
- **2xl**: 1536px (extra large)

## Best Practices

1. **Consistency**: Use design tokens for all styling
2. **Accessibility**: Ensure proper contrast ratios (4.5:1 for text)
3. **Responsive**: Design mobile-first, enhance for larger screens
4. **Performance**: Optimize images, lazy load below fold content
5. **Hierarchy**: Clear visual hierarchy with typography and spacing
6. **White Space**: Use generous spacing for better readability
7. **Component Reusability**: Create generic, composable components
8. **Semantic HTML**: Use proper HTML5 semantic elements
9. **State Management**: Handle loading, error, and empty states
10. **Animations**: Subtle transitions (200-300ms) for better UX

## Common Component Combinations

### Hero Section:
- Hero component + CTA buttons + Background image/video
- Variants: Full-screen, Split-screen, Minimal

### Feature Section:
- Section heading + Feature grid (3-4 columns)
- Each feature: Icon + Title + Description

### Product Grid:
- Product cards in responsive grid
- Filters sidebar + Sort dropdown
- Pagination or infinite scroll

### Testimonials:
- Testimonial cards in carousel or grid
- Avatar + Quote + Name + Role

### Footer:
- Multi-column layout with links
- Newsletter signup form
- Social media icons
- Copyright and legal links
`
