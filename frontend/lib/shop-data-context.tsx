"use client"

import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react"
import { useRouter, useParams, usePathname } from "next/navigation"
import { useSession } from "@/lib/session-context"
import { api } from "@/lib/api"
import type { shops } from "@/lib/client"

type Shop = shops.Shop

type ShopDataValue = {
  activeShop: Shop | null
  allShops: Shop[]
  loading: boolean
  locale: string
  shopId: string
  session: ReturnType<typeof useSession>["data"]
}

const ShopDataContext = createContext<ShopDataValue | null>(null)

export function ShopDataProvider({ children }: { children: ReactNode }) {
  const router = useRouter()
  const params = useParams()
  const pathname = usePathname()
  const locale = (params?.locale as string) ?? ""
  const shopId = (params?.shopId as string) ?? ""

  const { data: session } = useSession()
  const [activeShop, setActiveShop] = useState<Shop | null>(null)
  const [allShops, setAllShops] = useState<Shop[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!session) {
      setActiveShop(null)
      setAllShops([])
      return
    }

    async function fetchShops() {
      setLoading(true)
      try {
        const data = await api.shops.ListUserShops()
        const shopsList = data.shops || []
        setAllShops(shopsList)
        if (shopId) {
          const found = shopsList.find((s) => s.id === shopId)
          if (found) setActiveShop(found)
        } else if (shopsList.length > 0 && pathname === `/${locale}/dashboard`) {
          setActiveShop(shopsList[0])
          router.push(`/${locale}/dashboard/${shopsList[0].id}`)
        }
      } catch (e) {
        console.error(e)
      } finally {
        setLoading(false)
      }
    }

    if (allShops.length > 0 && shopId) {
      const found = allShops.find((s) => s.id === shopId)
      if (found) setActiveShop(found)
      else fetchShops()
    } else {
      fetchShops()
    }
    // allShops intentionally omitted to avoid refetch loop after setAllShops
  }, [session, shopId, locale, pathname, router]) // eslint-disable-line react-hooks/exhaustive-deps

  // Refetch on shop-updated (e.g. settings page)
  useEffect(() => {
    if (!session) return
    const onShopUpdated = async () => {
      try {
        const data = await api.shops.ListUserShops()
        const shopsList = data.shops || []
        setAllShops(shopsList)
        if (shopId) {
          const found = shopsList.find((s) => s.id === shopId)
          if (found) setActiveShop(found)
        }
      } catch (e) {
        console.error(e)
      }
    }
    window.addEventListener("shop-updated", onShopUpdated)
    return () => window.removeEventListener("shop-updated", onShopUpdated)
  }, [session, shopId])

  const value: ShopDataValue = {
    activeShop,
    allShops,
    loading,
    locale,
    shopId,
    session,
  }

  return (
    <ShopDataContext.Provider value={value}>{children}</ShopDataContext.Provider>
  )
}

export function useShopData(): ShopDataValue {
  const ctx = useContext(ShopDataContext)
  if (!ctx) throw new Error("useShopData must be used within ShopDataProvider")
  return ctx
}
