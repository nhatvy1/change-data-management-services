import { useCallback, useEffect, useRef, useState } from 'react'
import { getPollingStatus, runPollingNow, updatePollingConfig } from '../../../lib/api/cdms'
import { errorMessage } from '../../../lib/errors'
import { useResource } from '../../../hooks/useResource'
import { useRefreshToken } from '../../../providers/RefreshProvider'
import { useToast } from '../../../providers/ToastProvider'
import { summarizeRunToast } from '../utils'

export type PollingController = ReturnType<typeof usePolling>

type BusyAction = 'run' | 'toggle' | 'interval' | null

export function usePolling() {
  const { notify } = useToast()
  const refreshToken = useRefreshToken()

  const { data: status, loading, error, reload, mutate } = useResource(
    (signal) => getPollingStatus(signal),
    [refreshToken],
    { pollMs: 5000 },
  )

  const [intervalInput, setIntervalInput] = useState('')
  const dirtyRef = useRef(false)
  const [busy, setBusy] = useState<BusyAction>(null)

  useEffect(() => {
    if (status && !dirtyRef.current) setIntervalInput(String(status.interval_seconds))
  }, [status])

  const changeInterval = useCallback((value: string) => {
    dirtyRef.current = true
    setIntervalInput(value)
  }, [])

  const runNow = useCallback(async () => {
    setBusy('run')
    try {
      const run = await runPollingNow()
      const toast = summarizeRunToast(run)
      notify(toast.kind, toast.message)
    } catch (err) {
      notify('error', errorMessage(err))
    } finally {
      setBusy(null)
      reload()
    }
  }, [notify, reload])

  const toggle = useCallback(async () => {
    if (!status) return
    setBusy('toggle')
    try {
      const next = await updatePollingConfig({ enabled: !status.enabled })
      mutate(next)
      notify('success', next.enabled ? 'Đã bật scheduled polling' : 'Đã tắt scheduled polling')
    } catch (err) {
      notify('error', errorMessage(err))
    } finally {
      setBusy(null)
    }
  }, [status, mutate, notify])

  const saveInterval = useCallback(async () => {
    const seconds = Number.parseInt(intervalInput, 10)
    if (!Number.isInteger(seconds) || seconds < 5 || seconds > 3600) {
      notify('error', 'Chu kỳ polling phải là số nguyên từ 5 đến 3600 giây')
      return
    }
    setBusy('interval')
    try {
      const next = await updatePollingConfig({ interval_seconds: seconds })
      dirtyRef.current = false
      setIntervalInput(String(next.interval_seconds))
      mutate(next)
      notify('success', `Đã đặt chu kỳ polling ${next.interval_seconds} giây`)
    } catch (err) {
      notify('error', errorMessage(err))
    } finally {
      setBusy(null)
    }
  }, [intervalInput, mutate, notify])

  return {
    status,
    loading,
    error,
    reload,
    intervalInput,
    changeInterval,
    busy,
    runNow,
    toggle,
    saveInterval,
  }
}
