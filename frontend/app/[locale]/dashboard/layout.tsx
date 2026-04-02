import { Sidebar } from "@/components/dashboard/sidebar"
import { ShopDataProvider } from "@/lib/shop-data-context"

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <ShopDataProvider>
      <div className="flex min-h-screen bg-background text-foreground">
        <Sidebar />
        <main className="flex-1 pl-[240px]">
          {children}
        </main>
      </div>
    </ShopDataProvider>
  )
}
