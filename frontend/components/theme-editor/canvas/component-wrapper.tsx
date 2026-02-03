'use client';

import { useEditorStore, ComponentTree } from '@/stores/editor-store';
import { cn } from '@/lib/utils';
import { Settings, Trash2, GripVertical } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface ComponentWrapperProps {
  component: ComponentTree;
  children: React.ReactNode;
}

export function ComponentWrapper({ component, children }: ComponentWrapperProps) {
  const { selectedComponentId, selectComponent, removeComponent } = useEditorStore();
  const isSelected = selectedComponentId === component.id;

  return (
    <div
      className={cn(
        'relative group transition-all',
        isSelected && 'ring-2 ring-primary ring-offset-2'
      )}
      onClick={(e) => {
        e.stopPropagation();
        selectComponent(component.id);
      }}
    >
      {/* Visual Indication on Hover */}
      <div className="absolute inset-0 border-2 border-transparent group-hover:border-primary/20 pointer-events-none transition-colors" />

      {/* Hover/Selection Toolbar */}
      <div className={cn(
        "absolute top-0 left-0 right-0 z-10 transform -translate-y-full transition-opacity duration-200 px-4", // Added px-4 so it aligns better visually usually
        isSelected ? "opacity-100" : "opacity-0 group-hover:opacity-100"
      )}>
        <div className="flex items-center gap-1 bg-primary text-primary-foreground px-2 py-1 rounded-t-md text-xs shadow-md mx-auto w-fit md:w-full md:mx-0">
          <GripVertical className="h-3 w-3 cursor-move flex-shrink-0" />
          <span className="flex-1 font-medium truncate ml-1">{component.name}</span>

          <Button
            variant="ghost"
            size="icon"
            className="h-6 w-6 hover:bg-primary-foreground/20 flex-shrink-0"
            onClick={(e) => {
              e.stopPropagation();
              selectComponent(component.id);
            }}
            title="Settings"
          >
            <Settings className="h-3.5 w-3.5" />
          </Button>

          <Button
            variant="ghost"
            size="icon"
            className="h-6 w-6 hover:bg-destructive hover:text-destructive-foreground flex-shrink-0"
            onClick={(e) => {
              e.stopPropagation();
              removeComponent(component.id);
            }}
            title="Remove Component"
          >
            <Trash2 className="h-3.5 w-3.5" />
          </Button>
        </div>
      </div>

      {/* Component Content - Prevent clicks from triggering internal logic while editing if needed */}
      <div className={cn('min-h-[50px] bg-background', isSelected && '')}>
        {children}
      </div>
    </div>
  );
}
