"use client";

import { useEditorStore } from "@/stores/editor-store";
import { useDraggable } from "@dnd-kit/core";
import {
  LayoutTemplate,
  Type,
  Image as ImageIcon,
  Grid3x3,
  Mail,
  Menu,
  Search,
  GripVertical,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { Input } from "@/components/ui/input";
import { ScrollArea } from "@/components/ui/scroll-area";

interface DraggableComponentProps {
  id: string;
  name: string;
  icon: React.ReactNode;
  category: string;
}

function DraggableComponent({
  id,
  name,
  icon,
  category,
}: DraggableComponentProps) {
  const { attributes, listeners, setNodeRef, isDragging } = useDraggable({
    id: `palette-${id}`,
    data: { type: "component", componentId: id },
  });

  return (
    <div
      ref={setNodeRef}
      {...listeners}
      {...attributes}
      className={cn(
        "flex items-center gap-3 p-3 rounded-md border bg-card hover:bg-accent hover:border-accent-foreground/20 transition-colors cursor-grab active:cursor-grabbing group",
        isDragging && "opacity-50",
      )}
    >
      <div className="flex-shrink-0 p-2 rounded-md bg-muted text-muted-foreground group-hover:text-foreground transition-colors">
        {icon}
      </div>
      <div className="flex-1 min-w-0">
        <div className="font-medium text-sm truncate">{name}</div>
        <div className="text-xs text-muted-foreground truncate">{category}</div>
      </div>
      <div className="opacity-0 group-hover:opacity-100 transition-opacity">
        <GripVertical className="h-4 w-4 text-muted-foreground" />
      </div>
    </div>
  );
}

export function ComponentsPalette() {
  const { availableComponents } = useEditorStore();

  // Icon mapping based on component type
  const getIconForType = (id: string) => {
    const iconMap: Record<string, React.ReactNode> = {
      hero: <LayoutTemplate className="h-4 w-4" />,
      "text-block": <Type className="h-4 w-4" />,
      "product-grid": <Grid3x3 className="h-4 w-4" />,
      newsletter: <Mail className="h-4 w-4" />,
      header: <Menu className="h-4 w-4" />,
      footer: <Menu className="h-4 w-4" />,
    };
    // Basic heuristic if id contains keywords
    if (id.includes("hero")) return iconMap["hero"];
    if (id.includes("header")) return iconMap["header"];
    if (id.includes("footer")) return iconMap["footer"];
    if (id.includes("product")) return iconMap["product-grid"];

    return iconMap[id] || <LayoutTemplate className="h-4 w-4" />;
  };

  const componentsWithIcons = availableComponents.map((comp) => ({
    ...comp,
    icon: getIconForType(comp.id),
  }));

  const groupedComponents = componentsWithIcons.reduce(
    (acc, component) => {
      // Default category since it's not in the model - could infer from name
      const category = "General";
      if (!acc[category]) {
        acc[category] = [];
      }
      acc[category].push(component);
      return acc;
    },
    {} as Record<string, typeof componentsWithIcons>,
  );

  return (
    <div className="flex flex-col h-full">
      <div className="p-4 border-b">
        <h2 className="font-semibold mb-2">Components</h2>
        <div className="relative">
          <Search className="absolute left-2 top-2.5 h-4 w-4 text-muted-foreground" />
          <Input placeholder="Search components..." className="pl-8" />
        </div>
      </div>

      <ScrollArea className="flex-1">
        <div className="p-4 space-y-6">
          {Object.entries(groupedComponents).map(([category, components]) => (
            <div key={category}>
              <h3 className="text-sm font-medium text-muted-foreground mb-3 capitalize">
                {category}
              </h3>
              <div className="flex flex-col space-y-2">
                {components.map((component) => (
                  <DraggableComponent
                    key={component.id}
                    id={component.id}
                    name={component.component_name}
                    category={category}
                    icon={component.icon}
                  />
                ))}
              </div>
            </div>
          ))}
        </div>
      </ScrollArea>
    </div>
  );
}
