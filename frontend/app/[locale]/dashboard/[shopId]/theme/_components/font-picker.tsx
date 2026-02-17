'use client'

import { useState, useEffect, useCallback } from 'react'
import { Command, CommandInput, CommandList, CommandItem, CommandEmpty } from '@/components/ui/command'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Button } from '@/components/ui/button'
import { ChevronsUpDown, Check } from 'lucide-react'
import { cn } from '@/lib/utils'

// ─── Top ~100 most popular Google Fonts ──────────────────────────────────────
export const GOOGLE_FONTS = [
  'Inter', 'Roboto', 'Open Sans', 'Lato', 'Montserrat', 'Poppins', 'Raleway',
  'Oswald', 'Nunito', 'Playfair Display', 'Merriweather', 'Ubuntu', 'PT Sans',
  'Noto Sans', 'Source Sans 3', 'Lora', 'Work Sans', 'Rubik', 'DM Sans',
  'Josefin Sans', 'Barlow', 'Nunito Sans', 'Fira Sans', 'Quicksand', 'Mulish',
  'Heebo', 'Inconsolata', 'Kanit', 'Bitter', 'Titillium Web', 'Cabin',
  'EB Garamond', 'IBM Plex Sans', 'Space Grotesk', 'Exo 2', 'Jost', 'Outfit',
  'Arimo', 'Libre Baskerville', 'PT Serif', 'Anton', 'Bebas Neue', 'DM Serif Display',
  'Crimson Text', 'Spectral', 'Cormorant Garamond', 'Libre Franklin', 'Mukta',
  'Hind', 'Karla', 'Muli', 'Oxygen', 'Source Serif 4', 'Pacifico', 'Dancing Script',
  'Comfortaa', 'Varela Round', 'Zilla Slab', 'Arvo', 'Dosis', 'Yanone Kaffeesatz',
  'Abel', 'Signika', 'Catamaran', 'Noto Serif', 'Neuton', 'Vollkorn', 'Cinzel',
  'Rokkitt', 'Fjord One', 'Aleo', 'Cardo', 'Alegreya', 'Alegreya Sans',
  'Quattrocento', 'Quattrocento Sans', 'Gentium Plus', 'Domine', 'Faustina',
  'Sora', 'Manrope', 'Plus Jakarta Sans', 'Be Vietnam Pro', 'Lexend',
  'Albert Sans', 'Figtree', 'Bricolage Grotesque', 'Fraunces', 'Archivo',
  'Chivo', 'Epilogue', 'Urbanist', 'Familjen Grotesk',
] as const

// ─── Helpers ─────────────────────────────────────────────────────────────────

/** Converts a font name to a Google Fonts v2 CSS URL with common weights. */
export function googleFontCssUrl (fonts: string[]): string {
  const families = fonts
    .filter(Boolean)
    .map(f => `family=${encodeURIComponent(f)}:wght@400;500;600;700`)
    .join('&')
  return `https://fonts.googleapis.com/css2?${families}&display=swap`
}

/** True when the value looks like a known Google Font (used to decide whether to load it). */
export function isGoogleFont (name: string): boolean {
  return GOOGLE_FONTS.includes(name as typeof GOOGLE_FONTS[number])
}

const loadedFonts = new Set<string>()

/** Injects a Google Fonts <link> tag for preview (idempotent). */
function loadFontPreview (fontName: string) {
  if (!fontName || loadedFonts.has(fontName)) return
  loadedFonts.add(fontName)
  const link = document.createElement('link')
  link.rel = 'stylesheet'
  link.href = googleFontCssUrl([fontName])
  document.head.appendChild(link)
}

// ─── Component ────────────────────────────────────────────────────────────────

type Props = {
  value: string
  onSelect: (font: string) => void
  placeholder?: string
}

export function FontPicker ({ value, onSelect, placeholder = 'Select font…' }: Props) {
  const [open, setOpen] = useState(false)
  const [search, setSearch] = useState('')

  // Load current font so the trigger button shows it correctly
  useEffect(() => { if (value) loadFontPreview(value) }, [value])

  const handleOpenChange = useCallback((next: boolean) => {
    setOpen(next)
    if (!next) setSearch('')
  }, [])

  const filtered = search
    ? GOOGLE_FONTS.filter(f => f.toLowerCase().includes(search.toLowerCase()))
    : GOOGLE_FONTS

  return (
    <Popover open={open} onOpenChange={handleOpenChange}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          role="combobox"
          aria-expanded={open}
          className="w-full justify-between h-7 px-2 text-xs font-normal"
        >
          <span
            className="truncate"
            style={{ fontFamily: value ? `'${value}', sans-serif` : undefined }}
          >
            {value || placeholder}
          </span>
          <ChevronsUpDown className="ml-1.5 h-3 w-3 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>

      <PopoverContent
        className="w-56 p-0 shadow-lg"
        side="right"
        align="start"
        sideOffset={6}
      >
        <Command>
          <CommandInput
            placeholder="Search fonts…"
            value={search}
            onValueChange={setSearch}
            className="h-8 text-xs"
          />
          <CommandList className="max-h-[260px]">
            <CommandEmpty className="py-4 text-center text-xs text-muted-foreground">
              No fonts found.
            </CommandEmpty>

            {filtered.map(font => (
              <CommandItem
                key={font}
                value={font}
                onMouseEnter={() => loadFontPreview(font)}
                onSelect={() => {
                  loadFontPreview(font)
                  onSelect(font)
                  handleOpenChange(false)
                }}
                className="text-xs gap-2"
              >
                <Check className={cn('h-3 w-3 shrink-0', value === font ? 'opacity-100' : 'opacity-0')} />
                <span style={{ fontFamily: `'${font}', sans-serif` }}>{font}</span>
              </CommandItem>
            ))}
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>
  )
}
