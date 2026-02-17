import { notFound } from 'next/navigation'
import type { Metadata } from 'next'
import Client, { Local } from '@/lib/client'

const LOCALES = ['en', 'ru'] as const
const baseURL = (typeof process !== 'undefined' && process.env.ENCORE_API_URL) || Local
const api = new Client(baseURL)

async function getShop (shopId: string) {
  try {
    return await api.shops.GetShop(shopId)
  } catch {
    return null
  }
}

type Props = {
  children: React.ReactNode
  params: Promise<{ shop_id: string; locale: string }>
}

export async function generateMetadata ({ params }: { params: Promise<{ shop_id: string; locale: string }> }): Promise<Metadata> {
  const { shop_id, locale } = await params
  if (!LOCALES.includes(locale as typeof LOCALES[number])) return { title: 'Shop' }
  const shop = await getShop(shop_id)
  return {
    title: shop?.name ?? 'Shop',
    description: shop?.description ?? undefined
  }
}

export default async function ShopLocaleLayout ({ children, params }: Props) {
  const { locale } = await params

  if (!LOCALES.includes(locale as typeof LOCALES[number])) {
    notFound()
  }

  return (
    <div className="min-h-screen flex flex-col">
      {children}
    </div>
  )
}
