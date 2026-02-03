import { StateCreator } from "zustand";
import { EditorStore } from "./types";

export interface HistorySlice {
    history: EditorStore["history"];
    historyIndex: EditorStore["historyIndex"];

    undo: () => void;
    redo: () => void;
    canUndo: () => boolean;
    canRedo: () => boolean;
    addToHistory: () => void;
}

export const createHistorySlice: StateCreator<
    EditorStore,
    [["zustand/devtools", never], ["zustand/immer", never]],
    [],
    HistorySlice
> = (set, get) => ({
    history: [[]],
    historyIndex: 0,

    addToHistory: () => {
        const { components, history, historyIndex } = get();

        set((state) => {
            // Remove any history after current index
            state.history = state.history.slice(0, historyIndex + 1);
            // Add new state using JSON serialization for deep copy
            state.history.push(JSON.parse(JSON.stringify(components)));
            state.historyIndex = state.history.length - 1;

            // Limit history to 50 entries
            if (state.history.length > 50) {
                state.history = state.history.slice(-50);
                state.historyIndex = state.history.length - 1;
            }
        });
    },

    undo: () => {
        const { historyIndex, history } = get();
        if (historyIndex > 0) {
            set((state) => {
                state.historyIndex = historyIndex - 1;
                state.components = JSON.parse(
                    JSON.stringify(history[historyIndex - 1]),
                );
                state.isDirty = true;
            });
        }
    },

    redo: () => {
        const { historyIndex, history } = get();
        if (historyIndex < history.length - 1) {
            set((state) => {
                state.historyIndex = historyIndex + 1;
                state.components = JSON.parse(
                    JSON.stringify(history[historyIndex + 1]),
                );
                state.isDirty = true;
            });
        }
    },

    canUndo: () => {
        const { historyIndex } = get();
        return historyIndex > 0;
    },

    canRedo: () => {
        const { historyIndex, history } = get();
        return historyIndex < history.length - 1;
    },
});
