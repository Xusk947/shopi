"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Plus, Loader2, ArrowLeft, Palette } from "lucide-react"
import { toast } from "sonner"
import { useTranslations } from "next-intl"
import Client, { Local } from "@/lib/client"
import { useShopData } from "@/hooks/use-shop-data"

export function Header() {
    const { activeShop, shopId, locale, session } = useShopData()
    const router = useRouter()
    const t = useTranslations('ShopManage')
    const [creating, setCreating] = useState(false)

    const encoreClient = new Client(Local, {
        auth: () => session?.session.token || ""
    })

    const handleCreateProduct = async () => {
        if (!activeShop) return

        setCreating(true)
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
        } finally {
            setCreating(false)
        }
    }

    if (!activeShop) return null

    return (
        <div className="border-b border-border/40 bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60 sticky top-0 z-10 w-full">
            <div className="w-full px-4 h-12 flex items-center justify-between">
                <div className="flex items-center gap-4">
                    <h1 className="text-sm font-medium">{activeShop.name}</h1>
                    <span className="text-xs text-muted-foreground bg-muted px-2 py-0.5 rounded-full">
                        All Products
                    </span>
                </div>

                <div className="flex items-center gap-2">
                    <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => router.push(`/${locale}/dashboard/${shopId}/theme`)}
                        className="h-8 text-xs gap-2 text-muted-foreground"
                    >
                        <Palette className="h-3.5 w-3.5" />
                        Theme
                    </Button>
                    <Button
                        size="sm"
                        onClick={handleCreateProduct}
                        disabled={creating}
                        className="h-8 text-xs gap-2"
                    >
                        {creating ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Plus className="h-3.5 w-3.5" />}
                        {t('createProduct')}
                    </Button>
                </div>
            </div>
        </div>
    )
}
