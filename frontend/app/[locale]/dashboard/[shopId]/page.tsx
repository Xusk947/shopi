"use client"

import { useEffect } from "react"
import { useRouter, useParams } from "next/navigation"
import { Loader2 } from "lucide-react"

export default function ShopRedirectPage() {
  const router = useRouter()
  const params = useParams()
  const locale = params.locale as string
  const shopId = params.shopId as string

  useEffect(() => {
    if (locale && shopId) {
      router.replace(`/${locale}/dashboard/${shopId}/products`)
    }
  }, [locale, shopId, router])

  return (
    <div className="flex h-screen items-center justify-center bg-background">
      <div className="flex flex-col items-center gap-4">
        <div className="h-4 w-4 animate-spin rounded-full border-2 border-primary border-t-transparent" />
      </div>
    </div>
  )
}
