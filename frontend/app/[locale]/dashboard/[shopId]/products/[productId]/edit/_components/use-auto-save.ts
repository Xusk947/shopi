import { useEffect, useRef, useState, useCallback } from "react"

interface UseAutoSaveOptions<T> {
  data: T
  onSave: (data: T) => Promise<void>
  delay?: number
  enabled?: boolean
}

export function useAutoSave<T>({ data, onSave, delay = 1000, enabled = true }: UseAutoSaveOptions<T>) {
  const [status, setStatus] = useState<"idle" | "saving" | "saved" | "error">("idle")
  const timeoutRef = useRef<NodeJS.Timeout | undefined>(undefined)
  const previousDataRef = useRef<T | undefined>(undefined)
  const isSavingRef = useRef(false)
  const isInitialMount = useRef(true)

  const save = useCallback(async () => {
    if (!enabled || isSavingRef.current) return

    isSavingRef.current = true
    setStatus("saving")

    try {
      await onSave(data)
      setStatus("saved")
      previousDataRef.current = data

      setTimeout(() => {
        setStatus("idle")
      }, 2000)
    } catch (error) {
      console.error("Auto-save failed:", error)
      setStatus("error")

      setTimeout(() => {
        setStatus("idle")
      }, 3000)
    } finally {
      isSavingRef.current = false
    }
  }, [data, onSave, enabled])

  useEffect(() => {
    if (!enabled) {
      isInitialMount.current = true
      previousDataRef.current = data
      return
    }

    // Skip auto-save on initial mount or when just enabled
    if (isInitialMount.current) {
      isInitialMount.current = false
      previousDataRef.current = data
      return
    }

    const currentDataStr = JSON.stringify(data)
    const previousDataStr = JSON.stringify(previousDataRef.current)
    const dataChanged = currentDataStr !== previousDataStr

    if (dataChanged && status !== "saving") {
      if (timeoutRef.current) {
        clearTimeout(timeoutRef.current)
      }

      timeoutRef.current = setTimeout(() => {
        save()
      }, delay)
    }

    return () => {
      if (timeoutRef.current) {
        clearTimeout(timeoutRef.current)
      }
    }
  }, [data, delay, save, status, enabled])

  return { status, save }
}
