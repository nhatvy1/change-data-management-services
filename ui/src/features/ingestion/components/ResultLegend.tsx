import { ResultBadge } from '../../../components/Badges'
import { shortHash } from '../../../lib/format'
import { RESULTS } from '../../../constants'
import type { PollingRun } from '../../../types/api'

const LEGEND_TEXT: Record<string, string> = {
  accepted: 'Version mới hơn (hoặc sản phẩm mới) — ghi DB trong transaction.',
  duplicate: 'Cùng (product_id, version) và cùng content hash — bỏ qua, không ghi thêm.',
  stale: 'Version cũ hơn bản đang lưu — bỏ qua để dữ liệu cũ không ghi đè.',
  conflict: 'Cùng change key nhưng nội dung khác — từ chối (HTTP 409) và ghi log.',
  rejected: 'Payload/file sai validate — không vào pipeline, ghi log để quan sát.',
}

export function ResultLegend({ lastRun }: { lastRun: PollingRun | null }) {
  return (
    <section className="card legend-card">
      <div className="legend-title">Cách CDMS phân loại một thay đổi</div>
      <div className="legend-grid">
        {RESULTS.map((item) => (
          <div key={item} className="legend-item">
            <ResultBadge result={item} />
            <span>{LEGEND_TEXT[item]}</span>
          </div>
        ))}
      </div>
      <div className="legend-foot muted">
        <span>
          Hash rút gọn dùng cho content hash: <code>sha256</code>
        </span>
        <span>
          Change key: <code>product_id:version</code>
        </span>
        <span>Idempotency được bảo vệ bởi transaction + advisory lock + unique constraint.</span>
        {lastRun && (
          <span>
            Lần polling cuối: <code>{lastRun.id ? shortHash(lastRun.id) : '—'}</code>
          </span>
        )}
      </div>
    </section>
  )
}
