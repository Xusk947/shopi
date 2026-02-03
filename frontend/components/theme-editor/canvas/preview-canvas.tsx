"use client";

import { useEditorStore, ComponentTree } from "@/stores/editor-store";
import { DeviceFrame } from "./device-frame";
import { SortableComponent } from "../dnd/sortable-component";
import { DropIndicator } from "./drop-indicator";
import { useDroppable } from "@dnd-kit/core";
import {
  SortableContext,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";

export function PreviewCanvas() {
  const { components, currentPage, deselectAll } = useEditorStore();

  if (!currentPage) {
    return (
      <DeviceFrame>
        <div className="flex items-center justify-center h-full p-8">
          <div className="text-center space-y-4">
            <h2 className="text-2xl font-bold">No Page Selected</h2>
            <p className="text-muted-foreground">
              Select a page from the sidebar to start editing
            </p>
          </div>
        </div>
      </DeviceFrame>
    );
  }

  if (components.length === 0) {
    return <EmptyCanvas onDeselect={deselectAll} />;
  }

  return (
    <DeviceFrame>
      <div className="min-h-full p-4 space-y-2" onClick={() => deselectAll()}>
        <DropIndicator position={0} />

        <SortableContext
          items={components.map((c) => c.id)}
          strategy={verticalListSortingStrategy}
        >
          {components.map((component, index) => (
            <div key={component.id}>
              <SortableComponent component={component}>
                <ComponentPreview component={component} />
              </SortableComponent>
              <DropIndicator position={index + 1} />
            </div>
          ))}
        </SortableContext>
      </div>
    </DeviceFrame>
  );
}

function EmptyCanvas({ onDeselect }: { onDeselect: () => void }) {
  const { setNodeRef, isOver } = useDroppable({
    id: "empty-canvas",
    data: { type: "drop-zone", position: 0 },
  });

  return (
    <DeviceFrame>
      <div
        ref={setNodeRef}
        className="flex items-center justify-center h-full p-8 min-h-[500px]"
        onClick={() => onDeselect()}
      >
        <div className="text-center space-y-4 max-w-md">
          <h2 className="text-2xl font-bold">Empty Canvas</h2>
          <p className="text-muted-foreground">
            Drag components from the sidebar to start building your page
          </p>
          <div
            className={`border-2 border-dashed rounded-lg p-8 transition-all ${
              isOver
                ? "border-primary bg-primary/10 scale-105"
                : "border-muted-foreground/30"
            }`}
          >
            <p className="text-sm text-muted-foreground">
              {isOver
                ? "Drop component here"
                : "Drop your first component here"}
            </p>
          </div>
        </div>
      </div>
    </DeviceFrame>
  );
}

function ComponentPreview({ component }: { component: ComponentTree }) {
  // This will be replaced with actual component rendering
  return (
    <div className="p-6 bg-card rounded-md border">
      <h3 className="font-semibold mb-2">{component.name}</h3>
      <div className="text-sm text-muted-foreground space-y-1">
        <p>Component ID: {component.component_id}</p>
        {Object.keys(component.settings).length > 0 && (
          <p>Settings: {Object.keys(component.settings).length} configured</p>
        )}
        {component.blocks.length > 0 && (
          <p>Blocks: {component.blocks.length}</p>
        )}
      </div>
    </div>
  );
}
