"use client";

import { useState } from "react";
import { useEditorStore } from "@/stores/editor-store";
import { Button } from "@/components/ui/button";
import { FileText, ChevronRight, ChevronDown, Plus } from "lucide-react";
import { cn } from "@/lib/utils";

export function PagesTree() {
  const { currentPage, setCurrentPage } = useEditorStore();
  const [expandedPages, setExpandedPages] = useState<Set<string>>(new Set());

  // Mock pages data - will be replaced with actual API data
  const mockPages = [
    { id: "1", name: "Home", slug: "home", is_published: true },
    { id: "2", name: "Products", slug: "products", is_published: true },
    { id: "3", name: "About", slug: "about", is_published: false },
  ];

  const toggleExpand = (pageId: string) => {
    setExpandedPages((prev) => {
      const next = new Set(prev);
      if (next.has(pageId)) {
        next.delete(pageId);
      } else {
        next.add(pageId);
      }
      return next;
    });
  };

  return (
    <div className="space-y-1">
      <div className="flex items-center justify-between mb-2">
        <h3 className="text-sm font-semibold">Pages</h3>
        <Button variant="ghost" size="icon" className="h-6 w-6">
          <Plus className="h-3 w-3" />
        </Button>
      </div>

      {mockPages.map((page) => {
        const isExpanded = expandedPages.has(page.id);
        const isSelected = currentPage?.id === page.id;

        return (
          <div key={page.id}>
            <div
              onClick={() => {
                setCurrentPage(page as any);
              }}
              className={cn(
                "w-full flex items-center gap-2 px-2 py-1.5 rounded-md text-sm hover:bg-accent transition-colors cursor-pointer",
                isSelected && "bg-accent",
              )}
            >
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  toggleExpand(page.id);
                }}
                className="p-0.5 hover:bg-accent-foreground/10 rounded"
                type="button"
              >
                {isExpanded ? (
                  <ChevronDown className="h-3 w-3" />
                ) : (
                  <ChevronRight className="h-3 w-3" />
                )}
              </button>

              <FileText className="h-4 w-4 text-muted-foreground" />

              <span className="flex-1 text-left truncate">{page.name}</span>

              {!page.is_published && (
                <span className="text-xs text-muted-foreground bg-muted px-1.5 py-0.5 rounded">
                  Draft
                </span>
              )}
            </div>

            {isExpanded && (
              <div className="ml-6 mt-1 space-y-1">
                <div className="text-xs text-muted-foreground pl-2 py-1">
                  <div className="flex justify-between">
                    <span>Slug:</span>
                    <span className="font-mono">/{page.slug}</span>
                  </div>
                </div>
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}
