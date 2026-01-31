"use client"

import { useEffect, useState } from "react"
import { useParams, useRouter } from "next/navigation"
import { useShopData } from "@/hooks/use-shop-data"
import Client, { Local } from "@/lib/client"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Plus, Pencil, Trash2 } from "lucide-react"
import type { themes } from "@/lib/client"
import { toast } from "sonner"

export default function PagesPage() {
    const { shopId, session, locale } = useShopData()
    const router = useRouter()
    const params = useParams()
    const [theme, setTheme] = useState<themes.Theme | null>(null)
    const [pages, setPages] = useState<themes.ThemePage[]>([])
    const [loading, setLoading] = useState(true)

    useEffect(() => {
        if (!shopId || !session) return

        const fetchData = async () => {
            setLoading(true)
            const client = new Client(Local, {
                auth: () => session.session.token
            })

            try {
                // 1. Get Active Theme
                const themeResp = await client.themes.GetOrCreateShopTheme(shopId)
                setTheme(themeResp.theme)

                // 2. List Pages for the Theme
                const pagesResp = await client.themes.ListPages(themeResp.theme.id)
                setPages(pagesResp.pages || [])

            } catch (error) {
                console.error("Failed to fetch pages:", error)
                toast.error("Failed to load pages")
            } finally {
                setLoading(false)
            }
        }

        fetchData()
    }, [shopId, session])

    if (loading) {
        return <div className="p-8 text-center text-muted-foreground">Loading pages...</div>
    }

    return (
        <div className="flex-1 space-y-4 p-8 pt-6">
            <div className="flex items-center justify-between space-y-2">
                <h2 className="text-3xl font-bold tracking-tight">Pages</h2>
                <div className="flex items-center space-x-2">
                    <Button onClick={() => router.push(`/${locale}/dashboard/${shopId}/pages/new`)}>
                        <Plus className="mr-2 h-4 w-4" /> Create Page
                    </Button>
                </div>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Theme Pages</CardTitle>
                    <CardDescription>
                        Manage the pages available in your active theme.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>Title</TableHead>
                                <TableHead>Route</TableHead>
                                <TableHead>Type</TableHead>
                                <TableHead className="text-right">Actions</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {pages.map((page) => (
                                <TableRow key={page.id}>
                                    <TableCell className="font-medium">{page.title}</TableCell>
                                    <TableCell>{page.route}</TableCell>
                                    <TableCell>{page.is_dynamic ? "Dynamic" : "Static"}</TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-2">
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() => router.push(`/${locale}/dashboard/${shopId}/pages/${page.id}`)}
                                            >
                                                <Pencil className="h-4 w-4" />
                                            </Button>
                                            <Button variant="ghost" size="sm" className="text-red-500 hover:text-red-600">
                                                <Trash2 className="h-4 w-4" />
                                            </Button>
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))}
                            {pages.length === 0 && (
                                <TableRow>
                                    <TableCell colSpan={4} className="h-24 text-center">
                                        No pages found.
                                    </TableCell>
                                </TableRow>
                            )}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </div>
    )
}
