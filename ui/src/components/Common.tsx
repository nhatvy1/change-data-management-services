import type { ReactNode } from 'react'
import { ChevronLeft, ChevronRight, Inbox, Loader2 } from 'lucide-react'

export function Spinner({ label }: { label?: string }) {
  return (
    <div className="loading-inline">
      <Loader2 size={18} className="spin" />
      {label && <span>{label}</span>}
    </div>
  )
}

export function EmptyState({ title, hint, icon }: { title: string; hint?: string; icon?: ReactNode }) {
  return (
    <div className="empty-state">
      <div className="empty-icon">{icon ?? <Inbox size={22} />}</div>
      <strong>{title}</strong>
      {hint && <span>{hint}</span>}
    </div>
  )
}

export function Pagination({
  page,
  totalPages,
  total,
  onChange,
  disabled = false,
}: {
  page: number
  totalPages: number
  total: number
  onChange: (page: number) => void
  disabled?: boolean
}) {
  if (total === 0) return null
  const safeTotalPages = Math.max(totalPages, 1)
  return (
    <div className="pagination">
      <span>
        Trang <strong>{page}</strong> / {safeTotalPages} · {total.toLocaleString('vi-VN')} bản ghi
      </span>
      <div className="pagination-buttons">
        <button
          type="button"
          className="btn btn-secondary btn-icon"
          onClick={() => onChange(page - 1)}
          disabled={disabled || page <= 1}
          aria-label="Trang trước"
        >
          <ChevronLeft size={16} />
        </button>
        <button
          type="button"
          className="btn btn-secondary btn-icon"
          onClick={() => onChange(page + 1)}
          disabled={disabled || page >= safeTotalPages}
          aria-label="Trang sau"
        >
          <ChevronRight size={16} />
        </button>
      </div>
    </div>
  )
}

export function ErrorBanner({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="error-banner">
      <span>{message}</span>
      {onRetry && (
        <button type="button" className="btn btn-secondary btn-sm" onClick={onRetry}>
          Thử lại
        </button>
      )}
    </div>
  )
}
