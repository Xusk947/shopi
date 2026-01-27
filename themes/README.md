# Theme Management Microservice

A comprehensive theme management system for e-commerce websites, similar to Shopify's theme architecture. Built with Encore.go and designed to store and manage website themes with shadcn components, colors, and global styles.

## Features

- **Theme Management**: Create, update, delete, and publish themes
- **Global Styles**: Manage colors, typography, spacing, borders, and shadows
- **Component System**: Store and configure shadcn components with variants
- **Shop Integration**: Assign and activate themes for specific shops
- **Version Control**: Create snapshots and restore previous theme versions
- **JSON-based Storage**: All configurations stored as JSON in PostgreSQL

## Architecture

### Database Schema

The service uses 5 main tables:

1. **themes** - Core theme metadata
2. **theme_globals** - Global styles (colors, typography, spacing, etc.)
3. **theme_components** - Individual component configurations
4. **shop_themes** - Links themes to shops
5. **theme_versions** - Version history snapshots

## API Endpoints

### Theme Management

#### Create Theme
```
POST /themes
Auth: Required
Body: {
  "name": "Modern Store",
  "description": "A modern e-commerce theme",
  "version": "1.0.0"
}
```

Creates a new theme with default shadcn-compatible color scheme and styles.

#### Get Theme
```
GET /themes/:themeID
Auth: Public
```

#### List Themes
```
GET /themes
Auth: Public
```

#### Update Theme
```
PATCH /themes/:themeID
Auth: Required
Body: {
  "name": "Updated Name",
  "is_published": true
}
```

#### Delete Theme
```
DELETE /themes/:themeID
Auth: Required
```

### Global Styles Management

#### Get Theme Globals
```
GET /themes/:themeID/globals
Auth: Public
```

Returns all global styles including colors, typography, spacing, borders, and shadows.

#### Update Theme Globals
```
PATCH /themes/:themeID/globals
Auth: Required
Body: {
  "colors": { ... },
  "typography": { ... }
}
```

#### Update Colors Only
```
PATCH /themes/:themeID/globals/colors
Auth: Required
Body: {
  "colors": {
    "primary": "hsl(222.2 47.4% 11.2%)",
    "secondary": "hsl(210 40% 96.1%)",
    ...
  }
}
```

#### Update Typography Only
```
PATCH /themes/:themeID/globals/typography
Auth: Required
Body: {
  "typography": {
    "font_family": "Inter, system-ui, sans-serif",
    "font_sizes": { ... }
  }
}
```

#### Update Spacing Only
```
PATCH /themes/:themeID/globals/spacing
Auth: Required
Body: {
  "spacing": {
    "base": "4px",
    "scale": { ... }
  }
}
```

### Component Management

#### Create Component
```
POST /themes/:themeID/components
Auth: Required
Body: {
  "component_name": "Button",
  "component_type": "button",
  "config": { ... },
  "styles": { ... },
  "variants": [ ... ],
  "default_props": { ... },
  "sort_order": 0
}
```

#### Get Component
```
GET /themes/:themeID/components/:componentID
Auth: Public
```

#### List Components
```
GET /themes/:themeID/components
Auth: Public
```

Returns all components for a theme, sorted by `sort_order` and `component_name`.

#### Update Component
```
PATCH /themes/:themeID/components/:componentID
Auth: Required
Body: {
  "styles": { ... },
  "variants": [ ... ]
}
```

#### Delete Component
```
DELETE /themes/:themeID/components/:componentID
Auth: Required
```

### Shop Theme Management

#### Assign Theme to Shop
```
POST /shop-themes
Auth: Required
Body: {
  "shop_id": "uuid",
  "theme_id": "uuid"
}
```

#### Activate Theme
```
POST /shop-themes/activate
Auth: Required
Body: {
  "shop_id": "uuid",
  "theme_id": "uuid"
}
```

Deactivates current active theme and activates the specified theme.

#### Get Active Theme
```
GET /shop-themes/:shopID/active
Auth: Public
```

#### List Shop Themes
```
GET /shop-themes/:shopID
Auth: Public
```

#### Get Full Theme Configuration
```
GET /shop-themes/:shopID/full
Auth: Public
```

Returns complete theme data including theme metadata, globals, and all components.

#### Remove Theme from Shop
```
DELETE /shop-themes/:shopID/:themeID
Auth: Required
```

Cannot remove active themes.

### Version Control

#### Create Version Snapshot
```
POST /themes/:themeID/versions
Auth: Required
Body: {
  "version": "1.1.0",
  "created_by": "user@example.com"
}
```

Creates a complete snapshot of the theme including all globals and components.

#### Get Version
```
GET /themes/:themeID/versions/:versionID
Auth: Public
```

#### List Versions
```
GET /themes/:themeID/versions
Auth: Public
```

#### Restore Version
```
POST /themes/:themeID/versions/:versionID/restore
Auth: Required
```

Restores theme to a previous version snapshot.

## Data Structures

