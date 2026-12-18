import { Clock, Loader2, Play } from 'lucide-react'
import { ResultBadge } from '../../../components/Badges'
import { ErrorBanner } from '../../../components/Common'
import { formatDateTime, formatShortTime } from '../../../lib/format'
import type { PollingController } from '../hooks/usePolling'

export function PollingPanel({ polling }: { polling: PollingController }) {
  const { status, error, reload, intervalInput, changeInterval, busy, runNow, toggle, saveInterval } = polling
  const lastRun = status?.last_run ?? null

  return (
    <section className="card">
      <div className="card-header wrap">
        <div className="title-with-icon">
          <div className="section-icon blue">
            <Clock size={18} />
          </div>
          <div>
            <h3>Scheduled Polling</h3>
            <p className="card-subtitle">CDMS chủ động gọi Inventory API theo lịch, dùng watermark để tránh bỏ sót.</p>
          </div>
        </div>
        <button
          type="button"
          className={`toggle ${status?.enabled ? 'on' : ''}`}
          onClick={() => void toggle()}
          disabled={!status || busy === 'toggle'}
          aria-pressed={status?.enabled ?? false}
        >
          <span className="toggle-knob" />
          <span>{status?.enabled ? 'Đang bật' : 'Đang tắt'}</span>
        </button>
      </div>

      {error && <ErrorBanner message={error} onRetry={reload} />}

      <div className="polling-stats">
        <div className="mini-stat">
          <small>Chu kỳ (giây)</small>
          <div className="inline-control">
            <input
              type="number"
              min={5}
              max={3600}
              value={intervalInput}
              onChange={(event) => changeInterval(event.target.value)}
              aria-label="Chu kỳ polling (giây)"
            />
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => void saveInterval()}
              disabled={busy === 'interval'}
            >
              Lưu
            </button>
          </div>
        </div>
        <div className="mini-stat">
          <small>Watermark nguồn</small>
          <strong>{status?.state.watermark ? formatDateTime(status.state.watermark) : 'Chưa có'}</strong>
        </div>
        <div className="mini-stat">
          <small>Đồng bộ thành công gần nhất</small>
          <strong>{status?.state.last_success_at ? formatDateTime(status.state.last_success_at) : 'Chưa có'}</strong>
        </div>
      </div>

      <div className="action-row">
        <button type="button" className="btn btn-primary" onClick={() => void runNow()} disabled={busy === 'run'}>
          {busy === 'run' ? <Loader2 size={16} className="spin" /> : <Play size={16} />}
          {busy === 'run' ? 'Đang polling…' : 'Chạy polling ngay'}
        </button>
        {status?.running && (
          <span className="inline-status">
            <span className="dot blue pulse" /> một lượt polling đang chạy
          </span>
        )}
      </div>

      {lastRun && (
        <div className={`run-result run-${lastRun.status}`}>
          <div className="run-result-head">
            <div>
              <ResultBadge result={lastRun.status} />
              <span className="muted">
                {' '}
                · {lastRun.trigger === 'manual' ? 'thủ công' : 'theo lịch'} · {formatShortTime(lastRun.finished_at)}
              </span>
            </div>
            <span className="mono muted">{lastRun.pages} trang</span>
          </div>
          <div className="run-metrics">
            <span>
              <strong>{lastRun.fetched}</strong> lấy về
            </span>
            <span className="text-green">
              <strong>{lastRun.accepted}</strong> nhận
            </span>
            <span className="text-amber">
              <strong>{lastRun.duplicate}</strong> trùng
            </span>
            <span>
              <strong>{lastRun.stale}</strong> cũ
            </span>
            <span>
              <strong>{lastRun.failed}</strong> lỗi
            </span>
          </div>
          {lastRun.error_message && <div className="run-error">{lastRun.error_message}</div>}
        </div>
      )}

      {status && status.recent_runs.length > 0 && (
        <div className="mini-table-wrap">
          <div className="mini-table-title">Các lượt gần đây</div>
          <table className="mini-table">
            <thead>
              <tr>
                <th>Lúc</th>
                <th>Kiểu</th>
                <th>Trạng thái</th>
                <th className="align-right">Lấy</th>
                <th className="align-right">Nhận</th>
                <th className="align-right">Trùng</th>
              </tr>
            </thead>
            <tbody>
              {status.recent_runs.slice(0, 5).map((run) => (
                <tr key={run.id}>
                  <td>{formatShortTime(run.finished_at)}</td>
                  <td>{run.trigger === 'manual' ? 'Thủ công' : 'Theo lịch'}</td>
                  <td>
                    <ResultBadge result={run.status} />
                  </td>
                  <td className="align-right">{run.fetched}</td>
                  <td className="align-right">{run.accepted}</td>
                  <td className="align-right">{run.duplicate}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
