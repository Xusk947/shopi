import { StateCreator } from "zustand";
import { EditorStore, PreviewMode } from "./types";

export interface UISlice {
    previewMode: EditorStore["previewMode"];
    setPreviewMode: (mode: PreviewMode) => void;
    toggleSidebar: () => void;
    togglePropertyPanel: () => void;
}

export const createUISlice: StateCreator<
    EditorStore,
    [["zustand/devtools", never], ["zustand/immer", never]],
    [],
    UISlice
> = (set) => ({
    previewMode: "desktop",

    setPreviewMode: (mode) =>
        set((state) => {
            state.previewMode = mode;
        }),

    toggleSidebar: () =>
        set((state) => {
            state.sidebarCollapsed = !state.sidebarCollapsed;
        }),

    togglePropertyPanel: () =>
        set((state) => {
            state.propertyPanelOpen = !state.propertyPanelOpen;
        }),
});
