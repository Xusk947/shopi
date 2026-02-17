'use client'

import React, { useState, useEffect } from 'react'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'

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

  useEffect(() => {
    if (open) setBody(initialBody)
  }, [open, initialBody])

  const handleSave = async () => {
    setSaving(true)
    try {
      await onSave(body)
      onClose()
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={open => !open && onClose()}>
      <DialogContent className="sm:max-w-2xl max-h-[90vh] flex flex-col">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
        </DialogHeader>
        <div className="flex-1 min-h-0 flex flex-col gap-2">
          <Textarea
            value={body}
            onChange={e => setBody(e.target.value)}
            className="min-h-[300px] font-mono text-xs resize-y"
            placeholder="MDX content..."
            spellCheck={false}
          />
        </div>
        <DialogFooter showCloseButton={false}>
          <Button variant="outline" onClick={onClose} disabled={saving}>
            Cancel
          </Button>
          <Button onClick={handleSave} disabled={saving}>
            {saving ? 'Saving…' : 'Save'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