### Color Scheme (shadcn-compatible)
```json
{
  "primary": "hsl(222.2 47.4% 11.2%)",
  "secondary": "hsl(210 40% 96.1%)",
  "accent": "hsl(210 40% 96.1%)",
  "background": "hsl(0 0% 100%)",
  "foreground": "hsl(222.2 84% 4.9%)",
  "muted": "hsl(210 40% 96.1%)",
  "muted_foreground": "hsl(215.4 16.3% 46.9%)",
  "card": "hsl(0 0% 100%)",
  "card_foreground": "hsl(222.2 84% 4.9%)",
  "popover": "hsl(0 0% 100%)",
  "popover_foreground": "hsl(222.2 84% 4.9%)",
  "border": "hsl(214.3 31.8% 91.4%)",
  "input": "hsl(214.3 31.8% 91.4%)",
  "ring": "hsl(222.2 84% 4.9%)",
  "destructive": "hsl(0 84.2% 60.2%)",
  "success": "hsl(142.1 76.2% 36.3%)",
  "warning": "hsl(38 92% 50%)",
  "info": "hsl(199 89% 48%)",
  "custom": {}
}
```

### Typography
```json
{
  "font_family": "Inter, system-ui, sans-serif",
  "font_family_mono": "JetBrains Mono, monospace",
  "font_size_base": "16px",
  "font_sizes": {
    "xs": "0.75rem",
    "sm": "0.875rem",
    "base": "1rem",
    "lg": "1.125rem",
    "xl": "1.25rem",
    "2xl": "1.5rem",
    "3xl": "1.875rem",
    "4xl": "2.25rem"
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
```

### Component Configuration Example
```json
{
  "component_name": "Button",
  "component_type": "button",
  "config": {
    "class_name": "btn",
    "base_styles": {
      "padding": "0.5rem 1rem",
      "border_radius": "0.375rem"
    }
  },
  "styles": {
    "default": {
      "background": "var(--primary)",
      "color": "var(--primary-foreground)"
    }
  },
  "variants": [
    {
      "name": "outline",
      "styles": {
        "background": "transparent",
        "border": "1px solid var(--border)"
      }
    },
    {
      "name": "ghost",
      "styles": {
        "background": "transparent"
      }
    }
  ],
  "default_props": {
    "variant": "default",
    "size": "md"
  }
}
```

## Usage Example

### Creating a Complete Theme

1. **Create Theme**
```bash
curl -X POST http://localhost:4000/themes \
  -H "Authorization: Bearer <token>" \
  -d '{
    "name": "Modern Store",
    "version": "1.0.0"
  }'
```

2. **Update Colors**
```bash
curl -X PATCH http://localhost:4000/themes/<theme-id>/globals/colors \
  -H "Authorization: Bearer <token>" \
  -d '{
    "colors": {
      "primary": "hsl(262.1 83.3% 57.8%)",
      "secondary": "hsl(220 14.3% 95.9%)"
    }
  }'
```

3. **Add Components**
```bash
curl -X POST http://localhost:4000/themes/<theme-id>/components \
  -H "Authorization: Bearer <token>" \
  -d '{
    "component_name": "Button",
    "component_type": "button",
    "config": {},
    "styles": {},
    "variants": []
  }'
```

4. **Assign to Shop**
```bash
curl -X POST http://localhost:4000/shop-themes \
  -H "Authorization: Bearer <token>" \
  -d '{
    "shop_id": "<shop-id>",
    "theme_id": "<theme-id>"
  }'
```

5. **Activate Theme**
```bash
curl -X POST http://localhost:4000/shop-themes/activate \
  -H "Authorization: Bearer <token>" \
  -d '{
    "shop_id": "<shop-id>",
    "theme_id": "<theme-id>"
  }'
```

## Integration with Frontend

The frontend can fetch the complete theme configuration:

```typescript
const response = await fetch(`/shop-themes/${shopId}/full`);
const { theme, globals, components } = await response.json();

// Apply global styles
applyGlobalStyles(globals.colors, globals.typography);

// Render components with configurations
components.forEach(component => {
  registerComponent(component.component_name, component.config);
});
```

## Database Migrations

Run migrations using Encore CLI:

```bash
encore db shell themes --env=local
```

## Development

```bash
# Run locally
encore run

# Test endpoints
encore test ./themes/...

# View API documentation
open http://localhost:9400
```

## Best Practices

1. **Version Control**: Create version snapshots before major changes
2. **Testing**: Test theme changes in non-production shops first
3. **Gradual Rollout**: Use `is_published` flag to control theme availability
4. **Component Naming**: Use consistent naming conventions (PascalCase)
5. **Color Values**: Use HSL format for better theme customization
6. **JSON Validation**: Validate JSON structures before saving

## Future Enhancements

- [ ] Theme marketplace
- [ ] Theme preview system
- [ ] Component library templates
- [ ] Dark mode support
- [ ] Theme import/export
- [ ] A/B testing support
- [ ] Performance optimization
- [ ] CDN integration for assets
