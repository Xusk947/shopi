import React, { useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import Client, { Local } from './client';
import { authClient } from './auth-client';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import Image from 'next/image';

// Component registry - maps component types to React components
type ComponentProps = {
  props?: Record<string, any>;
  template?: Record<string, any>;
  styles?: Record<string, any>;
  config?: Record<string, any>;
  children?: React.ReactNode;
};

// Hero Component
const HeroComponent: React.FC<ComponentProps> = ({ props = {}, template = {} }) => {
  const {
    title = 'Welcome',
    subtitle = '',
    backgroundImage = '',
    ctaText = 'Get Started',
    ctaLink = '/',
    alignment = 'center',
    height = '600px',
  } = { ...template.props?.title?.default, ...props };

  return (
    <div
      className="relative flex items-center justify-center"
      style={{
        height,
        backgroundImage: backgroundImage ? `url(${backgroundImage})` : 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
        backgroundSize: 'cover',
        backgroundPosition: 'center',
      }}
    >
      <div className="absolute inset-0 bg-black/40" />
      <div className={`relative z-10 max-w-4xl px-6 text-${alignment} text-white`}>
        <h1 className="text-5xl font-bold mb-4">{title}</h1>
        {subtitle && <p className="text-xl mb-8">{subtitle}</p>}
        <Button size="lg" asChild>
          <a href={ctaLink}>{ctaText}</a>
        </Button>
      </div>
    </div>
  );
};

// Product Card Component
const ProductCardComponent: React.FC<ComponentProps> = ({ props = {}, template = {} }) => {
  const {
    productId,
    imageUrl = '/placeholder.png',
    title = 'Product',
    price = 0,
    description = '',
    badge = '',
    showQuickView = true,
    showAddToCart = true,
  } = { ...template.props, ...props };

  return (
    <Card className="overflow-hidden hover:shadow-lg transition-shadow">
      <div className="relative aspect-[4/3]">
        <Image
          src={imageUrl}
          alt={title}
          fill
          className="object-cover"
        />
        {badge && (
          <Badge className="absolute top-2 right-2">{badge}</Badge>
        )}
      </div>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        {description && <CardDescription>{description}</CardDescription>}
      </CardHeader>
      <CardContent>
        <p className="text-2xl font-bold">${price.toFixed(2)}</p>
      </CardContent>
      {(showQuickView || showAddToCart) && (
        <CardFooter className="flex gap-2">
          {showQuickView && (
            <Button variant="outline" className="flex-1">Quick View</Button>
          )}
          {showAddToCart && (
            <Button className="flex-1">Add to Cart</Button>
          )}
        </CardFooter>
      )}
    </Card>
  );
};

// Product Grid Component
const ProductGridComponent: React.FC<ComponentProps> = ({ props = {}, children }) => {
  const { columns = 4, gap = 'md', dataSource, title } = props || {};
  const gapClass = gap === 'sm' ? 'gap-4' : gap === 'lg' ? 'gap-8' : 'gap-6';

  const [products, setProducts] = useState<any[]>([]);
  const { data: session } = authClient.useSession();
  const params = useParams();
  const shopId = params.shopId as string;

  useEffect(() => {
    if (dataSource === 'top-products' && shopId && session) {
      const fetchProducts = async () => {
        const client = new Client(Local, {
          auth: () => session.session.token
        });
        try {
          const resp = await client.products.ListProducts({
            ShopID: shopId,
            Limit: 8,
            Status: "active",
            Offset: 0
          });
          setProducts(resp.products || []);
        } catch (e) {
          console.error("Failed to fetch products", e);
        }
      };
      fetchProducts();
    }
  }, [dataSource, shopId, session]);

  const itemsToRender = products.length > 0 ? products.map((p: any) => (
    <ProductCardComponent key={p.id} props={{
      title: p.title,
      price: p.variants?.[0]?.price || 0,
      productId: p.id,
      imageUrl: p.image_ids && p.image_ids.length > 0
        ? `/media/${p.image_ids[0]}`
        : '/placeholder.png'
    }} />
  )) : children;

  return (
    <div className="flex flex-col gap-6">
      {title && <h2 className="text-3xl font-bold text-center">{title}</h2>}
      <div className={`grid grid-cols-1 md:grid-cols-2 lg:grid-cols-${columns} ${gapClass}`}>
        {itemsToRender}
      </div>
    </div>
  );
};

// Section Component
const SectionComponent: React.FC<ComponentProps> = ({ props = {}, children }) => {
  const {
    title = '',
    subtitle = '',
    padding = 'md',
    background = 'transparent',
  } = props || {};

  const paddingClass = padding === 'sm' ? 'py-8' : padding === 'lg' ? 'py-24' : 'py-16';

  return (
    <section className={`${paddingClass}`} style={{ background }}>
      <div className="container mx-auto px-4">
        {title && (
          <div className="text-center mb-12">
            <h2 className="text-4xl font-bold mb-4">{title}</h2>
            {subtitle && <p className="text-xl text-muted-foreground">{subtitle}</p>}
          </div>
        )}
        {children}
      </div>
    </section>
  );
};

// Feature Grid Component
const FeatureGridComponent: React.FC<ComponentProps> = ({ props = {}, children }) => {
  const { columns = 3, gap = 'lg' } = props || {};
  const gapClass = gap === 'sm' ? 'gap-4' : gap === 'lg' ? 'gap-8' : 'gap-6';

  return (
    <div className={`grid grid-cols-1 md:grid-cols-${columns} ${gapClass}`}>
      {children}
    </div>
  );
};

// Feature Card Component
const FeatureCardComponent: React.FC<ComponentProps> = ({ props = {} }) => {
  const { icon = '✨', title = 'Feature', description = '' } = props;

  return (
    <Card>
      <CardHeader>
        <div className="text-4xl mb-4">{icon}</div>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <p className="text-muted-foreground">{description}</p>
      </CardContent>
    </Card>
  );
};

// CTA Banner Component
const CTABannerComponent: React.FC<ComponentProps> = ({ props = {} }) => {
  const {
    title = 'Ready to get started?',
    description = '',
    ctaText = 'Get Started',
    ctaLink = '/',
    variant = 'gradient',
  } = props;

  const bgClass = variant === 'gradient'
    ? 'bg-gradient-to-r from-purple-600 to-blue-600'
    : 'bg-primary';

  return (
    <div className={`${bgClass} text-white rounded-lg p-12 text-center`}>
      <h2 className="text-4xl font-bold mb-4">{title}</h2>
      {description && <p className="text-xl mb-8 opacity-90">{description}</p>}
      <Button size="lg" variant="secondary" asChild>
        <a href={ctaLink}>{ctaText}</a>
      </Button>
    </div>
  );
};

// Container Component
const ContainerComponent: React.FC<ComponentProps> = ({ props = {}, children }) => {
  const { maxWidth = 'lg', padding = true } = props || {};
  const maxWidthClass = maxWidth === 'sm' ? 'max-w-3xl' : maxWidth === 'lg' ? 'max-w-7xl' : 'max-w-5xl';
  const paddingClass = padding ? 'px-4' : '';

  return (
    <div className={`container mx-auto ${maxWidthClass} ${paddingClass}`}>
      {children}
    </div>
  );
};

// Generic Text Component
const TextComponent: React.FC<ComponentProps> = ({ props = {} }) => {
  const { content = '', variant = 'body', className = '' } = props;

  if (variant === 'h1') return <h1 className={`text-4xl font-bold ${className}`}>{content}</h1>;
  if (variant === 'h2') return <h2 className={`text-3xl font-bold ${className}`}>{content}</h2>;
  if (variant === 'h3') return <h3 className={`text-2xl font-bold ${className}`}>{content}</h3>;

  return <p className={className}>{content}</p>;
};

// Component Registry
const COMPONENT_REGISTRY: Record<string, React.FC<ComponentProps>> = {
  hero: HeroComponent,
  'product-card': ProductCardComponent,
  'product-grid': ProductGridComponent,
  section: SectionComponent,
  'feature-grid': FeatureGridComponent,
  'feature-card': FeatureCardComponent,
  'cta-banner': CTABannerComponent,
  container: ContainerComponent,
  text: TextComponent,
};

// Main Component Renderer
export interface ComponentData {
  id: string;
  component_name: string;
  component_type: string;
  template: any;
  props?: any;
  styles?: any;
  config?: any;
}

interface ComponentRendererProps {
  component: ComponentData;
  children?: React.ReactNode;
}

export const ComponentRenderer: React.FC<ComponentRendererProps> = ({ component, children }) => {
  const ComponentToRender = COMPONENT_REGISTRY[component.component_type] || COMPONENT_REGISTRY[component.component_name];

  if (!ComponentToRender) {
    console.warn(`Component type "${component.component_type}" not found in registry`);
    return (
      <div className="border-2 border-dashed border-red-500 p-4 rounded">
        <p className="text-red-500">Unknown component: {component.component_type}</p>
      </div>
    );
  }

  return (
    <ComponentToRender
      props={component.props}
      template={component.template}
      styles={component.styles}
      config={component.config}
    >
      {children}
    </ComponentToRender>
  );
};

// Page Renderer - renders a complete page with all its components
export interface PageComponentData {
  page_component: {
    id: string;
    section: string;
    sort_order: number;
    props: any;
  };
  component: ComponentData;
}

interface PageRendererProps {
  components: PageComponentData[];
  globals?: any;
}

export const PageRenderer: React.FC<PageRendererProps> = ({ components, globals }) => {
  // Handle null or undefined components
  if (!components || components.length === 0) {
    return (
      <div className="flex items-center justify-center min-h-[400px] p-8 text-center">
        <div>
          <p className="text-lg font-semibold mb-2">No components on this page</p>
          <p className="text-muted-foreground">Add components to see them rendered here.</p>
        </div>
      </div>
    );
  }

  // Group components by section
  const sections = components.reduce((acc, item) => {
    const section = item.page_component.section || 'main';
    if (!acc[section]) acc[section] = [];
    acc[section].push(item);
    return acc;
  }, {} as Record<string, PageComponentData[]>);

  // Sort components within each section
  Object.keys(sections).forEach(section => {
    sections[section].sort((a, b) => a.page_component.sort_order - b.page_component.sort_order);
  });

  return (
    <div className="min-h-screen">
      {/* Render sections in order */}
      {['header', 'hero', 'main', 'sidebar', 'footer'].map(sectionName => {
        const sectionComponents = sections[sectionName];
        if (!sectionComponents || sectionComponents.length === 0) return null;

        return (
          <div key={sectionName} data-section={sectionName}>
            {sectionComponents.map(item => (
              <ComponentRenderer
                key={item.page_component.id}
                component={{
                  ...item.component,
                  props: { ...item.component.props, ...item.page_component.props },
                }}
              />
            ))}
          </div>
        );
      })}
    </div>
  );
};
