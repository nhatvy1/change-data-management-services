import type {
  ChangeRecord,
  ExcelImportSummary,
  IngestionEvent,
  Paged,
  PollingRun,
  PollingStatus,
  ProcessResult,
  Product,
  Summary,
} from '../../types/api'
import { query, request } from './client'

const API = '/api/v1'

export interface ProductsQuery {
  page?: number
  page_size?: number
  search?: string
}

export interface ChangesQuery {
  page?: number
  page_size?: number
  channel?: string
}

export interface EventsQuery {
  page?: number
  page_size?: number
  channel?: string
  result?: string
}

export interface WebhookPayload {
  event_id?: string
  product: {
    product_id: string
    sku: string
    name: string
    description: string
    price: number
    stock_quantity: number
    status: string
    version: number
    updated_at: string
  }
}

export const getSummary = (signal?: AbortSignal) =>
  request<Summary>(`${API}/dashboard/summary`, { signal })

export const getProducts = (params: ProductsQuery = {}, signal?: AbortSignal) =>
  request<Paged<Product>>(`${API}/products${query({ ...params })}`, { signal })

export const getChanges = (params: ChangesQuery = {}, signal?: AbortSignal) =>
  request<Paged<ChangeRecord>>(`${API}/changes${query({ ...params })}`, { signal })

export const getEvents = (params: EventsQuery = {}, signal?: AbortSignal) =>
  request<Paged<IngestionEvent>>(`${API}/ingestion-events${query({ ...params })}`, { signal })

export const getPollingStatus = (signal?: AbortSignal) =>
  request<PollingStatus>(`${API}/polling/status`, { signal })

export const updatePollingConfig = (body: { enabled?: boolean; interval_seconds?: number }) =>
  request<PollingStatus>(`${API}/polling/config`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })

export const runPollingNow = () => request<PollingRun>(`${API}/polling/run`, { method: 'POST' })

export const sendWebhook = (payload: WebhookPayload) =>
  request<ProcessResult>(`${API}/webhooks/inventory`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })

export const uploadExcel = (file: File): Promise<ExcelImportSummary> => {
  const form = new FormData()
  form.append('file', file)
  return request<ExcelImportSummary>(`${API}/ingest/excel`, {
    method: 'POST',
    body: form,
  })
}

export const templateUrl = `${API}/ingest/excel/template`
