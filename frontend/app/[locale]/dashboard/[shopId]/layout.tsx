import { Sidebar } from "@/components/dashboard/sidebar"

export default function ShopLayout({
    children,
}: {
    children: React.ReactNode
}) {
    return (
        <div className="flex min-h-screen bg-background text-foreground">
            <Sidebar />
            <main className="flex-1 pl-[240px]">
                {children}
            </main>
        </div>
    )
}
