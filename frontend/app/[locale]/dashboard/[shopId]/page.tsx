"use client"

import { useEffect, useState } from "react"
import { authClient } from "@/lib/auth-client"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Plus, Loader2, Package, ArrowLeft } from "lucide-react"
import { toast } from "sonner"
import { useTranslations } from "next-intl"
import Client, { Local } from "@/lib/client"
import type { shops, products } from "@/lib/client"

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
  const [creating, setCreating] = useState(false)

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
      // Fetch shop by ID - we need to get it from the list since GetShop uses slug
      const shopsData = await encoreClient.shops.ListUserShops()
      const foundShop = shopsData.shops.find(s => s.id === shopId)
      
      if (!foundShop) {
        toast.error(t('shopNotFound'))
        router.push(`/${locale}/dashboard`)
        return
      }
      
      setShop(foundShop)

      // Fetch products for this shop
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

  const handleCreateProduct = async () => {
    if (!shop) return
    
    setCreating(true)
    try {
      // Create empty product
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
      // Redirect to edit page
      router.push(`/${locale}/dashboard/${shopId}/products/${response.product.id}/edit`)
    } catch (err) {
      console.error(err)
      toast.error(t('createProductError'))
    } finally {
      setCreating(false)
    }
  }

  if (isPending || loading) {
    return (
      <div className="flex h-[calc(100vh-64px)] items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-primary" />
      </div>
    )
  }

  if (!shop) {
    return null
  }

  return (
    <div className="container mx-auto py-10 px-4">
      <div className="mb-8">
        <Button 
          variant="ghost" 
          onClick={() => router.push(`/${locale}/dashboard`)}
          className="mb-4"
        >
          <ArrowLeft className="h-4 w-4 mr-2" />
          {t('backToDashboard')}
        </Button>
        
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold tracking-tight">{shop.name}</h1>
            <p className="text-muted-foreground">{t('manageProducts')}</p>
          </div>
          
          <Button 
            onClick={handleCreateProduct} 
            disabled={creating}
            className="gap-2"
          >
            {creating ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Plus className="h-4 w-4" />
            )}
            {t('createProduct')}
          </Button>
        </div>
      </div>

      {products.length === 0 ? (
        <Card className="flex flex-col items-center justify-center py-20 bg-muted/20 border-dashed">
          <Package className="h-12 w-12 text-muted-foreground mb-4" />
          <h2 className="text-xl font-semibold">{t('noProducts')}</h2>
          <p className="text-muted-foreground mb-6 text-center max-w-xs">
            {t('noProductsDescription')}
          </p>
          <Button variant="outline" onClick={handleCreateProduct} disabled={creating}>
            {creating ? (
              <Loader2 className="h-4 w-4 animate-spin mr-2" />
            ) : (
              <Plus className="h-4 w-4 mr-2" />
            )}
            {t('createFirstProduct')}
          </Button>
        </Card>
      ) : (
        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
          {products.map((product) => (
            <Card 
              key={product.id} 
              className="overflow-hidden transition-all hover:shadow-md cursor-pointer"
              onClick={() => router.push(`/${locale}/dashboard/${shopId}/products/${product.id}/edit`)}
            >
              <CardHeader>
                <CardTitle className="line-clamp-2">{product.title}</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-sm text-muted-foreground line-clamp-3">
                  {product.description || t('noDescription')}
                </p>
                <div className="mt-4 flex items-center gap-2">
                  <span className={`text-xs px-2 py-1 rounded-full ${
                    product.status === 'active' ? 'bg-green-100 text-green-700' :
                    product.status === 'draft' ? 'bg-gray-100 text-gray-700' :
                    'bg-yellow-100 text-yellow-700'
                  }`}>
                    {product.status}
                  </span>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  )
}
