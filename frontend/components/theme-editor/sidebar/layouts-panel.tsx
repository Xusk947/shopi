'use client';

import { useEditorStore } from '@/stores/editor-store';
import { Button } from '@/components/ui/button';
import { LayoutGrid, Plus, Settings } from 'lucide-react';
import { cn } from '@/lib/utils';

export function LayoutsPanel() {
  const { layouts } = useEditorStore();

  // Mock layouts data - will be replaced with actual API data
  const mockLayouts = [
    { id: '1', name: 'Default Layout', is_default: true, header_count: 1, footer_count: 1 },
    { id: '2', name: 'Minimal Layout', is_default: false, header_count: 1, footer_count: 0 },
  ];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-semibold">Layouts</h3>
        <Button variant="ghost" size="icon" className="h-6 w-6">
          <Plus className="h-3 w-3" />
        </Button>
      </div>

      <div className="text-xs text-muted-foreground bg-muted p-2 rounded-md">
        Layouts define the header and footer structure for your pages
      </div>

      <div className="space-y-2">
        {mockLayouts.map((layout) => (
          <div
            key={layout.id}
            className={cn(
              'p-3 rounded-md border bg-card hover:bg-accent transition-colors',
              layout.is_default && 'border-primary'
            )}
          >
            <div className="flex items-start justify-between gap-2">
              <div className="flex items-center gap-2 flex-1 min-w-0">
                <LayoutGrid className="h-4 w-4 text-muted-foreground flex-shrink-0" />
                <div className="flex-1 min-w-0">
                  <div className="font-medium text-sm truncate">{layout.name}</div>
                  <div className="text-xs text-muted-foreground mt-1">
                    Header: {layout.header_count} • Footer: {layout.footer_count}
                  </div>
                </div>
              </div>
              <Button variant="ghost" size="icon" className="h-6 w-6 flex-shrink-0">
                <Settings className="h-3 w-3" />
              </Button>
            </div>

            {layout.is_default && (
              <div className="mt-2 pt-2 border-t">
                <span className="text-xs text-primary font-medium">Default Layout</span>
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
