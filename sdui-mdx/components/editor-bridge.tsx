'use client'

import { useEffect } from 'react'

const OVERLAY_STYLE = `
  position: fixed;
  pointer-events: none;
  border: 2px solid rgba(59, 130, 246, 0.85);
  background: rgba(59, 130, 246, 0.05);
  border-radius: 3px;
  z-index: 999999;
  display: none;
  transition: left 0.08s ease, top 0.08s ease, width 0.08s ease, height 0.08s ease;
  box-shadow: 0 0 0 1px rgba(59, 130, 246, 0.25);
`

const LABEL_STYLE = `
  position: absolute;
  top: -22px;
  left: -2px;
  background: rgb(59, 130, 246);
  color: white;
  font-size: 10px;
  font-family: ui-monospace, monospace;
  padding: 2px 5px;
  border-radius: 2px;
  white-space: nowrap;
  line-height: 16px;
`

/**
 * Computes the visible bounding rect (viewport-relative) of an element.
 * For display:contents wrappers that have no box of their own,
 * returns the union of all descendant rects.
 */
function getEffectiveBoundingRect (el: Element): DOMRect | null {
  const rect = el.getBoundingClientRect()
  // Element has a real layout box — use it directly (already viewport-relative)
  if (rect.width > 0 || rect.height > 0) return rect

  // display: contents — compute union of all descendant rects (also viewport-relative)
  let minX = Infinity
  let minY = Infinity
  let maxX = -Infinity
  let maxY = -Infinity

  const children = el.querySelectorAll('*')
  for (const child of children) {
    const r = child.getBoundingClientRect()
    if (r.width === 0 && r.height === 0) continue
    minX = Math.min(minX, r.left)
    minY = Math.min(minY, r.top)
    maxX = Math.max(maxX, r.right)
    maxY = Math.max(maxY, r.bottom)
  }

  if (minX === Infinity) return null
  // Do NOT add scrollX/Y — getBoundingClientRect() is already viewport-relative
  return new DOMRect(minX, minY, maxX - minX, maxY - minY)
}

/**
 * Injected into the storefront when ?theme_editor=1.
 * Adds a blue overlay on hover and sends postMessage to parent window on hover/click.
 * Works across origins via postMessage.
 */
export function EditorBridge () {
  useEffect(() => {
    // Create overlay element
    const overlay = document.createElement('div')
    overlay.setAttribute('style', OVERLAY_STYLE)

    const label = document.createElement('div')
    label.setAttribute('style', LABEL_STYLE)
    overlay.appendChild(label)
    document.body.appendChild(overlay)

    let currentEl: Element | null = null

    const showOverlay = (el: Element) => {
      const key = el.getAttribute('data-theme-editor-key') ?? ''
      const rect = getEffectiveBoundingRect(el)
      if (!rect) {
        overlay.style.display = 'none'
        return
      }
      label.textContent = key
      // overlay is position:fixed → coordinates must be viewport-relative.
      // getBoundingClientRect() already returns viewport-relative values, so no scrollY offset.
      overlay.style.left = `${rect.left - 2}px`
      overlay.style.top = `${rect.top - 2}px`
      overlay.style.width = `${rect.width + 4}px`
      overlay.style.height = `${rect.height + 4}px`
      overlay.style.display = 'block'
    }

    const handleMouseOver = (e: MouseEvent) => {
      const el = (e.target as Element).closest('[data-theme-editor-key]')
      if (!el) {
        overlay.style.display = 'none'
        currentEl = null
        return
      }
      if (el === currentEl) return
      currentEl = el
      showOverlay(el)
      const key = el.getAttribute('data-theme-editor-key') ?? ''
      window.parent.postMessage({ type: 'theme-editor-hover', key }, '*')
    }

    const handleMouseLeave = () => {
      overlay.style.display = 'none'
      currentEl = null
    }

    const handleClick = (e: MouseEvent) => {
      const el = (e.target as Element).closest('[data-theme-editor-key]')
      if (!el) return
      e.stopPropagation()
      const key = el.getAttribute('data-theme-editor-key') ?? ''
      window.parent.postMessage({ type: 'theme-editor-click', key }, '*')
    }

    const handleScroll = () => {
      if (currentEl) showOverlay(currentEl)
    }

    document.addEventListener('mouseover', handleMouseOver, true)
    document.addEventListener('mouseleave', handleMouseLeave)
    document.addEventListener('click', handleClick, true)
    window.addEventListener('scroll', handleScroll, { passive: true })

    return () => {
      document.removeEventListener('mouseover', handleMouseOver, true)
      document.removeEventListener('mouseleave', handleMouseLeave)
      document.removeEventListener('click', handleClick, true)
      window.removeEventListener('scroll', handleScroll)
      overlay.remove()
    }
  }, [])

  return null
}
