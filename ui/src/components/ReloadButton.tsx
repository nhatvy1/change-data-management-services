import { RefreshCw } from 'lucide-react'

export function ReloadButton({
  loading,
  onClick,
  label = 'Tải lại',
}: {
  loading: boolean
  onClick: () => void
  label?: string
}) {
  return (
    <button
      type="button"
      className="btn btn-secondary btn-icon"
      onClick={onClick}
      disabled={loading}
      aria-label={label}
      title={label}
    >
      <RefreshCw size={16} className={loading ? 'spin' : ''} />
    </button>
  )
}
