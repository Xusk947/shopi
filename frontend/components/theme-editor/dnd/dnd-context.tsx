"use client";

import {
  DndContext,
  DragEndEvent,
  DragOverlay,
  DragStartEvent,
  PointerSensor,
  useSensor,
  useSensors,
} from "@dnd-kit/core";
import { useState } from "react";
import { useEditorStore } from "@/stores/editor-store";

interface EditorDndContextProps {
  children: React.ReactNode;
}

export function EditorDndContext({ children }: EditorDndContextProps) {
  const { moveComponent, addComponent } = useEditorStore();
  const [activeId, setActiveId] = useState<string | null>(null);

  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: {
        distance: 8,
      },
    }),
  );

  const handleDragStart = (event: DragStartEvent) => {
    setActiveId(event.active.id as string);
  };

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;

    if (!over) {
      setActiveId(null);
      return;
    }

    const activeData = active.data.current;
    const overData = over.data.current;

    console.log("DragEnd:", { activeData, overData });

    // Adding new component from palette
    if (activeData?.type === "component") {
      if (overData?.type === "drop-zone") {
        const position = overData.position as number | undefined;
        console.log("Adding component at position:", position);
        addComponent(activeData.componentId, position);
      } else {
        // Drop on canvas without specific drop zone - add to end
        console.log("Adding component to end");
        addComponent(activeData.componentId);
      }
    }

    // Reordering existing components
    if (
      activeData?.type === "existing-component" &&
      overData?.type === "existing-component"
    ) {
      moveComponent(active.id as string, over.id as string);
    }

    setActiveId(null);
  };

  return (
    <DndContext
      sensors={sensors}
      onDragStart={handleDragStart}
      onDragEnd={handleDragEnd}
    >
      {children}
      <DragOverlay>
        {activeId ? (
          <div className="bg-primary text-primary-foreground px-4 py-2 rounded-md shadow-lg">
            Dragging component
          </div>
        ) : null}
      </DragOverlay>
    </DndContext>
  );
}
