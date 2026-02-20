"use client"

import { useEffect, useState } from "react"
import { authClient } from "@/lib/auth-client"
import { useRouter, useParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { toast } from "sonner"
import { useTranslations } from "next-intl"
import Client, { Local } from "@/lib/client"
import { useShopData } from "@/hooks/use-shop-data"

export default function ShopSettingsPage() {
    const { data: session, isPending } = authClient.useSession()
    const router = useRouter()
    const params = useParams()
    const locale = params.locale as string
    const shopId = params.shopId as string
    const t = useTranslations("ShopSettings")

    const { activeShop, loading: shopLoading } = useShopData()
    const [name, setName] = useState("")
    const [description, setDescription] = useState("")
    const [saving, setSaving] = useState(false)

    const encoreClient = new Client(Local, {
        auth: () => session?.session.token || ""
    })

    useEffect(() => {
        if (!isPending && !session) {
            router.push(`/${locale}`)
        }
    }, [session, isPending, router, locale])

    useEffect(() => {
        if (activeShop && activeShop.id === shopId) {
            setName(activeShop.name ?? "")
            setDescription(activeShop.description ?? "")
        }
    }, [activeShop, shopId])

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        if (!shopId) return
        setSaving(true)
        try {
            await encoreClient.shops.UpdateShop(shopId, {
                name: name.trim(),
                description: description.trim(),
                logo_url: activeShop?.logo_url ?? ""
            })
            toast.success(t("saveSuccess"))
            window.dispatchEvent(new Event("shop-updated"))
        } catch (err) {
            console.error(err)
            toast.error(t("saveError"))
        } finally {
            setSaving(false)
        }
    }

    if (isPending || shopLoading) {
        return (
            <div className="flex h-[60vh] items-center justify-center">
                <div className="h-4 w-4 animate-spin rounded-full border-2 border-primary border-t-transparent" />
            </div>
        )
    }

    if (!session) {
        return null
    }

    return (
        <div className="container max-w-2xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
            <h1 className="text-xl font-semibold tracking-tight mb-6">{t("title")}</h1>
            <form onSubmit={handleSubmit} className="space-y-6">
                <div className="space-y-2">
                    <Label htmlFor="shop-name">{t("nameLabel")}</Label>
                    <Input
                        id="shop-name"
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                        placeholder={t("namePlaceholder")}
                        className="max-w-md"
                    />
                </div>
                <div className="space-y-2">
                    <Label htmlFor="shop-description">{t("descriptionLabel")}</Label>
                    <Textarea
                        id="shop-description"
                        value={description}
                        onChange={(e) => setDescription(e.target.value)}
                        placeholder={t("descriptionPlaceholder")}
                        rows={4}
                        className="max-w-md resize-y"
                    />
                </div>
                <Button type="submit" disabled={saving}>
                    {saving ? t("saving") : t("saveButton")}
                </Button>
            </form>
        </div>
    )
}
