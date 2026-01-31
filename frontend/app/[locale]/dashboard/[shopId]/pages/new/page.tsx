"use client"

import { useState } from "react"
import { useParams, useRouter } from "next/navigation"
import { useShopData } from "@/hooks/use-shop-data"
import Client, { Local } from "@/lib/client"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle, CardFooter } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import type { themes } from "@/lib/client"
import { toast } from "sonner"
import { ArrowLeft, Loader2 } from "lucide-react"

export default function CreatePagePage() {
    const { shopId, session, locale } = useShopData()
    const router = useRouter()
    const [loading, setLoading] = useState(false)
    const [formData, setFormData] = useState({
        title: "",
        route: "",
        description: ""
    })

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault()
        if (!shopId || !session) return

        setLoading(true)
        const client = new Client(Local, {
            auth: () => session.session.token
        })

        try {
            // 1. Get Active Theme
            const themeResp = await client.themes.GetOrCreateShopTheme(shopId)
            const themeId = themeResp.theme.id

            // 2. Create Page
            await client.themes.CreatePage(themeId, {
                theme_id: themeId,
                title: formData.title,
                route: formData.route.startsWith('/') ? formData.route : `/${formData.route}`,
                description: formData.description,
                is_dynamic: false,
                sort_order: 0,
                meta_data: {},
                layout_config: {},
                seo_config: {}
            })

            toast.success("Page created successfully")
            router.push(`/${locale}/dashboard/${shopId}/pages`)
        } catch (error) {
            console.error("Failed to create page:", error)
            toast.error("Failed to create page")
        } finally {
            setLoading(false)
        }
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center space-x-2">
                <Button variant="ghost" size="sm" onClick={() => router.back()}>
                    <ArrowLeft className="mr-2 h-4 w-4" /> Back
                </Button>
            </div>

            <div className="flex items-center justify-between">
                <h2 className="text-3xl font-bold tracking-tight">Create New Page</h2>
            </div>

            <div className="grid gap-4 max-w-2xl">
                <Card>
                    <form onSubmit={handleSubmit}>
                        <CardHeader>
                            <CardTitle>Page Details</CardTitle>
                            <CardDescription>
                                Configure the basic settings for your new page.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <div className="space-y-2">
                                <Label htmlFor="title">Page Title</Label>
                                <Input
                                    id="title"
                                    placeholder="e.g. About Us"
                                    required
                                    value={formData.title}
                                    onChange={(e) => setFormData({ ...formData, title: e.target.value })}
                                />
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="route">Route Path</Label>
                                <Input
                                    id="route"
                                    placeholder="e.g. /about"
                                    required
                                    value={formData.route}
                                    onChange={(e) => setFormData({ ...formData, route: e.target.value })}
                                />
                                <p className="text-sm text-muted-foreground">The URL path for this page (e.g., /about).</p>
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor="description">Description</Label>
                                <Textarea
                                    id="description"
                                    placeholder="Optional description for this page"
                                    value={formData.description}
                                    onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                                />
                            </div>
                        </CardContent>
                        <CardFooter>
                            <Button type="submit" disabled={loading}>
                                {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                                Create Page
                            </Button>
                        </CardFooter>
                    </form>
                </Card>
            </div>
        </div>
    )
}
