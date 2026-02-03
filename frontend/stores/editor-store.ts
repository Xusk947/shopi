import { create } from "zustand";
import { immer } from "zustand/middleware/immer";
import { devtools } from "zustand/middleware";
import { EditorStore } from "./editor-slices/types";
import { createPageSlice } from "./editor-slices/createPageSlice";
import { createComponentManipulationSlice } from "./editor-slices/createComponentManipulationSlice";
import { createHistorySlice } from "./editor-slices/createHistorySlice";
import { createUISlice } from "./editor-slices/createUISlice";

// Re-export types for backward compatibility
export * from "./editor-slices/types";

export const useEditorStore = create<EditorStore>()(
  devtools(
    immer((...a) => ({
      ...createPageSlice(...a),
      ...createComponentManipulationSlice(...a),
      ...createHistorySlice(...a),
      ...createUISlice(...a),
    })),
    { name: "EditorStore" },
  ),
);
