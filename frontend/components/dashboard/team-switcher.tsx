"use client"

import * as React from "react"
import { ChevronsUpDown, Plus, Check } from "lucide-react"
import { useRouter } from "next/navigation"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
    Command,
    CommandEmpty,
    CommandGroup,
    CommandInput,
    CommandItem,
    CommandList,
    CommandSeparator,
} from "@/components/ui/command"
import {
    Popover,
    PopoverContent,
    PopoverTrigger,
} from "@/components/ui/popover"
import { Skeleton } from "@/components/ui/skeleton"
import type { shops } from "@/lib/client"

type Shop = shops.Shop

interface TeamSwitcherProps {
    activeShop: Shop | null
    allShops: Shop[]
    isLoading?: boolean
    locale: string
    onCreateClick: () => void
}

export function TeamSwitcher({
    activeShop,
    allShops,
    isLoading,
    locale,
    onCreateClick,
}: TeamSwitcherProps) {
    const router = useRouter()
    const [open, setOpen] = React.useState(false)

    if (isLoading) {
        return (
            <div className="w-full h-12 flex items-center justify-between px-2">
                <div className="flex items-center gap-2 overflow-hidden">
                    <Skeleton className="h-6 w-6 rounded-full shrink-0" />
                    <Skeleton className="h-4 w-20 rounded-sm shrink-0" />
                    <Skeleton className="h-4 w-12 rounded-full shrink-0 opacity-50" />
                </div>
                <Skeleton className="h-4 w-4 shrink-0 opacity-50 ml-2" />
            </div>
        )
    }

    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger asChild>
                <Button
                    variant="ghost"
                    role="combobox"
                    aria-expanded={open}
                    className="w-full justify-between h-12 px-2 hover:bg-muted/40"
                >
                    <div className="flex items-center gap-2 text-left min-w-0">
                        <div className="h-5 w-5 rounded-full bg-gradient-to-br from-primary to-primary/60 flex items-center justify-center text-[10px] font-bold text-primary-foreground shrink-0 shadow-sm">
                            {activeShop?.name.charAt(0).toUpperCase()}
                        </div>
                        <span className="font-medium text-sm truncate">
                            {activeShop?.name}
                        </span>
                        <span className="px-1.5 py-0.5 rounded-full bg-muted text-[10px] font-medium text-muted-foreground shrink-0 border border-border/50">
                            Hobby
                        </span>
                    </div>
                    <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                </Button>
            </PopoverTrigger>
            <PopoverContent className="w-[200px] p-0" align="start">
                <Command>
                    <CommandInput placeholder="Search shop..." />
                    <CommandList>
                        <CommandEmpty>No shop found.</CommandEmpty>
                        <CommandGroup heading="Stores">
                            {allShops.map((shop) => (
                                <CommandItem
                                    key={shop.id}
                                    onSelect={() => {
                                        setOpen(false)
                                        router.push(`/${locale}/dashboard/${shop.id}`)
                                    }}
                                    className="text-sm"
                                >
                                    <div className="mr-2 h-4 w-4 flex items-center justify-center rounded-sm border border-primary/20 bg-primary/10 text-xs font-medium text-primary">
                                        {shop.name.charAt(0).toUpperCase()}
                                    </div>
                                    {shop.name}
                                    <Check
                                        className={cn(
                                            "ml-auto h-4 w-4",
                                            activeShop?.id === shop.id ? "opacity-100" : "opacity-0"
                                        )}
                                    />
                                </CommandItem>
                            ))}
                        </CommandGroup>
                        <CommandSeparator />
                        <CommandGroup>
                            <CommandItem
                                onSelect={() => {
                                    setOpen(false)
                                    onCreateClick()
                                }}
                            >
                                <Plus className="mr-2 h-4 w-4" />
                                Create Store
                            </CommandItem>
                        </CommandGroup>
                    </CommandList>
                </Command>
            </PopoverContent>
        </Popover>
    )
}
