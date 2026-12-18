import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  createEmulatorProduct,
  getEmulatorProducts,
  getFaultMode,
  randomUpdateEmulatorProduct,
  setFaultMode as apiSetFaultMode,
} from '../../../lib/api/emulator'
import { errorMessage } from '../../../lib/errors'
import { useToast } from '../../../providers/ToastProvider'
import type { EmulatorProduct, FaultState } from '../../../types/api'
import { FAULT_OPTIONS, sortEmulatorItems } from '../utils'

export type EmulatorController = ReturnType<typeof useEmulator>

export function useEmulator() {
  const { notify } = useToast()
  const [products, setProducts] = useState<EmulatorProduct[]>([])
  const [faultMode, setFaultModeState] = useState<FaultState['mode']>('none')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [updatingId, setUpdatingId] = useState<string | null>(null)
  const [selectedId, setSelectedId] = useState('')
  const selectedIdRef = useRef('')

  const selectedProduct = useMemo(
    () => products.find((product) => product.product_id === selectedId) ?? null,
    [products, selectedId],
  )

  const select = useCallback((productId: string) => {
    selectedIdRef.current = productId
    setSelectedId(productId)
  }, [])

  const load = useCallback(async (preferredId?: string) => {
    try {
      const [list, fault] = await Promise.all([getEmulatorProducts(), getFaultMode()])
      const sorted = sortEmulatorItems(list.items)
      setProducts(sorted)
      setFaultModeState(fault.mode)
      setError(null)

      const targetId = preferredId || selectedIdRef.current
      const target = sorted.find((item) => item.product_id === targetId) ?? sorted[0]
      if (target) {
        selectedIdRef.current = target.product_id
        setSelectedId(target.product_id)
      } else {
        selectedIdRef.current = ''
        setSelectedId('')
      }
    } catch (err) {
      setError(errorMessage(err))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const reload = useCallback(() => {
    void load()
  }, [load])

  /** Merge a product returned by the emulator into the list (keeps sort order). */
  const applyProduct = useCallback((product: EmulatorProduct) => {
    setProducts((items) =>
      sortEmulatorItems(items.map((item) => (item.product_id === product.product_id ? product : item))),
    )
  }, [])

  const createProduct = useCallback(async () => {
    setBusy(true)
    try {
      const created = await createEmulatorProduct()
      await load(created.product_id)
      notify('success', `Emulator đã tạo ${created.product_id} (v${created.version}). Chạy polling để đồng bộ.`)
      return created
    } catch (err) {
      notify('error', errorMessage(err))
      return null
    } finally {
      setBusy(false)
    }
  }, [load, notify])

  const randomUpdate = useCallback(
    async (productId: string) => {
      setUpdatingId(productId)
      try {
        const updated = await randomUpdateEmulatorProduct(productId)
        applyProduct(updated)
        notify(
          'info',
          `Emulator: ${updated.product_id} đã lên v${updated.version}. Hãy polling hoặc gửi webhook để đồng bộ.`,
        )
        return updated
      } catch (err) {
        notify('error', errorMessage(err))
        return null
      } finally {
        setUpdatingId(null)
      }
    },
    [applyProduct, notify],
  )

  const setFault = useCallback(
    async (mode: FaultState['mode']) => {
      try {
        const result = await apiSetFaultMode(mode)
        setFaultModeState(result.mode)
        const label = FAULT_OPTIONS.find((option) => option.value === result.mode)?.label ?? result.mode
        notify('info', `Inventory Emulator: chế độ lỗi = ${label}`)
      } catch (err) {
        notify('error', errorMessage(err))
      }
    },
    [notify],
  )

  return {
    products,
    faultMode,
    loading,
    error,
    busy,
    updatingId,
    selectedId,
    selectedProduct,
    select,
    reload,
    createProduct,
    randomUpdate,
    setFault,
  }
}
