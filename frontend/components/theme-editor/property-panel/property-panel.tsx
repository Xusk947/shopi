"use client";

import { useEditorStore } from "@/stores/editor-store";
import { Button } from "@/components/ui/button";
import { X, ChevronLeft } from "lucide-react";
import { Separator } from "@/components/ui/separator";
import { SchemaForm } from "./schema-form";
import { BlocksManager } from "./blocks-manager";
import { ScrollArea } from "@/components/ui/scroll-area";

export function PropertyPanel() {
  const {
    components,
    selectedComponentId,
    selectedBlockId,
    togglePropertyPanel,
    deselectAll,
  } = useEditorStore();

  const selectedComponent = components.find(
    (c) => c.id === selectedComponentId,
  );
  const selectedBlock = selectedComponent?.blocks.find(
    (b) => b.id === selectedBlockId,
  );

  if (!selectedComponent) {
    return (
      <div className="flex items-center justify-center h-full p-4 text-center">
        <div className="text-muted-foreground">
          <p className="text-sm">No component selected</p>
          <p className="text-xs mt-2">
            Click on a component to edit its properties
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between p-4 border-b">
        <div className="flex items-center gap-2">
          {selectedBlockId && (
            <Button
              variant="ghost"
              size="icon"
              className="h-6 w-6"
              onClick={() =>
                useEditorStore.getState().selectBlock(selectedComponentId!, "")
              }
            >
              <ChevronLeft className="h-4 w-4" />
            </Button>
          )}
          <div>
            <h3 className="font-semibold text-sm">
              {selectedBlock ? "Block Settings" : selectedComponent.name}
            </h3>
            {selectedBlock && (
              <p className="text-xs text-muted-foreground">
                {selectedBlock.type}
              </p>
            )}
          </div>
        </div>
        <Button
          variant="ghost"
          size="icon"
          className="h-6 w-6"
          onClick={() => deselectAll()}
        >
          <X className="h-4 w-4" />
        </Button>
      </div>

      {/* Content */}
      <ScrollArea className="flex-1">
        <div className="p-4 space-y-6">
          {selectedBlockId ? (
            // Block settings
            <>
              {selectedBlock && selectedComponent.schema?.blocks && (
                <SchemaForm
                  schema={
                    selectedComponent.schema.blocks.find(
                      (b) => b.type === selectedBlock.type,
                    )?.settings || []
                  }
                  values={selectedBlock.settings}
                  onChange={(settings) => {
                    useEditorStore
                      .getState()
                      .updateBlockSettings(
                        selectedComponentId!,
                        selectedBlockId,
                        settings,
                      );
                  }}
                />
              )}
            </>
          ) : (
            // Component settings
            <>
              {selectedComponent.schema?.settings && (
                <>
                  <div>
                    <h4 className="text-sm font-medium mb-3">
                      Component Settings
                    </h4>
                    <SchemaForm
                      schema={selectedComponent.schema.settings}
                      values={selectedComponent.settings}
                      onChange={(settings) => {
                        useEditorStore
                          .getState()
                          .updateComponentSettings(
                            selectedComponentId!,
                            settings,
                          );
                      }}
                    />
                  </div>

                  {selectedComponent.schema.blocks &&
                    selectedComponent.schema.blocks.length > 0 && (
                      <>
                        <Separator />
                        <BlocksManager component={selectedComponent} />
                      </>
                    )}
                </>
              )}
            </>
          )}
        </div>
      </ScrollArea>
    </div>
  );
}
