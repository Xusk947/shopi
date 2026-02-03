'use client';

import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { ComponentTree } from '@/stores/editor-store';
import { ComponentWrapper } from '../canvas/component-wrapper';

interface SortableComponentProps {
  component: ComponentTree;
  children: React.ReactNode;
}

export function SortableComponent({ component, children }: SortableComponentProps) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({
    id: component.id,
    data: {
      type: 'existing-component',
      component,
    },
  });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  };

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <ComponentWrapper component={component}>
        {children}
      </ComponentWrapper>
    </div>
  );
}
