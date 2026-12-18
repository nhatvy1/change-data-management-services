import type { EmulatorList, EmulatorProduct, FaultState } from '../../types/api'
import { emulatorRequest } from './client'

const EMULATOR = '/emulator/api/v1'

export const emulatorExportUrl = `${EMULATOR}/products/export.xlsx`

export const getEmulatorProducts = () =>
  emulatorRequest<EmulatorList>(`${EMULATOR}/products?page=1&page_size=200`)

export const createEmulatorProduct = () =>
  emulatorRequest<EmulatorProduct>(`${EMULATOR}/products`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: '{}',
  })

export const randomUpdateEmulatorProduct = (productId: string) =>
  emulatorRequest<EmulatorProduct>(`${EMULATOR}/products/${encodeURIComponent(productId)}/random-update`, {
    method: 'POST',
  })

export const getFaultMode = () => emulatorRequest<FaultState>(`${EMULATOR}/admin/fault`)

export const setFaultMode = (mode: FaultState['mode']) =>
  emulatorRequest<FaultState>(`${EMULATOR}/admin/fault`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ mode }),
  })
