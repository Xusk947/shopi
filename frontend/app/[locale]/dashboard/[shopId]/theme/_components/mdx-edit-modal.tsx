'use client'

import React, { useState, useEffect, useCallback, useRef } from 'react'
import dynamic from 'next/dynamic'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { X, Save, FileCode2, Loader2 } from 'lucide-react'
import { javascript } from '@codemirror/lang-javascript'
import { oneDark } from '@codemirror/theme-one-dark'
import { cn } from '@/lib/utils'

// Dynamic import to avoid SSR issues with CodeMirror
const CodeMirror = dynamic(
  () => import('@uiw/react-codemirror').then(m => m.default),
  {
    ssr: false,
    loading: () => (
      <div className="flex-1 bg-[#282c34] animate-pulse" />
    )
  }
)

/**
 * Removes `//` inline comments from each line unless the `//` appears
 * inside a string literal (single, double, or template quotes).
 * MDX forbids `//` comments inside JSX tags; this auto-strips them on save.
 */
function stripLineComments (mdx: string): string {
  return mdx
    .split('\n')
    .map(line => {
      let inSingle = false
      let inDouble = false
      let inTemplate = false
      for (let i = 0; i < line.length - 1; i++) {
        const ch = line[i]
        const prev = i > 0 ? line[i - 1] : ''
        if (ch === "'" && !inDouble && !inTemplate && prev !== '\\') {
          inSingle = !inSingle
        } else if (ch === '"' && !inSingle && !inTemplate && prev !== '\\') {
          inDouble = !inDouble
        } else if (ch === '`' && !inSingle && !inDouble && prev !== '\\') {
          inTemplate = !inTemplate
        } else if (ch === '/' && line[i + 1] === '/' && !inSingle && !inDouble && !inTemplate) {
          return line.slice(0, i).trimEnd()
        }
      }
      return line
    })
    .join('\n')
}

type Props = {
  open: boolean
  title: string
  initialBody: string
  onSave: (mdxBody: string) => Promise<void>
  onClose: () => void
}

export function MdxEditModal ({ open, title, initialBody, onSave, onClose }: Props) {
  const [body, setBody] = useState(initialBody)
  const [saving, setSaving] = useState(false)
  const [isDirty, setIsDirty] = useState(false)
  const initialRef = useRef(initialBody)

  useEffect(() => {
    if (open) {
      setBody(initialBody)
      initialRef.current = initialBody
      setIsDirty(false)
    }
  }, [open, initialBody])

  const handleChange = useCallback((value: string) => {
    setBody(value)
    setIsDirty(value !== initialRef.current)
  }, [])

  const handleSave = async () => {
    setSaving(true)
    try {
      await onSave(stripLineComments(body))
      setIsDirty(false)
    } finally {
      setSaving(false)
    }
  }

  const lineCount = body.split('\n').length

  return (
    <Dialog open={open} onOpenChange={v => !v && onClose()}>
      <DialogContent
        className={cn(
          'p-0 gap-0 overflow-hidden flex flex-col',
          'w-[96vw] sm:w-[96vw] max-w-none sm:max-w-none h-[92vh] max-h-[92vh]',
          'border border-[#181a1f] shadow-2xl'
        )}
        showCloseButton={false}
      >
        {/* ── Title bar ── */}
        <div className="flex items-center gap-2 px-3 py-2 bg-[#21252b] border-b border-[#181a1f] shrink-0">
          <FileCode2 className="size-4 text-[#61afef] shrink-0" />
          <DialogTitle className="flex-1 text-xs font-mono text-[#abb2bf] truncate leading-none">
            {title}
          </DialogTitle>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-0.5 text-[#5c6370] hover:text-[#abb2bf] hover:bg-[#2c313c] transition-colors"
            aria-label="Close editor"
          >
            <X className="size-3.5" />
          </button>
        </div>

        {/* ── Editor ── */}
        <div className="flex-1 min-h-0 overflow-hidden">
          <CodeMirror
            value={body}
            onChange={handleChange}
            theme={oneDark}
            extensions={[javascript({ jsx: true, typescript: false })]}
            className="h-full text-sm"
            height="100%"
            basicSetup={{
              lineNumbers: true,
              highlightActiveLineGutter: true,
              highlightSpecialChars: true,
              history: true,
              foldGutter: true,
              drawSelection: true,
              dropCursor: true,
              allowMultipleSelections: true,
              indentOnInput: true,
              syntaxHighlighting: true,
              bracketMatching: true,
              closeBrackets: true,
              autocompletion: true,
              rectangularSelection: true,
              crosshairCursor: true,
              highlightActiveLine: true,
              highlightSelectionMatches: true,
              closeBracketsKeymap: true,
              defaultKeymap: true,
              searchKeymap: true,
              historyKeymap: true,
              foldKeymap: true,
              completionKeymap: true,
              lintKeymap: true,
              tabSize: 2,
            }}
          />
        </div>

        {/* ── Status bar ── */}
        <div className="flex items-center justify-between px-3 py-1.5 bg-[#21252b] border-t border-[#181a1f] shrink-0 gap-3">
          <span className="text-[10px] text-[#5c6370] font-mono">
            {lineCount} {lineCount === 1 ? 'line' : 'lines'}
            {isDirty && (
              <span className="ml-2 text-[#e5c07b]">● Unsaved changes</span>
            )}
          </span>
          <div className="flex items-center gap-2">
            <Button
              variant="ghost"
              size="sm"
              onClick={onClose}
              disabled={saving}
              className="h-7 px-3 text-xs text-[#abb2bf] hover:text-white hover:bg-[#2c313c]"
            >
              Cancel
            </Button>
            <Button
              size="sm"
              onClick={handleSave}
              disabled={saving || !isDirty}
              className="h-7 px-3 text-xs gap-1.5"
            >
              {saving
                ? <><Loader2 className="size-3 animate-spin" />Saving…</>
                : <><Save className="size-3" />Save</>
              }
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  )
}
