"use client"

import { useEffect, useState } from "react"
import { authClient } from "@/lib/auth-client"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Plus, Store, Loader2 } from "lucide-react"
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

  const [loading, setLoading] = useState(true)
  const [isCreateOpen, setIsCreateOpen] = useState(false)

  const [formData, setFormData] = useState({
    name: ""
  })

  // Start with loading state true to avoid flashing content before redirect
  const encoreClient = new Client(Local, {
    auth: () => session?.session.token || ""
  })

  useEffect(() => {
    if (!isPending && !session) {
      router.push(`/${locale}`)
    } else if (session) {
      checkShopsAndRedirect()
    }
  }, [session, isPending, router, locale])

  const checkShopsAndRedirect = async () => {
    try {
      const data = await encoreClient.shops.ListUserShops()
      const userShops = data.shops || []

      if (userShops.length > 0) {
        // Redirect to the first shop
        router.push(`/${locale}/dashboard/${userShops[0].id}`)
      } else {
        // No shops, stay here to show create UI
        setLoading(false)
      }
    } catch (err) {
      console.error(err)
      toast.error(t('toast.loadError'))
      setLoading(false)
    }
  }

  const handleCreateShop = async () => {
    try {
      const response = await encoreClient.shops.CreateShop({
        name: formData.name,
        description: "",
        slug: "",
        logo_url: ""
      })
      toast.success(t('toast.createSuccess'))
      setIsCreateOpen(false)
      // Redirect to the new shop immediately
      router.push(`/${locale}/dashboard/${response.shop.id}`)
    } catch (err) {
      toast.error(t('toast.createError'))
    }
  }

  if (isPending || loading) {
    return (
      <div className="flex h-screen items-center justify-center bg-background">
        <div className="flex flex-col items-center gap-4">
          <div className="h-4 w-4 animate-spin rounded-full border-2 border-primary border-t-transparent" />
          <p className="text-xs text-muted-foreground animate-pulse">Redirecting to your shop...</p>
        </div>
      </div>
    )
  }

  // Only render this if NO shops exist
  return (
    <div className="min-h-screen bg-background flex flex-col items-center justify-center">
      <div className="max-w-md w-full px-4 text-center">
        <div className="bg-primary/5 p-4 rounded-full w-16 h-16 mx-auto mb-6 flex items-center justify-center">
          <Store className="h-8 w-8 text-primary" />
        </div>

        <h1 className="text-2xl font-semibold tracking-tight mb-2">Welcome to Shopi</h1>
        <p className="text-muted-foreground mb-8 text-sm">
          You don't have any shops yet. Create your first shop to get started managing products and orders.
        </p>

        <Button
          size="lg"
          variant="outline"
          className="w-full mb-3"
          onClick={() => router.push(`/${locale}/dashboard/create-shop`)}
        >
          Create with AI (chat + photos)
        </Button>
        <Dialog open={isCreateOpen} onOpenChange={setIsCreateOpen}>
          <DialogTrigger asChild>
            <Button size="lg" className="w-full">
              <Plus className="h-4 w-4 mr-2" />
              {t('createFirstShop')}
            </Button>
          </DialogTrigger>
          <DialogContent className="sm:max-w-[425px]">
            <DialogHeader>
              <DialogTitle>{t('createDialog.title')}</DialogTitle>
              <DialogDescription>{t('createDialog.description')}</DialogDescription>
            </DialogHeader>
            <div className="grid gap-4 py-4">
              <div className="grid gap-2">
                <Label htmlFor="name" className="text-right sr-only">
                  {t('createDialog.nameLabel')}
                </Label>
                <Input
                  id="name"
                  placeholder={t('createDialog.namePlaceholder')}
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  autoFocus
                  className="col-span-3"
                />
              </div>
            </div>
            <DialogFooter>
              <Button onClick={handleCreateShop} disabled={!formData.name}>{t('createDialog.createButton')}</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      </div>
    </div>
  )
}
