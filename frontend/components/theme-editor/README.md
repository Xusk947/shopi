# Visual Theme Editor

A modern, fully-featured visual theme editor for building e-commerce store pages with drag-and-drop functionality.

## Architecture

The editor follows a modular architecture with three main panels:

```
┌─────────────────────────────────────────────────────────────────────────┐
│                              Theme Editor                               │
├──────────────┬─────────────────────────────────────┬────────────────────┤
│   Sidebar    │         Preview Canvas              │   Property Panel   │
│   (280px)    │        (flex-1, min 600px)          │      (350px)       │
└──────────────┴─────────────────────────────────────┴────────────────────┘
```

## Tech Stack

- **State Management**: Zustand with Immer middleware for immutable state updates
- **Drag & Drop**: dnd-kit for smooth, accessible drag-and-drop interactions
- **UI Framework**: Next.js 16 with React 19
- **Styling**: Tailwind CSS with Radix UI components

## Project Structure

```
components/theme-editor/
├── index.ts                          # Main exports
├── editor-shell.tsx                  # Top-level shell with toolbar
├── editor-layout.tsx                 # 3-column layout container
│
├── sidebar/
│   ├── sidebar.tsx                   # Main sidebar with tabs
│   ├── pages-tree.tsx                # Page navigation tree
│   ├── components-palette.tsx        # Draggable component library
│   └── layouts-panel.tsx             # Layout management
│
├── canvas/
│   ├── preview-canvas.tsx            # Main preview area
│   ├── component-wrapper.tsx         # Selectable component wrapper
│   ├── drop-indicator.tsx            # Drop zone indicators
│   └── device-frame.tsx              # Responsive preview frames
│
├── property-panel/
│   ├── property-panel.tsx            # Property editor panel
│   ├── schema-form.tsx               # Dynamic schema-driven forms
│   ├── blocks-manager.tsx            # Nested blocks CRUD
│   └── field-renderers/
│       ├── text-field.tsx
│       ├── textarea-field.tsx
│       ├── color-field.tsx
│       ├── image-field.tsx
│       ├── select-field.tsx
│       ├── range-field.tsx
│       └── url-field.tsx
│
└── dnd/
    ├── dnd-context.tsx               # DndKit provider
    └── sortable-component.tsx        # Sortable wrapper
```

## State Management

The editor uses Zustand for centralized state management:

```typescript
interface EditorState {
  // Core data
  currentPage: ThemePage | null
  components: ComponentTree[]
  layouts: ThemeLayout[]
  availableComponents: Array<{...}>
  
  // UI state
  selectedComponentId: string | null
  selectedBlockId: string | null
  previewMode: 'desktop' | 'tablet' | 'mobile'
  isDirty: boolean
  
  // History for undo/redo
  history: ComponentTree[][]
  historyIndex: number
}
```

## Component Schema System

Each component defines its editable properties via a JSON schema:

```typescript
{
  "settings": [
    {
      "type": "text",
      "id": "title",
      "label": "Title",
      "default": "Welcome"
    },
    {
      "type": "range",
      "id": "height",
      "label": "Height",
      "min": 300,
      "max": 800,
      "step": 50,
      "unit": "px"
    }
  ],
  "blocks": [
    {
      "type": "button",
      "name": "Button",
      "limit": 3,
      "settings": [...]
    }
  ]
}
```

### Supported Field Types

- **text**: Single-line text input
- **textarea**: Multi-line text input
- **color**: Color picker with preset palette
- **image**: Image upload/URL input with preview
- **select**: Dropdown with predefined options
- **range**: Slider with numeric input
- **url**: URL input with validation and external link button

## Key Features

### 1. Drag & Drop
- Drag components from palette to canvas
- Reorder components via drag & drop
- Visual drop indicators
- Smooth animations

### 2. Component Selection
- Click to select components
- Visual selection indicators
- Hover states
- Quick action toolbar (settings, delete)

### 3. Property Editing
- Schema-driven dynamic forms
- Real-time preview updates
- Nested blocks support
- Type-safe field renderers

### 4. Responsive Preview
- Desktop, tablet, mobile modes
- Device frames for accurate preview
- Responsive breakpoint testing

### 5. Undo/Redo
- Full history support (50 entries)
- Keyboard shortcuts ready
- State snapshots

### 6. Blocks System
- Nested content blocks (buttons, text, etc.)
- Configurable limits per block type
- Individual block settings
- Drag to reorder blocks

## Usage Example

```typescript
import { EditorShell, EditorLayout, EditorDndContext } from '@/components/theme-editor';
import { Sidebar } from '@/components/theme-editor/sidebar/sidebar';
import { PreviewCanvas } from '@/components/theme-editor/canvas/preview-canvas';
import { PropertyPanel } from '@/components/theme-editor/property-panel/property-panel';

export default function EditorPage() {
  return (
    <EditorShell>
      <EditorDndContext>
        <EditorLayout
          sidebar={<Sidebar />}
          canvas={<PreviewCanvas />}
          propertyPanel={<PropertyPanel />}
        />
      </EditorDndContext>
    </EditorShell>
  );
}
```

## API Integration Points

The following methods in the store need to be connected to your API:

```typescript
// In stores/editor-store.ts
save: async () => {
  // TODO: Call API to save page components
  // await client.themes.UpdatePageComponents(...)
}

load: async (pageId, shopId) => {
  // TODO: Call API to load page data
  // const page = await client.themes.GetPage(...)
  // const components = await client.themes.GetPageComponents(...)
}
```

## Performance Considerations

- Uses React.memo for component wrappers
- Lazy loading for heavy components
- Debounced property updates
- Efficient state updates with Immer
- History limited to 50 entries

## Browser Support

- Chrome/Edge 90+
- Firefox 88+
- Safari 14+

## Known Limitations

1. Maximum 50 undo/redo history entries
2. Image uploads require external URL (no direct file upload yet)
3. Component preview uses mock data until API integration

## Future Enhancements

- [ ] Keyboard shortcuts (Ctrl+Z, Ctrl+Y, Delete, etc.)
- [ ] Component copy/paste
- [ ] Global styles editor
- [ ] Component search/filter
- [ ] Template library
- [ ] Export/import functionality
- [ ] Collaborative editing
- [ ] Version history
