"use client"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useState } from "react"
import { authClient } from "@/lib/auth-client"
import { useRouter } from "next/navigation"
import { toast } from "sonner"
import { Loader2 } from "lucide-react"

export function AuthForm({ type = "login", locale, onSuccess }: { type?: "login" | "register", locale: string, onSuccess?: () => void }) {
    const [mode, setMode] = useState(type)
    const [email, setEmail] = useState("")
    const [password, setPassword] = useState("")
    const [name, setName] = useState("")
    const [loading, setLoading] = useState(false)
    const router = useRouter()

    const handleAuth = async () => {
        if (!email || !password || (mode === "register" && !name)) {
            toast.error("Please fill in all fields")
            return
        }

        setLoading(true)
        try {
            if (mode === "register") {
                const { data, error } = await authClient.signUp.email({
                    email,
                    password,
                    name,
                })
                if (error) throw error
                toast.success("Account created!")
                if (onSuccess) onSuccess()
                router.push(`/${locale}/dashboard`)
            } else {
                const { data, error } = await authClient.signIn.email({
                    email,
                    password,
                })
                if (error) throw error
                toast.success("Logged in!")
                if (onSuccess) onSuccess()
                router.push(`/${locale}/dashboard`)
            }
        } catch (err: any) {
            console.error(err)
            const message = err.message || "Authentication failed"
            toast.error(message)
        } finally {
            setLoading(false)
        }
    }

    return (
        <div className="grid gap-6">
            <div className="flex flex-col space-y-2 text-center">
                <h1 className="text-2xl font-semibold tracking-tight">
                    {mode === "login" ? "Welcome back" : "Create an account"}
                </h1>
                <p className="text-sm text-muted-foreground">
                    {mode === "login"
                        ? "Enter your email to sign in to your account"
                        : "Enter your details below to create your account"}
                </p>
            </div>

            <div className="grid gap-4">
                {mode === "register" && (
                    <div className="grid gap-2">
                        <Label htmlFor="name">Name</Label>
                        <Input
                            id="name"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            placeholder="John Doe"
                            disabled={loading}
                            onKeyDown={(e) => e.key === "Enter" && handleAuth()}
                        />
                    </div>
                )}
                <div className="grid gap-2">
                    <Label htmlFor="email">Email</Label>
                    <Input
                        id="email"
                        type="email"
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                        placeholder="name@example.com"
                        disabled={loading}
                        onKeyDown={(e) => e.key === "Enter" && handleAuth()}
                    />
                </div>
                <div className="grid gap-2">
                    <Label htmlFor="password">Password</Label>
                    <Input
                        id="password"
                        type="password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        disabled={loading}
                        onKeyDown={(e) => e.key === "Enter" && handleAuth()}
                    />
                </div>
                <Button onClick={handleAuth} disabled={loading} className="w-full">
                    {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                    {mode === "login" ? "Sign In" : "Sign Up"}
                </Button>
            </div>

            <div className="relative">
                <div className="absolute inset-0 flex items-center">
                    <span className="w-full border-t" />
                </div>
                <div className="relative flex justify-center text-xs uppercase">
                    <span className="bg-background px-2 text-muted-foreground">
                        Or continue with
                    </span>
                </div>
            </div>

            <div className="text-center text-sm">
                {mode === "login" ? (
                    <p className="text-muted-foreground">
                        Don&apos;t have an account?{" "}
                        <button
                            onClick={() => setMode("register")}
                            className="font-medium text-primary underline-offset-4 hover:underline"
                        >
                            Sign up
                        </button>
                    </p>
                ) : (
                    <p className="text-muted-foreground">
                        Already have an account?{" "}
                        <button
                            onClick={() => setMode("login")}
                            className="font-medium text-primary underline-offset-4 hover:underline"
                        >
                            Sign in
                        </button>
                    </p>
                )}
            </div>
        </div>
    )
}
