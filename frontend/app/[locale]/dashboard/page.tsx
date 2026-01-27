"use client"

import { useEffect, useState } from "react"
import { authClient } from "@/lib/auth-client"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Plus, Pencil, Trash2, Globe, Loader2, Store } from "lucide-react"
import { toast } from "sonner"
import { useTranslations } from "next-intl"
import Client, { Local } from "@/lib/client"

import type { shops } from "@/lib/client"

type Shop = shops.Shop

export default function DashboardPage() {
  const { data: session, isPending } = authClient.useSession()
  const router = useRouter()
  const params = useParams()
  const locale = params.locale as string
  const t = useTranslations('Dashboard')
  
  const [shops, setShops] = useState<Shop[]>([])
  const [loading, setLoading] = useState(true)
  const [isCreateOpen, setIsCreateOpen] = useState(false)
  const [isEditOpen, setIsEditOpen] = useState(false)
  const [currentShop, setCurrentShop] = useState<Shop | null>(null)
  
  const [formData, setFormData] = useState({
    name: ""
  })

  const encoreClient = new Client(Local, {
    auth: () => session?.session.token || ""
  })

  useEffect(() => {
    if (!isPending && !session) {
      router.push(`/${locale}`)
    } else if (session) {
      fetchShops()
    }
  }, [session, isPending, router, locale])

  const fetchShops = async () => {
    try {
      const data = await encoreClient.shops.ListUserShops()
      setShops(data.shops || [])
    } catch (err) {
      console.error(err)
      toast.error(t('toast.loadError'))
    } finally {
      setLoading(false)
    }
  }

  const handleCreateShop = async () => {
    try {
      await encoreClient.shops.CreateShop({
        name: formData.name,
        description: "",
        slug: "",
        logo_url: ""
      })
      toast.success(t('toast.createSuccess'))
      setIsCreateOpen(false)
      setFormData({ name: "" })
      fetchShops()
    } catch (err) {
      toast.error(t('toast.createError'))
    }
  }

  const handleUpdateShop = async () => {
    if (!currentShop) return
    try {
      await encoreClient.shops.UpdateShop(currentShop.id, {
        name: formData.name,
        description: currentShop.description || "",
        logo_url: currentShop.logo_url || "",
        is_active: currentShop.is_active
      })
      toast.success(t('toast.updateSuccess'))
      setIsEditOpen(false)
      fetchShops()
    } catch (err) {
      toast.error(t('toast.updateError'))
    }
  }

  const handleDeleteShop = async (id: string) => {
    if (!confirm(t('deleteConfirm'))) return
    try {
      await encoreClient.shops.DeleteShop(id)
      toast.success(t('toast.deleteSuccess'))
      fetchShops()
    } catch (err) {
      toast.error(t('toast.deleteError'))
    }
  }

  if (isPending || loading) {
    return (
      <div className="flex h-[calc(100vh-64px)] items-center justify-center">
        <Loader2 className="h-8 w-8 animate-spin text-primary" />
      </div>
    )
  }

  return (
    <div className="container mx-auto py-10 px-4">
      <div className="flex items-center justify-between mb-8">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">{t('title')}</h1>
          <p className="text-muted-foreground">{t('description')}</p>
        </div>
        
        <Dialog open={isCreateOpen} onOpenChange={setIsCreateOpen}>
          <DialogTrigger asChild>
            <Button className="gap-2">
              <Plus className="h-4 w-4" />
              {t('createShop')}
            </Button>
          </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>{t('createDialog.title')}</DialogTitle>
              <DialogDescription>{t('createDialog.description')}</DialogDescription>
            </DialogHeader>
            <div className="grid gap-4 py-4">
              <div className="grid gap-2">
                <Label htmlFor="name">{t('createDialog.nameLabel')}</Label>
                <Input 
                  id="name" 
                  placeholder={t('createDialog.namePlaceholder')} 
                  value={formData.name}
                  onChange={(e) => setFormData({...formData, name: e.target.value})}
                  autoFocus
                />
              </div>
            </div>
            <DialogFooter>
              <Button onClick={handleCreateShop} disabled={!formData.name}>{t('createDialog.createButton')}</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>

      {shops.length === 0 ? (
        <Card className="flex flex-col items-center justify-center py-20 bg-muted/20 border-dashed">
          <Store className="h-12 w-12 text-muted-foreground mb-4" />
          <h2 className="text-xl font-semibold">{t('noShopsTitle')}</h2>
          <p className="text-muted-foreground mb-6 text-center max-w-xs">
            {t('noShopsDescription')}
          </p>
          <Button variant="outline" onClick={() => setIsCreateOpen(true)}>{t('createFirstShop')}</Button>
        </Card>
      ) : (
        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
          {shops.map((shop) => (
            <Card key={shop.id} className="overflow-hidden transition-all hover:shadow-md">
              <CardContent className="p-6">
                <div className="flex items-start justify-between">
                  <div className="flex items-center gap-3">
                    <div className="h-10 w-10 rounded-lg bg-primary/10 flex items-center justify-center">
                      <Store className="h-5 w-5 text-primary" />
                    </div>
                    <div>
                      <h3 className="font-bold text-lg">{shop.name}</h3>
                    </div>
                  </div>
                  <div className="flex gap-1">
                    <Button 
                      variant="ghost" 
                      size="icon"
                      onClick={() => {
                        setCurrentShop(shop)
                        setFormData({
                          name: shop.name
                        })
                        setIsEditOpen(true)
                      }}
                    >
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button 
                      variant="ghost" 
                      size="icon" 
                      className="text-destructive hover:text-destructive"
                      onClick={() => handleDeleteShop(shop.id)}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                </div>
                <div className="mt-6">
                  <Button variant="outline" className="w-full" onClick={() => router.push(`/${locale}/dashboard/${shop.id}`)}>
                    {t('manageShop')}
                  </Button>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      {/* Edit Dialog */}
      <Dialog open={isEditOpen} onOpenChange={setIsEditOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t('editDialog.title')}</DialogTitle>
            <DialogDescription>{t('editDialog.description')}</DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <Label htmlFor="edit-name">{t('editDialog.nameLabel')}</Label>
              <Input 
                id="edit-name" 
                value={formData.name}
                onChange={(e) => setFormData({...formData, name: e.target.value})}
                autoFocus
              />
            </div>
          </div>
          <DialogFooter>
            <Button onClick={handleUpdateShop} disabled={!formData.name}>{t('editDialog.saveButton')}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
