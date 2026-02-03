'use client';

import { useEditorStore } from '@/stores/editor-store';
import { cn } from '@/lib/utils';

interface EditorLayoutProps {
  sidebar: React.ReactNode;
  canvas: React.ReactNode;
  propertyPanel: React.ReactNode;
}

export function EditorLayout({
  sidebar,
  canvas,
  propertyPanel,
}: EditorLayoutProps) {
  const { sidebarCollapsed, propertyPanelOpen } = useEditorStore();

  return (
    <div className="flex h-full overflow-hidden">
      {/* Sidebar */}
      <aside
        className={cn(
          'border-r bg-muted/30 transition-all duration-300 overflow-y-auto',
          sidebarCollapsed ? 'w-0' : 'w-[280px]'
        )}
      >
        {!sidebarCollapsed && sidebar}
      </aside>

      {/* Canvas */}
      <main className="flex-1 min-w-0 overflow-y-auto bg-muted/10">
        {canvas}
      </main>

      {/* Property Panel */}
      <aside
        className={cn(
          'border-l bg-background transition-all duration-300 overflow-y-auto',
          propertyPanelOpen ? 'w-[350px]' : 'w-0'
        )}
      >
        {propertyPanelOpen && propertyPanel}
      </aside>
    </div>
  );
}
