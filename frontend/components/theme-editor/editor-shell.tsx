"use client";

import { useEditorStore } from "@/stores/editor-store";
import { Monitor, Tablet, Smartphone, Save, Undo2, Redo2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { toast } from "sonner";

export function EditorShell({ children }: { children: React.ReactNode }) {
  const {
    previewMode,
    setPreviewMode,
    isDirty,
    isSaving,
    save,
    undo,
    redo,
    canUndo,
    canRedo,
  } = useEditorStore();

  const handleSave = async () => {
    try {
      await save();
      toast.success("Changes saved successfully");
    } catch (error) {
      toast.error("Failed to save changes");
    }
  };

  const deviceIcons = {
    desktop: Monitor,
    tablet: Tablet,
    mobile: Smartphone,
  };

  return (
    <div className="flex flex-col h-screen bg-background">
      {/* Top toolbar */}
      <header className="h-14 border-b flex items-center justify-between px-4">
        <div className="flex items-center gap-2">
          <h1 className="text-lg font-semibold">Theme Editor</h1>
          {isDirty && (
            <span className="text-xs text-muted-foreground">
              (Unsaved changes)
            </span>
          )}
        </div>

        <div className="flex items-center gap-2">
          {/* Undo/Redo */}
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              size="icon"
              onClick={undo}
              disabled={!canUndo()}
              title="Undo"
            >
              <Undo2 className="h-4 w-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onClick={redo}
              disabled={!canRedo()}
              title="Redo"
            >
              <Redo2 className="h-4 w-4" />
            </Button>
          </div>

          <Separator orientation="vertical" className="h-6" />

          {/* Device preview modes */}
          <div className="flex items-center gap-1 bg-muted rounded-md p-1">
            {(["desktop", "tablet", "mobile"] as const).map((mode) => {
              const Icon = deviceIcons[mode];
              return (
                <Button
                  key={mode}
                  variant={previewMode === mode ? "secondary" : "ghost"}
                  size="icon"
                  onClick={() => setPreviewMode(mode)}
                  className="h-8 w-8"
                  title={mode.charAt(0).toUpperCase() + mode.slice(1)}
                >
                  <Icon className="h-4 w-4" />
                </Button>
              );
            })}
          </div>

          <Separator orientation="vertical" className="h-6" />

          {/* Save button */}
          <Button
            onClick={handleSave}
            disabled={!isDirty || isSaving}
            className="gap-2"
          >
            <Save className="h-4 w-4" />
            {isSaving ? "Saving..." : "Save"}
          </Button>
        </div>
      </header>

      {/* Main editor area */}
      <div className="flex-1 overflow-hidden">{children}</div>
    </div>
  );
}
