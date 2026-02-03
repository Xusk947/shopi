'use client';

import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { PagesTree } from './pages-tree';
import { ComponentsPalette } from './components-palette';
import { LayoutsPanel } from './layouts-panel';

export function Sidebar() {
  return (
    <div className="h-full flex flex-col">
      <Tabs defaultValue="pages" className="flex-1 flex flex-col">
        <div className="px-4 pt-4">
          <TabsList className="w-full">
            <TabsTrigger value="pages" className="flex-1">
              Pages
            </TabsTrigger>
            <TabsTrigger value="components" className="flex-1">
              Components
            </TabsTrigger>
            <TabsTrigger value="layouts" className="flex-1">
              Layouts
            </TabsTrigger>
          </TabsList>
        </div>

        <div className="flex-1 overflow-y-auto px-4 pb-4">
          <TabsContent value="pages" className="mt-4">
            <PagesTree />
          </TabsContent>

          <TabsContent value="components" className="mt-4">
            <ComponentsPalette />
          </TabsContent>

          <TabsContent value="layouts" className="mt-4">
            <LayoutsPanel />
          </TabsContent>
        </div>
      </Tabs>
    </div>
  );
}
