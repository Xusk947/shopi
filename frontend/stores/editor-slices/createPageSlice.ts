import { StateCreator } from "zustand";
import { EditorStore, ComponentSchema, ComponentTree } from "./types";
import Client, { Local } from "@/lib/client";

export interface PageSlice {
    currentPage: EditorStore["currentPage"];
    components: EditorStore["components"];
    layouts: EditorStore["layouts"];
    availableComponents: EditorStore["availableComponents"];
    isDirty: boolean;
    isSaving: boolean;
    client: EditorStore["client"];

    setCurrentPage: (page: EditorStore["currentPage"]) => void;
    setComponents: (components: EditorStore["components"]) => void;
    setLayouts: (layouts: EditorStore["layouts"]) => void;
    setAvailableComponents: (components: EditorStore["availableComponents"]) => void;
    setClient: (client: Client) => void;
    save: () => Promise<void>;
    load: (pageId: string, themeId: string) => Promise<void>;
}

export const createPageSlice: StateCreator<
    EditorStore,
    [["zustand/devtools", never], ["zustand/immer", never]],
    [],
    PageSlice
> = (set, get) => ({
    currentPage: null,
    components: [],
    layouts: [],
    availableComponents: [],
    isDirty: false,
    isSaving: false,
    // Initialize with unauthenticated client, can be updated via setClient
    client: new Client(Local),

    setCurrentPage: (page) =>
        set((state) => {
            state.currentPage = page;
        }),

    setComponents: (components) =>
        set((state) => {
            state.components = components;
            state.history = [components];
            state.historyIndex = 0;
            state.isDirty = false;
        }),

    setLayouts: (layouts) =>
        set((state) => {
            state.layouts = layouts;
        }),

    setAvailableComponents: (components) =>
        set((state) => {
            state.availableComponents = components;
        }),

    setClient: (client) =>
        set((state) => {
            state.client = client;
        }),

    save: async () => {
        set((state) => {
            state.isSaving = true;
        });

        const { client } = get();

        try {
            const { currentPage, components } = get();
            if (!currentPage) {
                throw new Error("No page selected");
            }

            const promises = components.map(async (comp) => {
                if (comp.id.startsWith("temp-")) {
                    // Create new
                    await client.themes.AddComponentToPage(currentPage.id, {
                        page_id: currentPage.id,
                        component_id: comp.component_id,
                        section: "main",
                        sort_order: comp.display_order,
                        props: comp.settings,
                        conditions: {},
                    });
                } else {
                    // Update existing
                    await client.themes.UpdatePageComponent(comp.id, {
                        sort_order: comp.display_order,
                        props: comp.settings,
                        conditions: {},
                        is_active: true,
                    });
                }
            });

            await Promise.all(promises);

            set((state) => {
                state.isDirty = false;
                state.isSaving = false;
            });
        } catch (error) {
            console.error("Failed to save:", error);
            set((state) => {
                state.isSaving = false;
            });
            throw error;
        }
    },

    load: async (pageId, themeId) => {
        const { client } = get();
        try {
            const [pageData, layoutsData, componentsData] = await Promise.all([
                client.themes.GetPageWithComponents(pageId),
                client.themes.ListLayouts(themeId),
                client.themes.ListComponents(themeId),
            ]);

            console.log("Loaded page data:", pageData);

            set((state) => {
                state.currentPage = pageData.page;

                // Map backend components to editor format
                state.components = pageData.components.map((c) => ({
                    id: c.page_component.id,
                    component_id: c.component.id,
                    name: c.component.component_name || "Untitled Component",
                    display_order: c.page_component.sort_order,
                    settings: c.page_component.props as Record<string, any>,
                    blocks: [], // TODO: Handle blocks if/when added to backend model
                    // Cast the schema to ComponentSchema as they are compatible in structure
                    schema: c.component.schema as unknown as ComponentSchema,
                }));

                state.layouts = layoutsData.layouts;
                state.availableComponents = componentsData.components;

                state.selectedComponentId = null;
                state.selectedBlockId = null;
                state.isDirty = false;

                // Reset history
                // Use JSON parse/stringify for deep copy to avoid reference issues
                state.history = [JSON.parse(JSON.stringify(state.components))];
                state.historyIndex = 0;
            });
        } catch (error) {
            console.error("Failed to load:", error);
            throw error;
        }
    },
});
