import { AlertTriangle, CheckCircle2, Clock, Loader2, RefreshCw, Server, Sparkles } from 'lucide-react'
import { StatusBadge } from '../../../components/Badges'
import { ErrorBanner, Spinner } from '../../../components/Common'
import { formatDateTime, formatPrice } from '../../../lib/format'
import { FAULT_OPTIONS } from '../utils'
import type { EmulatorController } from '../hooks/useEmulator'

export function EmulatorPanel({ emulator }: { emulator: EmulatorController }) {
  const { products, faultMode, loading, error, busy, updatingId, selectedId, createProduct, randomUpdate, setFault, reload } =
    emulator

  return (
    <section className="card emulator-card">
      <div className="card-header wrap">
        <div className="title-with-icon">
          <div className="section-icon violet">
            <Server size={18} />
          </div>
          <div>
            <h3>Inventory Emulator</h3>
            <p className="card-subtitle">
              Dịch vụ Vietful giả lập (in-memory + Faker). Tạo/cập nhật sản phẩm ở đây rồi đồng bộ sang CDMS bằng
              polling, webhook hoặc Excel.
            </p>
          </div>
        </div>
        <div className="toolbar">
          <div className="fault-switch" role="group" aria-label="Chế độ lỗi emulator">
            {FAULT_OPTIONS.map((option) => (
              <button
                key={option.value}
                type="button"
                title={option.hint}
                aria-pressed={faultMode === option.value}
                className={`${faultMode === option.value ? 'active' : ''} fault-${option.value}`}
                onClick={() => void setFault(option.value)}
              >
                {option.value === 'none' && <CheckCircle2 size={14} />}
                {option.value === 'error' && <AlertTriangle size={14} />}
                {option.value === 'slow' && <Clock size={14} />}
                {option.label}
              </button>
            ))}
          </div>
          <button
            type="button"
            className="btn btn-primary"
            onClick={() => void createProduct()}
            disabled={busy || loading}
          >
            {busy ? <Loader2 size={16} className="spin" /> : <Sparkles size={16} />}
            Tạo sản phẩm mới
          </button>
        </div>
      </div>

      {faultMode !== 'none' && (
        <div className="callout warning compact">
          <AlertTriangle size={16} />
          <span>
            Emulator đang ở chế độ <strong>{FAULT_OPTIONS.find((option) => option.value === faultMode)?.label}</strong>.
            Các API sản phẩm sẽ {faultMode === 'error' ? 'trả lỗi 503' : 'phản hồi chậm 4 giây (vượt timeout 2 giây)'}.
            Hãy thử chạy polling để xem failure handling, sau đó chuyển về “Bình thường” và chạy lại.
          </span>
        </div>
      )}

      {error && <ErrorBanner message={error} onRetry={reload} />}

      {loading ? (
        <Spinner label="Đang tải dữ liệu Inventory Emulator…" />
      ) : products.length === 0 ? (
        <div className="empty-state">
          <strong>Emulator chưa có sản phẩm</strong>
          <span>Bấm “Tạo sản phẩm mới” để sinh dữ liệu Faker.</span>
        </div>
      ) : (
        <div className="table-wrap emulator-table">
          <table>
            <thead>
              <tr>
                <th>Sản phẩm</th>
                <th>SKU</th>
                <th className="align-right">Giá</th>
                <th className="align-right">Tồn kho</th>
                <th>Trạng thái</th>
                <th>Version</th>
                <th>Cập nhật</th>
                <th className="align-right">Thao tác</th>
              </tr>
            </thead>
            <tbody>
              {products.map((product) => (
                <tr key={product.product_id} className={selectedId === product.product_id ? 'row-selected' : ''}>
                  <td>
                    <div className="cell-main">{product.product_id}</div>
                    <div className="cell-sub cell-name" title={product.name}>
                      {product.name}
                    </div>
                  </td>
                  <td className="mono">{product.sku}</td>
                  <td className="align-right nowrap">{formatPrice(product.price)}</td>
                  <td className="align-right">{product.stock_quantity}</td>
                  <td>
                    <StatusBadge status={product.status} />
                  </td>
                  <td>
                    <span className="version-pill">v{product.version}</span>
                  </td>
                  <td className="nowrap muted">{formatDateTime(product.updated_at)}</td>
                  <td className="align-right">
                    <button
                      type="button"
                      className="btn btn-secondary btn-sm"
                      onClick={() => void randomUpdate(product.product_id)}
                      disabled={updatingId !== null || busy}
                    >
                      {updatingId === product.product_id ? (
                        <Loader2 size={14} className="spin" />
                      ) : (
                        <RefreshCw size={14} />
                      )}
                      Cập nhật
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
