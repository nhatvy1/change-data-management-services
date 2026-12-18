import { Copy, Layers, Loader2, Send, Webhook } from 'lucide-react'
import { ChannelBadge, ResultBadge } from '../../../components/Badges'
import { ErrorBanner, Spinner } from '../../../components/Common'
import type { EmulatorProduct } from '../../../types/api'
import type { WebhookController } from '../hooks/useWebhookSender'

interface Props {
  webhook: WebhookController
  products: EmulatorProduct[]
  selectedId: string
  selectedProduct: EmulatorProduct | null
  onSelect: (productId: string) => void
  emulatorLoading: boolean
}

export function WebhookPanel({ webhook, products, selectedId, selectedProduct, onSelect, emulatorLoading }: Props) {
  const {
    form,
    busy,
    result,
    error,
    concurrencyBusy,
    concurrencyResult,
    updateField,
    send,
    runConcurrencyDemo,
  } = webhook

  return (
    <section className="card">
      <div className="card-header wrap">
        <div className="title-with-icon">
          <div className="section-icon purple">
            <Webhook size={18} />
          </div>
          <div>
            <h3>Webhook Callback</h3>
            <p className="card-subtitle">
              Gửi payload sản phẩm vào <code>POST /api/v1/webhooks/inventory</code>.
            </p>
          </div>
        </div>
      </div>

      {emulatorLoading ? (
        <Spinner label="Đang tải sản phẩm từ emulator…" />
      ) : (
        <>
          <div className="form-grid">
            <label className="field span-2">
              <span>Sản phẩm nguồn (Inventory Emulator)</span>
              <select className="select full" value={selectedId} onChange={(event) => onSelect(event.target.value)}>
                {products.map((product) => (
                  <option key={product.product_id} value={product.product_id}>
                    {product.product_id} · v{product.version} · {product.name}
                  </option>
                ))}
              </select>
            </label>

            {form && selectedProduct && (
              <>
                <label className="field">
                  <span>Event ID (metadata)</span>
                  <input
                    type="text"
                    value={form.event_id}
                    onChange={(event) => updateField('event_id', event.target.value)}
                  />
                </label>
                <label className="field">
                  <span>Phiên bản (version)</span>
                  <input
                    type="number"
                    min={1}
                    value={form.version}
                    onChange={(event) => updateField('version', event.target.value)}
                  />
                </label>
                <label className="field">
                  <span>Giá</span>
                  <input
                    type="number"
                    min={0}
                    step="0.01"
                    value={form.price}
                    onChange={(event) => updateField('price', event.target.value)}
                  />
                </label>
                <label className="field">
                  <span>Tồn kho</span>
                  <input
                    type="number"
                    min={0}
                    value={form.stock_quantity}
                    onChange={(event) => updateField('stock_quantity', event.target.value)}
                  />
                </label>
                <label className="field">
                  <span>Trạng thái</span>
                  <select
                    className="select full"
                    value={form.status}
                    onChange={(event) => updateField('status', event.target.value)}
                  >
                    <option value="active">active</option>
                    <option value="inactive">inactive</option>
                    <option value="discontinued">discontinued</option>
                  </select>
                </label>
                <label className="field">
                  <span>updated_at (ISO 8601)</span>
                  <input
                    type="text"
                    value={form.updated_at}
                    onChange={(event) => updateField('updated_at', event.target.value)}
                  />
                </label>
              </>
            )}
          </div>

          {form && selectedProduct && (
            <div className="payload-preview">
              <span>Change key sẽ gửi:</span>
              <code>
                {selectedProduct.product_id}:{form.version || '?'}
              </code>
              <span className="muted"> · {selectedProduct.name}</span>
            </div>
          )}

          <div className="action-row wrap-row">
            <button
              type="button"
              className="btn btn-primary"
              onClick={() => void send()}
              disabled={busy || concurrencyBusy || !form}
            >
              {busy ? <Loader2 size={16} className="spin" /> : <Send size={16} />}
              Gửi webhook
            </button>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => void runConcurrencyDemo()}
              disabled={busy || concurrencyBusy || !selectedProduct}
              title="Tự động tăng version ở emulator rồi gửi 10 request song song với cùng payload"
            >
              {concurrencyBusy ? <Loader2 size={16} className="spin" /> : <Copy size={16} />}
              Demo 10 request đồng thời
            </button>
          </div>
          <p className="field-hint">
            Nút demo đồng thời sẽ tự cập nhật sản phẩm đang chọn lên version mới, rồi bắn 10 request song song với
            cùng change key. Kỳ vọng: <strong>1 accepted, 9 duplicate</strong>.
          </p>

          {error && <ErrorBanner message={error} />}

          {result && (
            <div className={`result-panel result-panel-${result.result}`}>
              <div className="result-panel-head">
                <ResultBadge result={result.result} />
                <strong className="mono">{result.change_key}</strong>
                <ChannelBadge channel={result.channel} />
              </div>
              <p>{result.message}</p>
            </div>
          )}

          {concurrencyResult && (
            <div className="result-panel result-panel-neutral">
              <div className="result-panel-head">
                <Layers size={16} />
                <strong>Kết quả {concurrencyResult.total} request đồng thời</strong>
              </div>
              <div className="concurrency-counts">
                <span>
                  <strong>{concurrencyResult.counts.accepted ?? 0}</strong> accepted
                </span>
                <span>
                  <strong>{concurrencyResult.counts.duplicate ?? 0}</strong> duplicate
                </span>
                <span>
                  <strong>{concurrencyResult.counts.stale ?? 0}</strong> stale
                </span>
                <span>
                  <strong>{concurrencyResult.counts.conflict ?? 0}</strong> conflict
                </span>
                <span>
                  <strong>{concurrencyResult.counts.failed ?? 0}</strong> failed
                </span>
              </div>
              <div className="concurrency-badges">
                {concurrencyResult.results.map((item, index) => (
                  <ResultBadge key={index} result={item.result} />
                ))}
              </div>
              {concurrencyResult.errors.length > 0 && (
                <div className="run-error">{concurrencyResult.errors[0]}</div>
              )}
            </div>
          )}
        </>
      )}
    </section>
  )
}
