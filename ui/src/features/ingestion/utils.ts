import type { EmulatorProduct, FaultState, PollingRun, ProcessResult } from '../../types/api'
import type { ToastKind } from '../../types/ui'
import type { WebhookPayload } from '../../lib/api/cdms'

export interface WebhookForm {
  event_id: string
  product_id: string
  version: string
  price: string
  stock_quantity: string
  updated_at: string
  status: string
}

export interface ConcurrencySummary {
  total: number
  counts: Record<string, number>
  results: ProcessResult[]
  errors: string[]
}

export const FAULT_OPTIONS: { value: FaultState['mode']; label: string; hint: string }[] = [
  { value: 'none', label: 'Bình thường', hint: 'Emulator trả dữ liệu bình thường' },
  { value: 'error', label: 'Lỗi 503', hint: 'Mọi API sản phẩm trả 503 để test retry/failure' },
  { value: 'slow', label: 'Chậm 4 giây', hint: 'Vượt timeout 2 giây của CDMS để test timeout' },
]

export function sortEmulatorItems(items: EmulatorProduct[]): EmulatorProduct[] {
  return [...items].sort((a, b) => {
    const diff = new Date(b.updated_at).getTime() - new Date(a.updated_at).getTime()
    return diff !== 0 ? diff : a.product_id.localeCompare(b.product_id)
  })
}

export function formFromProduct(product: EmulatorProduct, eventId?: string): WebhookForm {
  return {
    event_id: eventId ?? `evt-${Date.now()}`,
    product_id: product.product_id,
    version: String(product.version),
    price: String(product.price),
    stock_quantity: String(product.stock_quantity),
    updated_at: product.updated_at,
    status: product.status,
  }
}

export function buildPayload(form: WebhookForm, product: EmulatorProduct | null): WebhookPayload {
  if (!product) throw new Error('Hãy chọn một sản phẩm từ Inventory Emulator')
  const version = Number.parseInt(form.version, 10)
  const stock = Number.parseInt(form.stock_quantity, 10)
  const price = Number(form.price)
  if (!Number.isInteger(version) || version < 1) throw new Error('Version phải là số nguyên >= 1')
  if (!Number.isInteger(stock) || stock < 0) throw new Error('Tồn kho phải là số nguyên >= 0')
  if (!Number.isFinite(price) || price < 0) throw new Error('Giá phải là số không âm')
  if (!form.updated_at.trim()) throw new Error('updated_at là bắt buộc')
  return {
    event_id: form.event_id.trim(),
    product: {
      product_id: product.product_id,
      sku: product.sku,
      name: product.name,
      description: product.description,
      price,
      stock_quantity: stock,
      status: form.status,
      version,
      updated_at: form.updated_at.trim(),
    },
  }
}

export function summarizeRunToast(run: PollingRun): { kind: ToastKind; message: string } {
  if (run.status === 'failed') {
    return { kind: 'error', message: `Polling thất bại: ${run.error_message || 'không rõ nguyên nhân'}` }
  }
  const parts = [`nhận ${run.accepted}`, `trùng ${run.duplicate}`, `cũ ${run.stale}`]
  if (run.failed > 0) parts.push(`lỗi ${run.failed}`)
  return { kind: run.status === 'partial' ? 'info' : 'success', message: `Polling ${run.status}: ${parts.join(' · ')}` }
}
