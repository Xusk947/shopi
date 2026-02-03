"use client";

import { useEditorStore, ComponentTree } from "@/stores/editor-store";
import { Button } from "@/components/ui/button";
import { Plus, Trash2, GripVertical } from "lucide-react";
import { cn } from "@/lib/utils";

interface BlocksManagerProps {
  component: ComponentTree;
}

export function BlocksManager({ component }: BlocksManagerProps) {
  const { addBlock, removeBlock, selectBlock, selectedBlockId } =
    useEditorStore();

  if (!component.schema?.blocks || component.schema.blocks.length === 0) {
    return null;
  }

  const availableBlockTypes = component.schema.blocks;

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <h4 className="text-sm font-medium">Blocks</h4>
      </div>

      {/* Existing blocks */}
      {component.blocks.length > 0 ? (
        <div className="space-y-2">
          {component.blocks.map((block) => {
            const blockSchema = availableBlockTypes.find(
              (b) => b.type === block.type,
            );
            const isSelected = selectedBlockId === block.id;

            return (
              <div
                key={block.id}
                className={cn(
                  "flex items-center gap-2 p-2 rounded-md border transition-colors cursor-pointer",
                  isSelected
                    ? "border-primary bg-primary/5"
                    : "border-border hover:bg-accent",
                )}
                onClick={() => selectBlock(component.id, block.id)}
              >
                <GripVertical className="h-4 w-4 text-muted-foreground cursor-move" />
                <div className="flex-1 min-w-0">
                  <div className="text-sm font-medium truncate">
                    {blockSchema?.name || block.type}
                  </div>
                  {Object.keys(block.settings).length > 0 && (
                    <div className="text-xs text-muted-foreground">
                      {Object.keys(block.settings).length} settings configured
                    </div>
                  )}
                </div>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-6 w-6 hover:bg-destructive hover:text-destructive-foreground"
                  onClick={(e) => {
                    e.stopPropagation();
                    removeBlock(component.id, block.id);
                  }}
                >
                  <Trash2 className="h-3 w-3" />
                </Button>
              </div>
            );
          })}
        </div>
      ) : (
        <div className="text-xs text-muted-foreground text-center py-4 border border-dashed rounded-md">
          No blocks added yet
        </div>
      )}

      {/* Add block buttons */}
      <div className="space-y-2">
        <div className="text-xs font-medium text-muted-foreground">
          Add Block
        </div>
        {availableBlockTypes.map((blockType) => {
          const existingCount = component.blocks.filter(
            (b) => b.type === blockType.type,
          ).length;
          const isLimitReached =
            blockType.limit && existingCount >= blockType.limit;

          return (
            <Button
              key={blockType.type}
              variant="outline"
              size="sm"
              className="w-full justify-start"
              onClick={() => addBlock(component.id, blockType.type)}
              disabled={!!isLimitReached}
            >
              <Plus className="h-3 w-3 mr-2" />
              {blockType.name}
              {blockType.limit && (
                <span className="ml-auto text-xs text-muted-foreground">
                  {existingCount}/{blockType.limit}
                </span>
              )}
            </Button>
          );
        })}
      </div>
    </div>
  );
}
