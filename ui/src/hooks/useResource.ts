import { useCallback, useEffect, useRef, useState } from 'react'
import { errorMessage } from '../lib/errors'

interface UseResourceOptions {
  /** Background refresh interval in ms. Silent (no spinner, keeps previous data). */
  pollMs?: number
}

export interface Resource<T> {
  data: T | null
  loading: boolean
  error: string | null
  /** Re-run the fetcher (shows loading state). */
  reload: () => void
  /** Replace local data without refetching (e.g. after a mutation response). */
  mutate: (value: T) => void
}

/**
 * Generic async resource state: loading / error / data, cancellation and
 * optional silent background polling. The fetcher receives an AbortSignal.
 */
export function useResource<T>(
  fetcher: (signal: AbortSignal) => Promise<T>,
  deps: readonly unknown[],
  options: UseResourceOptions = {},
): Resource<T> {
  const { pollMs } = options
  const [data, setData] = useState<T | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [reloadKey, setReloadKey] = useState(0)
  const [pollKey, setPollKey] = useState(0)

  const fetcherRef = useRef(fetcher)
  fetcherRef.current = fetcher

  // Set to true right before a background poll bump so the effect stays silent.
  const silentRef = useRef(false)
  // Prevent a slow request from being aborted and restarted by every poll tick.
  const inFlightRef = useRef(false)

  useEffect(() => {
    const silent = silentRef.current
    silentRef.current = false
    const controller = new AbortController()
    inFlightRef.current = true

    if (!silent) setLoading(true)

    fetcherRef.current(controller.signal)
      .then((result) => {
        if (controller.signal.aborted) return
        setData(result)
        setError(null)
      })
      .catch((err) => {
        if (controller.signal.aborted) return
        if (!silent) setError(errorMessage(err))
      })
      .finally(() => {
        if (controller.signal.aborted) return
        inFlightRef.current = false
        setLoading(false)
      })

    return () => controller.abort()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, reloadKey, pollKey])

  useEffect(() => {
    if (!pollMs) return
    const timer = window.setInterval(() => {
      if (document.visibilityState !== 'visible' || inFlightRef.current) return
      silentRef.current = true
      setPollKey((key) => key + 1)
    }, pollMs)
    return () => window.clearInterval(timer)
  }, [pollMs])

  const reload = useCallback(() => setReloadKey((key) => key + 1), [])

  const mutate = useCallback((value: T) => {
    setData(value)
    setError(null)
  }, [])

  return { data, loading, error, reload, mutate }
}
