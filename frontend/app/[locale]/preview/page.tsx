'use client';

import { useParams, useSearchParams } from 'next/navigation';
import { useEffect, useState } from 'react';
import { PageRenderer } from '@/lib/component-renderer';
import { Loader2 } from 'lucide-react';
import Client, { Local } from '@/lib/client';
import type { renderer } from '@/lib/client';
import { authClient } from '@/lib/auth-client';

export default function StandalonePreviewPage() {
  const { data: session, isPending } = authClient.useSession();
  const params = useParams();
  const searchParams = useSearchParams();
  const shopId = params.shopId as string;
  const route = searchParams.get('route') || '/';

  const [pageData, setPageData] = useState<renderer.PageRenderData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (isPending) return;
    
    const fetchPageData = async () => {
      setLoading(true);
      setError(null);
      try {
        const client = new Client(Local, {
          auth: () => session?.session.token || ""
        });
        const data = await client.renderer.GetPageRenderData(shopId, { Route: route });
        setPageData(data);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load page');
        console.error('Error fetching page data:', err);
      } finally {
        setLoading(false);
      }
    };

    fetchPageData();
  }, [shopId, route, session, isPending]);

  const applyGlobalStyles = (globals: any) => {
    if (!globals) return {};

    try {
      const colors = typeof globals.colors === 'string' ? JSON.parse(globals.colors) : globals.colors;
      const typography = typeof globals.typography === 'string' ? JSON.parse(globals.typography) : globals.typography;

      return {
        '--primary': colors?.primary || '#000',
        '--secondary': colors?.secondary || '#666',
        '--background': colors?.background || '#fff',
        '--foreground': colors?.foreground || '#000',
        fontFamily: typography?.font_family || 'system-ui, sans-serif',
      } as React.CSSProperties;
    } catch (err) {
      console.error('Error parsing global styles:', err);
      return {};
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <Loader2 className="h-8 w-8 animate-spin text-primary" />
      </div>
    );
  }

  if (error || !pageData) {
    return (
      <div className="flex flex-col items-center justify-center min-h-screen p-8 text-center">
        <p className="text-red-500 text-lg font-semibold mb-2">Error loading page</p>
        <p className="text-muted-foreground">{error || 'Page not found'}</p>
      </div>
    );
  }

  return (
    <div style={applyGlobalStyles(pageData.globals)} className="min-h-screen">
      <PageRenderer
        components={pageData.components}
        globals={pageData.globals}
      />
    </div>
  );
}
