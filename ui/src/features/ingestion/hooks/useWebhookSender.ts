import { useCallback, useEffect, useRef, useState } from 'react'
import { ApiError } from '../../../lib/api/client'
import { sendWebhook } from '../../../lib/api/cdms'
import { errorMessage } from '../../../lib/errors'
import { useToast } from '../../../providers/ToastProvider'
import type { EmulatorProduct, ProcessResult } from '../../../types/api'
import { buildPayload, formFromProduct, type ConcurrencySummary, type WebhookForm } from '../utils'

interface Params {
  product: EmulatorProduct | null
  /** Bump/update the product in the emulator; returns the updated product or null on failure. */
  refreshProduct: (productId: string) => Promise<EmulatorProduct | null>
}

export type WebhookController = ReturnType<typeof useWebhookSender>

export function useWebhookSender({ product, refreshProduct }: Params) {
  const { notify } = useToast()
  const [form, setForm] = useState<WebhookForm | null>(null)
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState<ProcessResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [concurrencyBusy, setConcurrencyBusy] = useState(false)
  const [concurrencyResult, setConcurrencyResult] = useState<ConcurrencySummary | null>(null)

  // Reset the form only when the selected product *or its version* changes,
  // so editing fields isn't overwritten by background product list updates.
  const productKey = product ? `${product.product_id}:${product.version}` : ''
  const lastKeyRef = useRef('')

  useEffect(() => {
    if (!product) {
      lastKeyRef.current = ''
      setForm(null)
      return
    }
    if (lastKeyRef.current === productKey) return
    lastKeyRef.current = productKey
    setForm(formFromProduct(product))
    setError(null)
  }, [product, productKey])

  const updateField = useCallback((field: keyof WebhookForm, value: string) => {
    setForm((current) => (current ? { ...current, [field]: value } : current))
  }, [])

  const send = useCallback(async () => {
    if (!form) return
    setBusy(true)
    setError(null)
    setConcurrencyResult(null)
    try {
      const payload = buildPayload(form, product)
      const next = await sendWebhook(payload)
      setResult(next)
      const kind = next.result === 'accepted' ? 'success' : 'info'
      notify(kind, `Webhook ${next.change_key}: ${next.message}`)
    } catch (err) {
      const message = errorMessage(err)
      setError(message)
      notify('error', message)
    } finally {
      setBusy(false)
    }
  }, [form, product, notify])

  const runConcurrencyDemo = useCallback(async () => {
    const productId = product?.product_id
    if (!productId) {
      notify('error', 'Hãy chọn một sản phẩm trong Inventory Emulator')
      return
    }
    setConcurrencyBusy(true)
    setError(null)
    setConcurrencyResult(null)
    setResult(null)
    try {
      // Create a brand-new version in the emulator, then send the exact same
      // change through 10 parallel webhook requests.
      const updated = await refreshProduct(productId)
      if (!updated) return

      const baseForm = formFromProduct(updated)
      const batchId = Date.now()

      const settled = await Promise.allSettled(
        Array.from({ length: 10 }, (_, index) => {
          const payload = buildPayload(
            { ...baseForm, event_id: `evt-concurrent-${batchId}-${index + 1}` },
            updated,
          )
          return sendWebhook(payload)
        }),
      )

      const counts: Record<string, number> = { accepted: 0, duplicate: 0, stale: 0, conflict: 0, failed: 0 }
      const results: ProcessResult[] = []
      const errors: string[] = []
      for (const item of settled) {
        if (item.status === 'fulfilled') {
          counts[item.value.result] = (counts[item.value.result] ?? 0) + 1
          results.push(item.value)
        } else {
          const reason = item.reason
          if (reason instanceof ApiError && reason.status === 409) {
            counts.conflict += 1
            errors.push('409 conflict')
          } else {
            counts.failed += 1
            errors.push(errorMessage(reason))
          }
        }
      }

      setConcurrencyResult({ total: settled.length, counts, results, errors })
      const summary = `${counts.accepted} accepted · ${counts.duplicate} duplicate${
        counts.failed ? ` · ${counts.failed} failed` : ''
      }`
      notify(counts.accepted === 1 && counts.failed === 0 ? 'success' : 'info', `10 request đồng thời: ${summary}`)
    } catch (err) {
      const message = errorMessage(err)
      setError(message)
      notify('error', message)
    } finally {
      setConcurrencyBusy(false)
    }
  }, [product, refreshProduct, notify])

  return {
    form,
    busy,
    result,
    error,
    concurrencyBusy,
    concurrencyResult,
    updateField,
    send,
    runConcurrencyDemo,
  }
}
