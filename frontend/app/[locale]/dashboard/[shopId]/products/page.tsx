"use client"

import { useCallback, useEffect, useState } from "react"
import Image from "next/image"
import { authClient } from "@/lib/auth-client"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Package, Search, Settings, Filter, MoreHorizontal, Trash2 } from "lucide-react"
import { Input } from "@/components/ui/input"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
import { toast } from "sonner"
import { useTranslations } from "next-intl"
import Client, { Local } from "@/lib/client"
import type { shops, products } from "@/lib/client"
import { getCdnImageUrl } from "@/lib/chat-ws"

type Shop = shops.Shop
type Product = products.Product

export default function ShopManagePage() {
    const { data: session, isPending } = authClient.useSession()
    const router = useRouter()
    const params = useParams()
    const locale = params.locale as string
    const shopId = params.shopId as string
    const t = useTranslations('ShopManage')

    const [shop, setShop] = useState<Shop | null>(null)
    const [products, setProducts] = useState<Product[]>([])
    const [loading, setLoading] = useState(true)
    const [searchQuery, setSearchQuery] = useState("")
    const [productToDelete, setProductToDelete] = useState<Product | null>(null)

    const encoreClient = new Client(Local, {
        auth: () => session?.session.token || ""
    })

    useEffect(() => {
        if (!isPending && !session) {
            router.push(`/${locale}`)
        } else if (session) {
            fetchShopAndProducts()
        }
    }, [session, isPending, router, locale, shopId])

    const fetchShopAndProducts = async () => {
        try {
            const shopsData = await encoreClient.shops.ListUserShops()
            const foundShop = shopsData.shops.find(s => s.id === shopId)

            if (!foundShop) {
                toast.error(t('shopNotFound'))
                router.push(`/${locale}/dashboard`)
                return
            }

            setShop(foundShop)

            const productsData = await encoreClient.products.ListProducts({
                ShopID: shopId,
                Status: "",
                Limit: 100,
                Offset: 0
            })
            setProducts(productsData.products || [])
        } catch (err) {
            console.error(err)
            toast.error(t('loadError'))
        } finally {
            setLoading(false)
        }
    }

    const refetchProducts = useCallback(async () => {
        if (!shopId || !session?.session?.token) return
        const client = new Client(Local, { auth: () => session?.session?.token ?? "" })
        try {
            const productsData = await client.products.ListProducts({
                ShopID: shopId,
                Status: "",
                Limit: 100,
                Offset: 0
            })
            setProducts(productsData.products || [])
        } catch {
            // ignore
        }
    }, [shopId, session?.session?.token])

    useEffect(() => {
        const onChatStreamDone = (e: Event) => {
            const detail = (e as CustomEvent<{ shopId?: string }>).detail
            if (detail?.shopId === shopId) refetchProducts()
        }
        window.addEventListener('chat-stream-done', onChatStreamDone)
        return () => window.removeEventListener('chat-stream-done', onChatStreamDone)
    }, [shopId, refetchProducts])

    const filteredProducts = products.filter(p =>
        p.title.toLowerCase().includes(searchQuery.toLowerCase())
    )

    // Redirect to create product page reused from header logic for empty state button
    const handleCreateProduct = async () => {
        // We'll just redirect to a create product flow or trigger the header action if possible,
        // but for now let's reproduce the basic create logic here for the empty state button 
        // to keep it self-contained or we can export it. 
        // Actually, let's keep it simple and just use the same logic locally as it's a separate entry point.
        if (!shop) return
        try {
            const response = await encoreClient.products.CreateProduct({
                shop_id: shopId,
                title: t('newProductTitle'),
                description: "",
                slug: "",
                vendor: "",
                product_type: "",
                tags: [],
                image_ids: []
            })
            toast.success(t('productCreated'))
            router.push(`/${locale}/dashboard/${shopId}/products/${response.product.id}/edit`)
        } catch (err) {
            console.error(err)
            toast.error(t('createProductError'))
        }
    }

    const handleConfirmDelete = async () => {
        if (!productToDelete) return
        try {
            await encoreClient.products.DeleteProduct(productToDelete.id)
            toast.success(t('productDeleted'))
            setProductToDelete(null)
            await refetchProducts()
        } catch (err) {
            console.error(err)
            toast.error(t('deleteProductError'))
        }
    }

    if (isPending || loading) {
        return (
            <div className="flex h-screen items-center justify-center bg-background">
                <div className="flex flex-col items-center gap-4">
                    <div className="h-4 w-4 animate-spin rounded-full border-2 border-primary border-t-transparent" />
                </div>
            </div>
        )
    }

    if (!shop) {
        return null
    }

    return (
        <div className="container max-w-7xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
            <Dialog open={!!productToDelete} onOpenChange={(open) => !open && setProductToDelete(null)}>
                <DialogContent className="sm:max-w-[425px]" onClick={(e) => e.stopPropagation()}>
                    <DialogHeader>
                        <DialogTitle>{t('deleteConfirmTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('deleteConfirmDescription', { title: productToDelete?.title ?? '' })}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setProductToDelete(null)}>
                            {t('deleteCancel')}
                        </Button>
                        <Button variant="destructive" onClick={handleConfirmDelete}>
                            {t('deleteProduct')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {/* Filters and Search */}
            <div className="flex items-center gap-3 mb-6">
                <div className="relative flex-1 max-w-sm">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-muted-foreground" />
                    <Input
                        placeholder="Search products..."
                        value={searchQuery}
                        onChange={(e) => setSearchQuery(e.target.value)}
                        className="pl-9 h-9 text-sm bg-muted/30 border-transparent focus:bg-background focus:border-border transition-all"
                    />
                </div>
                <Button variant="outline" size="sm" className="h-9 gap-2 text-xs font-normal">
                    <Filter className="h-3.5 w-3.5 text-muted-foreground" />
                    Filter
                </Button>
                <Button variant="ghost" size="sm" className="h-9 gap-2 text-xs font-normal ml-auto">
                    <Settings className="h-3.5 w-3.5 text-muted-foreground" />
                    Display
                </Button>
            </div>

            {/* Product List (Linear Style) */}
            {products.length === 0 ? (
                <div className="flex flex-col items-center justify-center py-24 border rounded-lg border-dashed bg-card/30">
                    <Package className="h-8 w-8 text-muted-foreground/50 mb-4" />
                    <h2 className="text-sm font-medium mb-1">{t('noProducts')}</h2>
                    <p className="text-xs text-muted-foreground mb-4 max-w-xs text-center">
                        {t('noProductsDescription')}
                    </p>
                    <Button size="sm" variant="secondary" onClick={handleCreateProduct}>
                        {t('createFirstProduct')}
                    </Button>
                </div>
            ) : (
                <div className="rounded-lg border border-border/40 overflow-hidden">
                    <div className="bg-muted/30 px-4 py-2 flex items-center gap-4 text-[11px] font-medium text-muted-foreground uppercase tracking-wider border-b border-border/40">
                        <div className="flex-1">Title</div>
                        <div className="w-24">Status</div>
                        <div className="w-24">Inventory</div>
                        <div className="w-8"></div>
                    </div>
                    <div>
                        {filteredProducts.map((product) => (
                            <div
                                key={product.id}
                                onClick={() => router.push(`/${locale}/dashboard/${shopId}/products/${product.id}/edit`)}
                                className="group flex items-center gap-4 px-4 py-3 hover:bg-muted/50 border-b border-border/40 last:border-0 cursor-pointer transition-colors"
                            >
                                <div className="flex-1 flex items-center gap-3">
                                    <div className="h-9 w-9 shrink-0 rounded overflow-hidden bg-muted flex items-center justify-center text-muted-foreground">
                                        {product.image_ids?.length ? (
                                            <Image
                                                src={getCdnImageUrl(product.image_ids[0], { w: 72, h: 72, fit: 'contain' })}
                                                alt=""
                                                width={36}
                                                height={36}
                                                className="h-full w-full object-cover"
                                                unoptimized
                                            />
                                        ) : (
                                            <Package className="h-4 w-4" />
                                        )}
                                    </div>
                                    <div>
                                        <div className="text-sm font-medium text-foreground">{product.title}</div>
                                    </div>
                                </div>
                                <div className="w-24">
                                    <span className={`inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium ${product.status === 'active' ? 'bg-green-500/10 text-green-700' :
                                        product.status === 'draft' ? 'bg-zinc-500/10 text-zinc-700' :
                                            'bg-yellow-500/10 text-yellow-700'
                                        }`}>
                                        {product.status}
                                    </span>
                                </div>
                                <div className="w-24 text-xs text-muted-foreground">
                                    -
                                </div>
                                <div className="w-8 flex justify-end" onClick={(e) => e.stopPropagation()}>
                                    <DropdownMenu>
                                        <DropdownMenuTrigger asChild>
                                            <Button variant="ghost" size="icon" className="h-6 w-6 opacity-0 group-hover:opacity-100 transition-opacity">
                                                <MoreHorizontal className="h-3.5 w-3.5 text-muted-foreground" />
                                            </Button>
                                        </DropdownMenuTrigger>
                                        <DropdownMenuContent align="end">
                                            <DropdownMenuItem
                                                className="text-destructive focus:text-destructive"
                                                onSelect={(e) => {
                                                    e.preventDefault()
                                                    setProductToDelete(product)
                                                }}
                                            >
                                                <Trash2 className="h-3.5 w-3.5 mr-2" />
                                                {t('deleteProduct')}
                                            </DropdownMenuItem>
                                        </DropdownMenuContent>
                                    </DropdownMenu>
                                </div>
                            </div>
                        ))}
                    </div>
                </div>
            )}
        </div>
    )
}
