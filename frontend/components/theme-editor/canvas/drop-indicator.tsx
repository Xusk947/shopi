'use client';

import { useDroppable } from '@dnd-kit/core';
import { cn } from '@/lib/utils';

interface DropIndicatorProps {
  position: number;
}

export function DropIndicator({ position }: DropIndicatorProps) {
  const { isOver, setNodeRef } = useDroppable({
    id: `drop-zone-${position}`,
    data: {
      type: 'drop-zone',
      position,
    },
  });

  return (
    <div
      ref={setNodeRef}
      className={cn(
        'relative transition-all duration-200',
        isOver ? 'h-10 my-2' : 'h-2 hover:h-4'
      )}
    >
      <div
        className={cn(
          'absolute inset-0 flex items-center justify-center rounded-md border-2 border-dashed transition-all',
          isOver
            ? 'border-primary bg-primary/10 opacity-100'
            : 'border-transparent opacity-0',
          // Show a subtle line when not dragging over but it exists in the list
          !isOver && 'border-b-2 border-primary/0 hover:border-primary/50'
        )}
      >
        {isOver && (
          <span className="text-xs font-medium text-primary">Drop here</span>
        )}
      </div>

      {/* Permanent thin line for visual guidance on hover (css driven) */}
      <div
        className={cn(
          "absolute left-0 right-0 top-1/2 -translate-y-1/2 h-0.5 bg-primary/50 transition-opacity",
          isOver ? "opacity-0" : "opacity-0 hover:opacity-100"
        )}
      />
    </div>
  );
}
