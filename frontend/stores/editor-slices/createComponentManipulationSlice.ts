import { StateCreator } from "zustand";
import {
    EditorStore,
    ComponentTree,
    ComponentBlock,
    ComponentSchema,
} from "./types";

export interface ComponentManipulationSlice {
    selectedComponentId: EditorStore["selectedComponentId"];
    selectedBlockId: EditorStore["selectedBlockId"];
    sidebarCollapsed: EditorStore["sidebarCollapsed"];
    propertyPanelOpen: EditorStore["propertyPanelOpen"];

    selectComponent: (id: string | null) => void;
    selectBlock: (componentId: string, blockId: string) => void;
    deselectAll: () => void;
    moveComponent: (activeId: string, overId: string) => void;
    addComponent: (componentId: string, position?: number) => void;
    removeComponent: (id: string) => void;
    updateComponentSettings: (id: string, settings: Record<string, any>) => void;
    addBlock: (componentId: string, blockType: string) => void;
    removeBlock: (componentId: string, blockId: string) => void;
    updateBlockSettings: (
        componentId: string,
        blockId: string,
        settings: Record<string, any>,
    ) => void;
    moveBlock: (
        componentId: string,
        activeBlockId: string,
        overBlockId: string,
    ) => void;
}

export const createComponentManipulationSlice: StateCreator<
    EditorStore,
    [["zustand/devtools", never], ["zustand/immer", never]],
    [],
    ComponentManipulationSlice
> = (set, get) => ({
    selectedComponentId: null,
    selectedBlockId: null,
    sidebarCollapsed: false,
    propertyPanelOpen: false,

    selectComponent: (id) =>
        set((state) => {
            state.selectedComponentId = id;
            state.selectedBlockId = null;
            state.propertyPanelOpen = id !== null;
        }),

    selectBlock: (componentId, blockId) =>
        set((state) => {
            state.selectedComponentId = componentId;
            state.selectedBlockId = blockId;
            state.propertyPanelOpen = true;
        }),

    deselectAll: () =>
        set((state) => {
            state.selectedComponentId = null;
            state.selectedBlockId = null;
            state.propertyPanelOpen = false;
        }),

    moveComponent: (activeId, overId) =>
        set((state) => {
            const components = state.components;
            const activeIndex = components.findIndex((c) => c.id === activeId);
            const overIndex = components.findIndex((c) => c.id === overId);

            if (activeIndex !== -1 && overIndex !== -1) {
                const [movedComponent] = components.splice(activeIndex, 1);
                components.splice(overIndex, 0, movedComponent);

                components.forEach((c, index) => {
                    c.display_order = index;
                });

                state.isDirty = true;
                get().addToHistory();
            }
        }),

    addComponent: (componentId, position) =>
        set((state) => {
            console.log("addComponent called:", {
                componentId,
                position,
                availableComponents: state.availableComponents,
            });

            const availableComponent = state.availableComponents.find(
                (c) => c.id === componentId,
            );

            console.log("Found available component:", availableComponent);

            if (availableComponent) {
                const newComponent: ComponentTree = {
                    id: `temp-${Date.now()}`,
                    component_id: componentId,
                    name: availableComponent.component_name,
                    display_order: position ?? state.components.length,
                    settings:
                        (availableComponent.default_props as Record<string, any>) || {},
                    blocks: [],
                    schema: availableComponent.schema as unknown as ComponentSchema,
                };

                console.log("Created new component:", newComponent);

                if (position !== undefined) {
                    state.components.splice(position, 0, newComponent);
                    state.components.forEach((c, index) => {
                        c.display_order = index;
                    });
                } else {
                    state.components.push(newComponent);
                }

                console.log("Updated components:", state.components);

                state.selectedComponentId = newComponent.id;
                state.propertyPanelOpen = true;
                state.isDirty = true;
                get().addToHistory();
            } else {
                console.error(
                    "Component not found in availableComponents:",
                    componentId,
                );
            }
        }),

    removeComponent: (id) =>
        set((state) => {
            const index = state.components.findIndex((c) => c.id === id);
            if (index !== -1) {
                state.components.splice(index, 1);
                state.components.forEach((c, i) => {
                    c.display_order = i;
                });

                if (state.selectedComponentId === id) {
                    state.selectedComponentId = null;
                    state.selectedBlockId = null;
                    state.propertyPanelOpen = false;
                }

                state.isDirty = true;
                get().addToHistory();
            }
        }),

    updateComponentSettings: (id, settings) =>
        set((state) => {
            const component = state.components.find((c) => c.id === id);
            if (component) {
                component.settings = { ...component.settings, ...settings };
                state.isDirty = true;
            }
        }),

    addBlock: (componentId, blockType) =>
        set((state) => {
            const component = state.components.find((c) => c.id === componentId);
            if (component) {
                const blockSchema = component.schema?.blocks?.find(
                    (b) => b.type === blockType,
                );

                if (blockSchema) {
                    const existingBlocksOfType = component.blocks.filter(
                        (b) => b.type === blockType,
                    );
                    if (
                        blockSchema.limit &&
                        existingBlocksOfType.length >= blockSchema.limit
                    ) {
                        return;
                    }

                    const newBlock: ComponentBlock = {
                        id: `block-${Date.now()}`,
                        type: blockType,
                        settings: {},
                    };

                    component.blocks.push(newBlock);
                    state.selectedBlockId = newBlock.id;
                    state.isDirty = true;
                    get().addToHistory();
                }
            }
        }),

    removeBlock: (componentId, blockId) =>
        set((state) => {
            const component = state.components.find((c) => c.id === componentId);
            if (component) {
                const index = component.blocks.findIndex((b) => b.id === blockId);
                if (index !== -1) {
                    component.blocks.splice(index, 1);

                    if (state.selectedBlockId === blockId) {
                        state.selectedBlockId = null;
                    }

                    state.isDirty = true;
                    get().addToHistory();
                }
            }
        }),

    updateBlockSettings: (componentId, blockId, settings) =>
        set((state) => {
            const component = state.components.find((c) => c.id === componentId);
            if (component) {
                const block = component.blocks.find((b) => b.id === blockId);
                if (block) {
                    block.settings = { ...block.settings, ...settings };
                    state.isDirty = true;
                }
            }
        }),

    moveBlock: (componentId, activeBlockId, overBlockId) =>
        set((state) => {
            const component = state.components.find((c) => c.id === componentId);
            if (component) {
                const blocks = component.blocks;
                const activeIndex = blocks.findIndex((b) => b.id === activeBlockId);
                const overIndex = blocks.findIndex((b) => b.id === overBlockId);

                if (activeIndex !== -1 && overIndex !== -1) {
                    const [movedBlock] = blocks.splice(activeIndex, 1);
                    blocks.splice(overIndex, 0, movedBlock);

                    state.isDirty = true;
                    get().addToHistory();
                }
            }
        }),
});
