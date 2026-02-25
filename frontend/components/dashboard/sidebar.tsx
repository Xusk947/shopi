"use client"

import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Store, Settings, User, LogOut, Package, ExternalLink, Palette } from "lucide-react"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useRouter, usePathname } from "next/navigation"
import { useTranslations } from "next-intl"
import type { shops } from "@/lib/client"
import { cn } from "@/lib/utils"
import { toast } from "sonner"
import Client, { Local } from "@/lib/client"
import { TeamSwitcher } from "./team-switcher"
import { useShopData } from "@/hooks/use-shop-data"

type Shop = shops.Shop

export function Sidebar() {
    const { activeShop, allShops, loading, locale, shopId, session } = useShopData()
    const router = useRouter()
    const pathname = usePathname()
    const t = useTranslations("Dashboard")
    const [isCreateOpen, setIsCreateOpen] = useState(false)
    const [createName, setCreateName] = useState("")
    const [creating, setCreating] = useState(false)

    const encoreClient = new Client(Local, {
        auth: () => session?.session.token || ""
    })

    const handleCreateShop = async () => {
        if (!createName.trim()) return
        setCreating(true)
        try {
            const response = await encoreClient.shops.CreateShop({
                name: createName.trim(),
                description: "",
                slug: "",
                logo_url: ""
            })
            toast.success(t("toast.createSuccess"))
            setIsCreateOpen(false)
            setCreateName("")
            router.push(`/${locale}/dashboard/${response.shop.id}`)
        } catch {
            toast.error(t("toast.createError"))
        } finally {
            setCreating(false)
        }
    }

    const handleCreateOpenChange = (open: boolean) => {
        setIsCreateOpen(open)
        if (!open) setCreateName("")
    }

    const isActive = (path: string) => pathname?.includes(path)

    const SidebarItem = ({ icon: Icon, label, onClick, active, variant = "default" }: any) => (
        <Button
            variant="ghost"
            onClick={onClick}
            className={cn(
                "w-full justify-start h-8 px-2 text-sm font-medium mb-0.5",
                active
                    ? "bg-muted/60 text-foreground"
                    : "text-muted-foreground hover:text-foreground hover:bg-muted/40",
                variant === "destructive" && "text-red-500 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-950/20"
            )}
        >
            <Icon className={cn("h-4 w-4 mr-2", active ? "text-foreground" : "text-muted-foreground", variant === "destructive" && "text-red-500")} />
            {label}
        </Button>
    )

    return (
        <div className="w-[240px] h-screen bg-background flex flex-col fixed left-0 top-0 z-30 transition-all duration-300">
            <Dialog open={isCreateOpen} onOpenChange={handleCreateOpenChange}>
                <DialogContent className="sm:max-w-[425px]">
                    <DialogHeader>
                        <DialogTitle>{t("createDialog.title")}</DialogTitle>
                        <DialogDescription>{t("createDialog.description")}</DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-4 py-4">
                        <div className="grid gap-2">
                            <Label htmlFor="sidebar-create-name" className="text-right sr-only">
                                {t("createDialog.nameLabel")}
                            </Label>
                            <Input
                                id="sidebar-create-name"
                                placeholder={t("createDialog.namePlaceholder")}
                                value={createName}
                                onChange={(e) => setCreateName(e.target.value)}
                                onKeyDown={(e) => e.key === "Enter" && handleCreateShop()}
                                autoFocus
                                className="col-span-3"
                            />
                        </div>
                    </div>
                    <DialogFooter>
                        <Button
                            onClick={handleCreateShop}
                            disabled={!createName.trim() || creating}
                        >
                            {creating ? t("createDialog.createButton") + "…" : t("createDialog.createButton")}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
            <div className="p-3">
                <TeamSwitcher
                    activeShop={activeShop}
                    allShops={allShops}
                    isLoading={loading}
                    locale={locale}
                    onCreateClick={() => setIsCreateOpen(true)}
                />

                {/* Navigation Items */}
                <div className="space-y-0.5">
                    {shopId ? (
                        <>
                            <a
                                href={`${process.env.NEXT_PUBLIC_STOREFRONT_URL ?? 'http://localhost:3001'}/${shopId}/${locale ?? 'en'}`}
                                target="_blank"
                                rel="noopener noreferrer"
                                className={cn(
                                    "flex w-full justify-start h-8 px-2 text-sm font-medium mb-0.5 rounded-md",
                                    "text-muted-foreground hover:text-foreground hover:bg-muted/40"
                                )}
                            >
                                <ExternalLink className="h-4 w-4 mr-2 text-muted-foreground shrink-0" />
                                View store
                            </a>
                            <div className="px-2 text-[10px] font-medium text-muted-foreground/70 uppercase tracking-wider mb-2 mt-4">
                                Store Management
                            </div>
                            <SidebarItem
                                icon={Package}
                                label="Products"
                                active={isActive('/products')}
                                onClick={() => router.push(`/${locale}/dashboard/${shopId}`)}
                            />

                            <div className="px-2 text-[10px] font-medium text-muted-foreground/70 uppercase tracking-wider mb-2 mt-6">
                                Configuration
                            </div>
                            <SidebarItem
                                icon={Palette}
                                label="Theme"
                                active={isActive('/theme')}
                                onClick={() => router.push(`/${locale}/dashboard/${shopId}/theme`)}
                            />
                            <SidebarItem
                                icon={Settings}
                                label="Settings"
                                active={isActive('/settings')}
                                onClick={() => router.push(`/${locale}/dashboard/${shopId}/settings`)}
                            />
                        </>
                    ) : (
                        <>
                            <SidebarItem
                                icon={Store}
                                label="Shops"
                                active={pathname === `/${locale}/dashboard`}
                                onClick={() => router.push(`/${locale}/dashboard`)}
                            />
                            <SidebarItem
                                icon={Store}
                                label="Create with AI"
                                active={pathname === `/${locale}/dashboard/create-shop`}
                                onClick={() => router.push(`/${locale}/dashboard/create-shop`)}
                            />
                            <SidebarItem
                                icon={Settings}
                                label="Settings"
                                onClick={() => { }}
                            />
                            <SidebarItem
                                icon={User}
                                label="Account"
                                onClick={() => { }}
                            />
                        </>
                    )}
                </div>
            </div>

            <div className="mt-auto p-4 border-t border-border/40">
                <div className="flex items-center gap-3 px-1 py-1">
                    <div className="h-8 w-8 rounded-full bg-muted border border-border flex items-center justify-center">
                        <User className="h-4 w-4 text-muted-foreground" />
                    </div>
                    <div className="flex flex-col overflow-hidden">
                        <span className="text-xs font-medium truncate">{session?.user.name}</span>
                        <span className="text-[10px] text-muted-foreground truncate">{session?.user.email}</span>
                    </div>
                </div>
                <Button
                    variant="ghost"
                    className="w-full justify-start h-8 px-2 text-xs text-muted-foreground hover:text-foreground mt-2"
                    onClick={() => {/* TODO: Implement logout */ }}
                >
                    <LogOut className="h-3.5 w-3.5 mr-2" />
                    Log out
                </Button>
            </div>
        </div>
    )
}
