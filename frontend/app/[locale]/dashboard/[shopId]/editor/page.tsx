"use client";

import { useEffect, useMemo } from "react";
import { useParams } from "next/navigation";
import { EditorShell, EditorLayout } from "@/components/theme-editor";
import { Sidebar } from "@/components/theme-editor/sidebar/sidebar";
import { PreviewCanvas } from "@/components/theme-editor/canvas/preview-canvas";
import { PropertyPanel } from "@/components/theme-editor/property-panel/property-panel";
import { EditorDndContext } from "@/components/theme-editor/dnd/dnd-context";
import { useEditorStore } from "@/stores/editor-store";
import Client, { Local } from "@/lib/client";
import { authClient } from "@/lib/auth-client";

export default function EditorPage() {
  const { data: session } = authClient.useSession();
  const params = useParams();
  const shopId = params.shopId as string;
  const { load, setAvailableComponents, setClient } = useEditorStore();

  // Memoize client to prevent unnecessary re-renders/effect triggers
  const client = useMemo(() => new Client(Local, {
    auth: () => session?.session.token || ""
  }), [session?.session.token]);

  useEffect(() => {
    const loadEditorData = async () => {
      if (!shopId) return;

      // Update store client with authenticated client
      setClient(client);

      try {
        // Get or create shop theme
        const shopThemeResponse =
          await client.themes.GetOrCreateShopTheme(shopId);

        const themeId = shopThemeResponse.theme.id;

        // Load available components from API
        const componentsResponse = await client.themes.ListComponents(themeId);

        // Pass components directly
        const availableComponents = componentsResponse.components;

        setAvailableComponents(availableComponents);

        // Load page data
        await load("default-page", shopId);
      } catch (error) {
        console.error("Failed to load editor data:", error);
      }
    };

    loadEditorData();
  }, [shopId, load, setAvailableComponents, client, setClient]);

  return (
    <EditorShell>
      <EditorDndContext>
        <EditorLayout
          sidebar={<Sidebar />}
          canvas={<PreviewCanvas />}
          propertyPanel={<PropertyPanel />}
        />
      </EditorDndContext>
    </EditorShell>
  );
}
