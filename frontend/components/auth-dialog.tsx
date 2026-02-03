"use client"

import { useState } from "react"
import { DialogContent } from "@/components/ui/dialog"
import { AuthForm } from "./auth-form"

export function AuthDialog({ type = "login", locale }: { type?: "login" | "register", locale: string }) {
  const [open, setOpen] = useState(false)

  return (
    <DialogContent className="sm:max-w-[425px]">
      <AuthForm type={type} locale={locale} onSuccess={() => setOpen(false)} />
    </DialogContent>
  )
}
