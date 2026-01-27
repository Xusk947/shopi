"use client"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useState } from "react"
import { authClient } from "@/lib/auth-client"
import { useRouter } from "next/navigation"
import { toast } from "sonner"
import { Loader2 } from "lucide-react"

export function AuthDialog({ type = "login", locale }: { type?: "login" | "register", locale: string }) {
  const [mode, setType] = useState(type)
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [name, setName] = useState("")
  const [loading, setLoading] = useState(false)
  const router = useRouter()

  const handleAuth = async () => {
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
        router.push(`/${locale}/dashboard`)
      } else {
        const { data, error } = await authClient.signIn.email({
          email,
          password,
        })
        if (error) throw error
        toast.success("Logged in!")
        router.push(`/${locale}/dashboard`)
      }
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : "Something went wrong"
      toast.error(message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <DialogContent className="sm:max-w-[425px]">
      <DialogHeader>
        <DialogTitle>{mode === "login" ? "Login" : "Create Account"}</DialogTitle>
        <DialogDescription>
          {mode === "login" ? "Enter your credentials to access your account" : "Join Shopi today"}
        </DialogDescription>
      </DialogHeader>
      <div className="grid gap-4 py-4">
          <>
            {mode === "register" && (
              <div className="grid gap-2">
                <Label htmlFor="name">Name</Label>
                <Input id="name" value={name} onChange={(e) => setName(e.target.value)} placeholder="John Doe" />
              </div>
            )}
            <div className="grid gap-2">
              <Label htmlFor="email">Email</Label>
              <Input id="email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="m@example.com" />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="password">Password</Label>
              <Input id="password" type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
            </div>
            <Button onClick={handleAuth} disabled={loading}>
              {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              {mode === "login" ? "Sign In" : "Sign Up"}
            </Button>
            <div className="text-center text-sm">
              {mode === "login" ? (
                <button onClick={() => setType("register")} className="text-blue-500 hover:underline">Don't have an account? Sign up</button>
              ) : (
                <button onClick={() => setType("login")} className="text-blue-500 hover:underline">Already have an account? Sign in</button>
              )}
            </div>
          </>
      </div>
    </DialogContent>
  )
}
