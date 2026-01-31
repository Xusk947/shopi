import { Header } from "./_components/header"

export default function ProductsLayout({
    children,
}: {
    children: React.ReactNode
}) {
    return (
        <div className="min-h-screen bg-background">
            <Header />
            {children}
        </div>
    )
}
