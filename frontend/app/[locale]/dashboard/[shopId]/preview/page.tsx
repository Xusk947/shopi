"use client";

import { useParams, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { PageRenderer } from "@/lib/component-renderer";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Loader2,
  ExternalLink,
  Smartphone,
  Tablet,
  Monitor,
} from "lucide-react";
import Client, { Local } from "@/lib/client";
import type { renderer, themes, models } from "@/lib/client";
import { authClient } from "@/lib/auth-client";

export default function PreviewPage() {
  const { data: session, isPending } = authClient.useSession();
  const params = useParams();
  const searchParams = useSearchParams();
  const shopId = params.shopId as string;
  const initialRoute = searchParams.get("route") || "/";

  const [pageData, setPageData] = useState<renderer.PageRenderData | null>(
    null,
  );
  const [pages, setPages] = useState<models.ThemePage[]>([]);
  const [currentRoute, setCurrentRoute] = useState(initialRoute);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [viewportSize, setViewportSize] = useState<
    "mobile" | "tablet" | "desktop"
  >("desktop");

  // Fetch available pages
  useEffect(() => {
    if (isPending) return;

    const fetchPages = async () => {
      try {
        const client = new Client(Local, {
          auth: () => session?.session.token || "",
        });
        const data = await client.renderer.ListShopPages(shopId);
        setPages(data.pages || []);
      } catch (err) {
        console.error("Error fetching pages:", err);
      }
    };
    fetchPages();
  }, [shopId, session, isPending]);

  // Fetch page data when route changes
  useEffect(() => {
    if (isPending) return;

    const fetchPageData = async () => {
      setLoading(true);
      setError(null);
      try {
        const client = new Client(Local, {
          auth: () => session?.session.token || "",
        });
        const data = await client.renderer.GetPageRenderData(shopId, {
          Route: currentRoute,
        });
        setPageData(data);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to load page");
        console.error("Error fetching page data:", err);
      } finally {
        setLoading(false);
      }
    };

    fetchPageData();
  }, [shopId, currentRoute, session, isPending]);

  const handleRouteChange = (route: string) => {
    setCurrentRoute(route);
    window.history.pushState({}, "", `?route=${encodeURIComponent(route)}`);
  };

  const getViewportClass = () => {
    switch (viewportSize) {
      case "mobile":
        return "max-w-[375px]";
      case "tablet":
        return "max-w-[768px]";
      case "desktop":
      default:
        return "w-full";
    }
  };

  const applyGlobalStyles = (globals: any) => {
    if (!globals) return {};

    try {
      const colors =
        typeof globals.colors === "string"
          ? JSON.parse(globals.colors)
          : globals.colors;
      const typography =
        typeof globals.typography === "string"
          ? JSON.parse(globals.typography)
          : globals.typography;

      return {
        "--primary": colors?.primary || "#000",
        "--secondary": colors?.secondary || "#666",
        "--background": colors?.background || "#fff",
        "--foreground": colors?.foreground || "#000",
        fontFamily: typography?.font_family || "system-ui, sans-serif",
      } as React.CSSProperties;
    } catch (err) {
      console.error("Error parsing global styles:", err);
      return {};
    }
  };

  return (
    <div className="h-screen flex flex-col bg-gray-100">
      {/* Preview Toolbar */}
      <div className="bg-white border-b px-4 py-3 flex items-center justify-between gap-4 shadow-sm">
        <div className="flex items-center gap-4 flex-1">
          <h1 className="text-lg font-semibold">Preview</h1>

          {/* Page Selector */}
          <Select value={currentRoute} onValueChange={handleRouteChange}>
            <SelectTrigger className="w-[300px]">
              <SelectValue placeholder="Select a page" />
            </SelectTrigger>
            <SelectContent>
              {pages.map((page) => (
                <SelectItem key={page.id} value={page.route}>
                  {page.title} ({page.route})
                </SelectItem>
              ))}
            </SelectContent>
          </Select>

          {/* Current Route Display */}
          <div className="text-sm text-muted-foreground">{currentRoute}</div>
        </div>

        {/* Viewport Size Controls */}
        <div className="flex items-center gap-2">
          <Button
            variant={viewportSize === "mobile" ? "default" : "outline"}
            size="sm"
            onClick={() => setViewportSize("mobile")}
          >
            <Smartphone className="h-4 w-4" />
          </Button>
          <Button
            variant={viewportSize === "tablet" ? "default" : "outline"}
            size="sm"
            onClick={() => setViewportSize("tablet")}
          >
            <Tablet className="h-4 w-4" />
          </Button>
          <Button
            variant={viewportSize === "desktop" ? "default" : "outline"}
            size="sm"
            onClick={() => setViewportSize("desktop")}
          >
            <Monitor className="h-4 w-4" />
          </Button>
        </div>

        {/* Open in New Tab */}
        <Button variant="outline" size="sm" asChild>
          <a
            href={`/preview/${shopId}?route=${encodeURIComponent(currentRoute)}`}
            target="_blank"
          >
            <ExternalLink className="h-4 w-4 mr-2" />
            Open in New Tab
          </a>
        </Button>
      </div>

      {/* Preview Content */}
      <div className="flex-1 overflow-auto p-8">
        <div
          className={`mx-auto bg-white shadow-2xl transition-all duration-300 ${getViewportClass()}`}
        >
          {loading && (
            <div className="flex items-center justify-center h-96">
              <Loader2 className="h-8 w-8 animate-spin text-primary" />
            </div>
          )}

          {error && (
            <div className="flex flex-col items-center justify-center h-96 p-8 text-center">
              <p className="text-red-500 text-lg font-semibold mb-2">
                Error loading page
              </p>
              <p className="text-muted-foreground">{error}</p>
              <Button className="mt-4" onClick={() => setCurrentRoute("/")}>
                Go to Home
              </Button>
            </div>
          )}

          {!loading && !error && pageData && (
            <div style={applyGlobalStyles(pageData.globals)}>
              <PageRenderer
                components={pageData.components}
                globals={pageData.globals}
              />
            </div>
          )}

          {!loading && !error && !pageData && (
            <div className="flex flex-col items-center justify-center h-96 p-8 text-center">
              <p className="text-lg font-semibold mb-2">No page found</p>
              <p className="text-muted-foreground">
                This route doesn't have a page yet. Create one to see it here.
              </p>
            </div>
          )}
        </div>
      </div>

      {/* Page Info Panel */}
      {pageData && (
        <div className="bg-white border-t px-4 py-2 text-sm text-muted-foreground">
          <div className="flex items-center gap-6">
            <span>Theme: {pageData.theme?.name || "Default"}</span>
            <span>Components: {pageData.components?.length || 0}</span>
            <span>Route: {pageData.page?.route}</span>
            {pageData.page?.is_dynamic && (
              <span className="text-blue-600">Dynamic Route</span>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
