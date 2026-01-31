"use client"

import { useState, useEffect } from "react"
import { useRouter, useParams, usePathname } from "next/navigation"
import { authClient } from "@/lib/auth-client"
import Client, { Local } from "@/lib/client"
import type { shops } from "@/lib/client"

type Shop = shops.Shop

export function useShopData() {
    const router = useRouter()
    const params = useParams()
    const pathname = usePathname()
    const locale = params.locale as string
    const shopId = params.shopId as string

    const { data: session } = authClient.useSession()
    const [activeShop, setActiveShop] = useState<Shop | null>(null)
    const [allShops, setAllShops] = useState<Shop[]>([])
    const [loading, setLoading] = useState(false)

    const encoreClient = new Client(Local, {
        auth: () => session?.session.token || ""
    })

    useEffect(() => {
        if (!session) {
            setActiveShop(null)
            return
        }

        const fetchShops = async () => {
            // Only set loading if we don't have shops yet
            if (allShops.length === 0) {
                setLoading(true)
            }
            try {
                const data = await encoreClient.shops.ListUserShops()
                const shopsList = data.shops || []
                setAllShops(shopsList)

                // Logic to set active shop based on ID or default
                if (shopId) {
                    const found = shopsList.find(s => s.id === shopId)
                    if (found) setActiveShop(found)
                } else if (shopsList.length > 0 && !shopId) {
                    if (pathname === `/${locale}/dashboard`) {
                        setActiveShop(shopsList[0])
                        router.push(`/${locale}/dashboard/${shopsList[0].id}`)
                    }
                }
            } catch (e) {
                console.error(e)
            } finally {
                setLoading(false)
            }
        }

        // If we already have shops and just changed params, just update activeShop locally without refetching immediately
        if (allShops.length > 0 && shopId) {
            const found = allShops.find(s => s.id === shopId)
            if (found) setActiveShop(found)
        } else {
            fetchShops()
        }

    }, [shopId, session, locale, router, allShops.length, pathname])

    return {
        activeShop,
        allShops,
        loading,
        locale,
        shopId,
        session
    }
}
