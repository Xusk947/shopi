"use client";

import { useEffect, useState, useCallback } from "react";
import { authClient } from "@/lib/auth-client";
import { useRouter, useParams } from "next/navigation";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card";
import {
  Loader2,
  ArrowLeft,
  Save,
  Palette,
  Type,
  Layout,
  RefreshCw,
  Code,
} from "lucide-react";
import { toast } from "sonner";
import Client, { Local } from "@/lib/client";
import { themes, models } from "@/lib/client";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";

type ThemeComponent = models.ThemeComponent;

export default function ThemeSettingsPage() {
  const { data: session, isPending } = authClient.useSession();
  const router = useRouter();
  const params = useParams();
  const locale = params.locale as string;
  const shopId = params.shopId as string;

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [themeData, setThemeData] = useState<any>(null);
  const [colors, setColors] = useState<any>(null);
  const [typography, setTypography] = useState<any>(null);
  const [components, setComponents] = useState<ThemeComponent[]>([]);
  const [selectedComponentId, setSelectedComponentId] = useState<string | null>(
    null,
  );
  const [componentTemplate, setComponentTemplate] = useState<string>("");

  const encoreClient = new Client(Local, {
    auth: () => session?.session.token || "",
  });

  const fetchTheme = useCallback(async () => {
    try {
      setLoading(true);
      // Use our new API that handles default theme creation
      const data = await encoreClient.themes.GetOrCreateShopTheme(shopId);

      setThemeData(data);
      setColors(data.globals.colors);
      setTypography(data.globals.typography);

      // Fetch components
      const componentsData = await encoreClient.themes.ListComponents(
        data.theme.id,
      );
      setComponents(componentsData.components || []);
      if (componentsData.components?.length > 0) {
        const first = componentsData.components[0];
        setSelectedComponentId(first.id);
        setComponentTemplate(JSON.stringify(first.template, null, 2));
      }
    } catch (err) {
      console.error(err);
      toast.error("Failed to load theme settings");
    } finally {
      setLoading(false);
    }
  }, [shopId, session]);

  useEffect(() => {
    if (!isPending && !session) {
      router.push(`/${locale}`);
    } else if (session) {
      fetchTheme();
    }
  }, [session, isPending, router, locale, fetchTheme]);

  const handleSave = async () => {
    setSaving(true);
    try {
      // Save globals
      await encoreClient.themes.UpdateActiveThemeGlobals(shopId, {
        colors,
        typography,
        spacing: themeData.globals.spacing,
        borders: themeData.globals.borders,
        shadows: themeData.globals.shadows,
        other_styles: themeData.globals.other_styles,
      });

      // Save selected component template if modified
      if (selectedComponentId) {
        let parsedTemplate = {};
        try {
          parsedTemplate = JSON.parse(componentTemplate);
          await encoreClient.themes.UpdateComponent(
            themeData.theme.id,
            selectedComponentId,
            {
              template: parsedTemplate,
            } as any,
          );
        } catch (e) {
          toast.error("Invalid JSON template for component");
          setSaving(false);
          return;
        }
      }

      toast.success("Theme settings saved successfully");
      fetchTheme(); // Refresh to get updated state
    } catch (err) {
      console.error(err);
      toast.error("Failed to save theme settings");
    } finally {
      setSaving(false);
    }
  };

  const handleComponentSelect = (id: string) => {
    setSelectedComponentId(id);
    const comp = components.find((c) => c.id === id);
    if (comp) {
      setComponentTemplate(JSON.stringify(comp.template, null, 2));
    }
  };

  const updateColor = (key: string, value: string) => {
    setColors((prev: any) => ({ ...prev, [key]: value }));
  };

  const updateTypography = (key: string, value: string) => {
    setTypography((prev: any) => ({ ...prev, [key]: value }));
  };

  if (isPending || loading) {
    return (
      <div className="flex h-[calc(100vh-64px)] items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-primary" />
      </div>
    );
  }

  return (
    <div className="container mx-auto py-10 px-4 max-w-5xl">
      <div className="mb-8 flex items-center justify-between">
        <div>
          <Button
            variant="ghost"
            onClick={() => router.push(`/${locale}/dashboard/${shopId}`)}
            className="mb-4 -ml-2"
          >
            <ArrowLeft className="h-4 w-4 mr-2" />
            Back to Shop
          </Button>
          <h1 className="text-3xl font-bold tracking-tight">Theme Settings</h1>
          <p className="text-muted-foreground">
            Customize your shop's appearance and branding.
          </p>
        </div>

        <div className="flex gap-2">
          <Button variant="outline" onClick={fetchTheme} disabled={saving}>
            <RefreshCw className="h-4 w-4 mr-2" />
            Reset
          </Button>
          <Button onClick={handleSave} disabled={saving}>
            {saving ? (
              <Loader2 className="h-4 w-4 animate-spin mr-2" />
            ) : (
              <Save className="h-4 w-4 mr-2" />
            )}
            Save Changes
          </Button>
        </div>
      </div>

      <Tabs defaultValue="colors" className="space-y-6">
        <TabsList className="grid w-full grid-cols-3 lg:w-[450px]">
          <TabsTrigger value="colors" className="flex items-center gap-2">
            <Palette className="h-4 w-4" />
            Colors
          </TabsTrigger>
          <TabsTrigger value="typography" className="flex items-center gap-2">
            <Type className="h-4 w-4" />
            Typography
          </TabsTrigger>
          <TabsTrigger value="components" className="flex items-center gap-2">
            <Code className="h-4 w-4" />
            Components
          </TabsTrigger>
        </TabsList>

        <TabsContent value="colors" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Brand Colors</CardTitle>
              <CardDescription>
                Configure your shop's primary and secondary brand colors.
              </CardDescription>
            </CardHeader>
            <CardContent className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
              <div className="space-y-2">
                <Label htmlFor="primary">Primary Color</Label>
                <div className="flex gap-2">
                  <Input
                    type="color"
                    id="primary"
                    value={colors?.primary || "#000000"}
                    onChange={(e) => updateColor("primary", e.target.value)}
                    className="w-12 p-1 h-10"
                  />
                  <Input
                    value={colors?.primary || ""}
                    onChange={(e) => updateColor("primary", e.target.value)}
                    placeholder="#000000"
                  />
                </div>
              </div>
              <div className="space-y-2">
                <Label htmlFor="secondary">Secondary Color</Label>
                <div className="flex gap-2">
                  <Input
                    type="color"
                    id="secondary"
                    value={colors?.secondary || "#ffffff"}
                    onChange={(e) => updateColor("secondary", e.target.value)}
                    className="w-12 p-1 h-10"
                  />
                  <Input
                    value={colors?.secondary || ""}
                    onChange={(e) => updateColor("secondary", e.target.value)}
                    placeholder="#ffffff"
                  />
                </div>
              </div>
              <div className="space-y-2">
                <Label htmlFor="accent">Accent Color</Label>
                <div className="flex gap-2">
                  <Input
                    type="color"
                    id="accent"
                    value={colors?.accent || "#000000"}
                    onChange={(e) => updateColor("accent", e.target.value)}
                    className="w-12 p-1 h-10"
                  />
                  <Input
                    value={colors?.accent || ""}
                    onChange={(e) => updateColor("accent", e.target.value)}
                    placeholder="#000000"
                  />
                </div>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>UI Colors</CardTitle>
              <CardDescription>
                Configure background, text and UI component colors.
              </CardDescription>
            </CardHeader>
            <CardContent className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
              <div className="space-y-2">
                <Label htmlFor="background">Background</Label>
                <div className="flex gap-2">
                  <Input
                    type="color"
                    value={colors?.background || "#ffffff"}
                    onChange={(e) => updateColor("background", e.target.value)}
                    className="w-12 p-1 h-10"
                  />
                  <Input
                    value={colors?.background || ""}
                    onChange={(e) => updateColor("background", e.target.value)}
                  />
                </div>
              </div>
              <div className="space-y-2">
                <Label htmlFor="foreground">Text Color</Label>
                <div className="flex gap-2">
                  <Input
                    type="color"
                    value={colors?.foreground || "#000000"}
                    onChange={(e) => updateColor("foreground", e.target.value)}
                    className="w-12 p-1 h-10"
                  />
                  <Input
                    value={colors?.foreground || ""}
                    onChange={(e) => updateColor("foreground", e.target.value)}
                  />
                </div>
              </div>
              <div className="space-y-2">
                <Label htmlFor="border">Border Color</Label>
                <div className="flex gap-2">
                  <Input
                    type="color"
                    value={colors?.border || "#e2e8f0"}
                    onChange={(e) => updateColor("border", e.target.value)}
                    className="w-12 p-1 h-10"
                  />
                  <Input
                    value={colors?.border || ""}
                    onChange={(e) => updateColor("border", e.target.value)}
                  />
                </div>
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="typography" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Fonts</CardTitle>
              <CardDescription>
                Customize the fonts used throughout your shop.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
              <div className="space-y-2">
                <Label htmlFor="fontFamily">Main Font Family</Label>
                <Input
                  id="fontFamily"
                  value={typography?.font_family || ""}
                  onChange={(e) =>
                    updateTypography("font_family", e.target.value)
                  }
                  placeholder="e.g. Inter, sans-serif"
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="fontSizeBase">Base Font Size</Label>
                <Input
                  id="fontSizeBase"
                  value={typography?.font_size_base || ""}
                  onChange={(e) =>
                    updateTypography("font_size_base", e.target.value)
                  }
                  placeholder="e.g. 16px"
                />
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="components" className="space-y-6">
          <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
            <div className="md:col-span-1 space-y-2">
              <Label>Components</Label>
              <div className="flex flex-col gap-1">
                {components.length === 0 && (
                  <p className="text-sm text-muted-foreground italic">
                    No components found.
                  </p>
                )}
                {components.map((comp) => (
                  <Button
                    key={comp.id}
                    variant={
                      selectedComponentId === comp.id ? "secondary" : "ghost"
                    }
                    className="justify-start text-left"
                    onClick={() => handleComponentSelect(comp.id)}
                  >
                    {comp.component_name}
                  </Button>
                ))}
              </div>
            </div>

            <div className="md:col-span-3 space-y-4">
              {selectedComponentId ? (
                <Card>
                  <CardHeader>
                    <CardTitle>
                      Template:{" "}
                      {
                        components.find((c) => c.id === selectedComponentId)
                          ?.component_name
                      }
                    </CardTitle>
                    <CardDescription>
                      Edit the JSON template to customize how this component is
                      rendered.
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    <div className="space-y-4">
                      <div className="space-y-2">
                        <Label>JSON Template</Label>
                        <Textarea
                          value={componentTemplate}
                          onChange={(e) => setComponentTemplate(e.target.value)}
                          className="font-mono min-h-[400px] text-sm"
                          placeholder='{ "component": { "Card": { ... } } }'
                        />
                      </div>
                    </div>
                  </CardContent>
                </Card>
              ) : (
                <div className="flex h-full items-center justify-center p-12 border rounded-lg bg-muted/20">
                  <p className="text-muted-foreground">
                    Select a component to edit its template.
                  </p>
                </div>
              )}
            </div>
          </div>
        </TabsContent>
      </Tabs>

      <Separator className="my-10" />

      <div className="flex justify-end gap-4">
        <Button
          variant="outline"
          onClick={() => router.push(`/${locale}/dashboard/${shopId}`)}
        >
          Cancel
        </Button>
        <Button onClick={handleSave} disabled={saving}>
          {saving && <Loader2 className="h-4 w-4 animate-spin mr-2" />}
          Save Changes
        </Button>
      </div>
    </div>
  );
}
