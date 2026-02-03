import { ComponentTree, useEditorStore } from "@/stores/editor-store";
import { User, ShoppingBag, Search, Menu, Instagram, Facebook, Twitter } from "lucide-react";
import { useEffect, useState } from "react";

export function HeaderRenderer({ component }: { component: ComponentTree }) {
    const { settings } = component;
    return (
        <header className="border-b bg-background py-4 px-6 flex items-center justify-between">
            <div className="flex items-center gap-4">
                {settings.logo ? (
                    <img src={settings.logo} alt="Logo" className="h-8 object-contain" />
                ) : (
                    <span className="text-xl font-bold">Store Name</span>
                )}
                <nav className="hidden md:flex gap-6 ml-8 text-sm font-medium">
                    <span className="cursor-pointer hover:text-primary">Home</span>
                    <span className="cursor-pointer hover:text-primary">Catalog</span>
                    <span className="cursor-pointer hover:text-primary">About</span>
                </nav>
            </div>
            <div className="flex items-center gap-4">
                <Search className="w-5 h-5 text-muted-foreground" />
                <User className="w-5 h-5 text-muted-foreground" />
                <ShoppingBag className="w-5 h-5 text-muted-foreground" />
            </div>
        </header>
    );
}

export function HeroRenderer({ component }: { component: ComponentTree }) {
    const { settings } = component;
    return (
        <div className="relative h-[400px] bg-muted flex items-center justify-center overflow-hidden text-center">
            {settings.image && (
                <img
                    src={settings.image}
                    alt="Hero"
                    className="absolute inset-0 w-full h-full object-cover opacity-50"
                />
            )}
            <div className="relative z-10 max-w-2xl px-4 space-y-4">
                <h1 className="text-4xl font-bold tracking-tight">
                    {settings.heading || "Hero Heading"}
                </h1>
                <p className="text-lg text-muted-foreground">
                    {settings.subheading || "Subheading goes here. Describe your promotion or collection."}
                </p>
                <button className="bg-primary text-primary-foreground px-6 py-2 rounded-md font-medium">
                    {settings.buttonText || "Shop Now"}
                </button>
            </div>
        </div>
    );
}

export function ProductGridRenderer({ component }: { component: ComponentTree }) {
    const { settings } = component;
    const { client } = useEditorStore();
    const title = settings.title || "Featured Products";
    const [products, setProducts] = useState<any[]>([]);

    useEffect(() => {
        if (!client) return;

        async function fetchProducts() {
            try {
                // Get shopId from URL since it's not readily available props/store 
                // in the way we need for ListProducts(shopID)
                // This is a comprehensive solution to finding the shop ID in the URL path.
                const pathParts = window.location.pathname.split('/');
                const dashboardIndex = pathParts.indexOf('dashboard');
                const shopId = dashboardIndex !== -1 ? pathParts[dashboardIndex + 1] : null;

                if (shopId) {
                    const resp = await client.products.ListProducts({
                        ShopID: shopId,
                        Status: "active",
                        Limit: 4,
                        Offset: 0,
                    });
                    setProducts(resp.products.slice(0, 4));
                }
            } catch (err) {
                console.error("Failed to fetch products for preview", err);
            }
        }
        fetchProducts();
    }, [client]);

    return (
        <div className="py-12 px-6 max-w-7xl mx-auto">
            <h2 className="text-2xl font-bold mb-8">{title}</h2>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-6">
                {products.length > 0 ? products.map((product) => (
                    <div key={product.id} className="group cursor-pointer">
                        <div className="aspect-square bg-muted rounded-md mb-3 flex items-center justify-center text-muted-foreground overflow-hidden">
                            {product.images && product.images.length > 0 ? (
                                <img src={product.images[0].url} alt={product.title} className="w-full h-full object-cover" />
                            ) : (
                                "No Image"
                            )}
                        </div>
                        <h3 className="font-medium group-hover:underline">{product.title}</h3>
                        <p className="text-sm text-muted-foreground">
                            {product.variants && product.variants.length > 0
                                ? `$${product.variants[0].price}`
                                : "$0.00"}
                        </p>
                    </div>
                )) : (
                    // Fallback/Loading state
                    [1, 2, 3, 4].map((i) => (
                        <div key={i} className="animate-pulse">
                            <div className="aspect-square bg-muted/50 rounded-md mb-3"></div>
                            <div className="h-4 bg-muted/50 rounded w-3/4 mb-2"></div>
                            <div className="h-3 bg-muted/50 rounded w-1/4"></div>
                        </div>
                    ))
                )}
            </div>
        </div>
    )
}

export function NewsletterRenderer({ component }: { component: ComponentTree }) {
    const { settings } = component;
    return (
        <div className="py-16 px-6 bg-primary/5 text-center">
            <div className="max-w-md mx-auto space-y-4">
                <h2 className="text-2xl font-bold">{settings.heading || "Subscribe to our emails"}</h2>
                <p className="text-muted-foreground">{settings.text || "Be the first to know about new collections and exclusive offers."}</p>
                <div className="flex gap-2">
                    <input type="email" placeholder="Email" className="flex-1 px-4 py-2 border rounded-md" />
                    <button className="bg-primary text-primary-foreground px-4 py-2 rounded-md">Subscribe</button>
                </div>
            </div>
        </div>
    )
}

export function FooterRenderer({ component }: { component: ComponentTree }) {
    return (
        <footer className="bg-card border-t py-12 px-6">
            <div className="grid grid-cols-1 md:grid-cols-4 gap-8 max-w-7xl mx-auto">
                <div className="space-y-4">
                    <h3 className="font-bold">Store Name</h3>
                    <p className="text-sm text-muted-foreground">
                        Description of your store.
                    </p>
                    <div className="flex gap-4">
                        <Instagram className="h-5 w-5 text-muted-foreground" />
                        <Facebook className="h-5 w-5 text-muted-foreground" />
                        <Twitter className="h-5 w-5 text-muted-foreground" />
                    </div>
                </div>
                <div>
                    <h4 className="font-semibold mb-4">Shop</h4>
                    <ul className="space-y-2 text-sm text-muted-foreground">
                        <li>New Arrivals</li>
                        <li>Bestsellers</li>
                        <li>Sale</li>
                    </ul>
                </div>
                <div>
                    <h4 className="font-semibold mb-4">Support</h4>
                    <ul className="space-y-2 text-sm text-muted-foreground">
                        <li>Contact Us</li>
                        <li>Shipping</li>
                        <li>Returns</li>
                    </ul>
                </div>
                <div>
                    <h4 className="font-semibold mb-4">Company</h4>
                    <ul className="space-y-2 text-sm text-muted-foreground">
                        <li>About Us</li>
                        <li>Careers</li>
                        <li>Terms</li>
                    </ul>
                </div>
            </div>
        </footer>
    )
}

export function TextBlockRenderer({ component }: { component: ComponentTree }) {
    const { settings } = component;
    const align = settings.alignment || "left"; // 'left' | 'center' | 'right'

    return (
        <div className={`py-12 px-6 max-w-4xl mx-auto text-${align}`}>
            <h2 className="text-2xl font-bold mb-4">{settings.heading || "Rich Text"}</h2>
            <div className="prose max-w-none text-muted-foreground">
                {settings.content || <p>Share information about your brand with your customers. Describe a product, make announcements, or welcome customers to your store.</p>}
            </div>
        </div>
    )
}
