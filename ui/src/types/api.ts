export type Channel = 'polling' | 'webhook' | 'excel'
export type ResultType = 'accepted' | 'duplicate' | 'stale' | 'conflict' | 'rejected' | 'failed'

export interface Pagination {
  page: number
  page_size: number
  total: number
  total_pages: number
}

export interface Paged<T> {
  items: T[]
  pagination: Pagination
}

export interface Product {
  product_id: string
  sku: string
  name: string
  description: string
  price: string
  stock_quantity: number
  status: string
  version: number
  updated_at: string
  ingested_at: string
  last_channel: Channel | string
}

export interface ChangeRecord {
  id: string
  change_key: string
  product_id: string
  product_name: string
  sku: string
  version: number
  content_hash: string
  channel: Channel
  event_id: string
  source_updated_at: string
  received_at: string
}

export interface IngestionEvent {
  id: number
  channel: Channel
  result: ResultType
  product_id: string
  version: number
  change_key: string
  message: string
  created_at: string
}

export interface Summary {
  products_total: number
  changes_total: number
  accepted_total: number
  duplicate_blocked: number
  event_counts: Record<string, number>
  changes_by_channel: Record<string, number>
  recent_changes: ChangeRecord[]
  recent_events: IngestionEvent[]
}

export interface ProcessResult {
  result: ResultType
  channel: Channel
  product_id: string
  version: number
  change_key: string
  message: string
}

export interface PollingRun {
  id: string
  trigger: 'manual' | 'scheduled' | string
  status: 'success' | 'failed' | 'partial' | string
  started_at: string
  finished_at: string
  pages: number
  fetched: number
  accepted: number
  duplicate: number
  stale: number
  conflict: number
  failed: number
  error_message: string
  watermark: string | null
}

export interface PollingStatus {
  enabled: boolean
  interval_seconds: number
  running: boolean
  state: {
    watermark: string | null
    last_success_at: string | null
    updated_at: string
  }
  last_run: PollingRun | null
  recent_runs: PollingRun[]
}

export interface ExcelRowResult {
  row: number
  product_id: string
  version: number
  result: ResultType
  message: string
}

export interface ExcelImportSummary {
  total_rows: number
  accepted: number
  duplicate: number
  stale: number
  conflict: number
  rejected: number
  failed: number
  rows: ExcelRowResult[]
}

export interface EmulatorProduct {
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

export interface EmulatorList {
  items: EmulatorProduct[]
  pagination: Pagination
}

export interface FaultState {
  mode: 'none' | 'error' | 'slow'
}
