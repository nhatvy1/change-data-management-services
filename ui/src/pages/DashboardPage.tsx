import {
  ArrowRight,
  CheckCircle2,
  Clock,
  Database,
  FileSpreadsheet,
  GitCommitVertical,
  Layers,
  Package,
  Radio,
  ShieldCheck,
  Sparkles,
  Webhook,
} from 'lucide-react'
import { Link } from 'react-router-dom'
import { getPollingStatus, getSummary } from '../lib/api/cdms'
import { ChannelBadge, ResultBadge } from '../components/Badges'
import { EmptyState, ErrorBanner, Spinner } from '../components/Common'
import { formatShortTime, shortHash } from '../lib/format'
import { CHANNELS, RESULTS } from '../constants'
import { useResource } from '../hooks/useResource'
import { useRefreshToken } from '../providers/RefreshProvider'

export default function DashboardPage() {
  const refreshToken = useRefreshToken()

  const { data, loading, error, reload } = useResource(
    async (signal) => {
      const [summary, polling] = await Promise.all([getSummary(signal), getPollingStatus(signal)])
      return { summary, polling }
    },
    [refreshToken],
    { pollMs: 8000 },
  )

  if (loading && !data) {
    return (
      <div className="card">
        <Spinner label="Đang tải tổng quan hệ thống…" />
      </div>
    )
  }

  if (error && !data) {
    return <ErrorBanner message={error} onRetry={reload} />
  }

  if (!data) return null

  const { summary, polling } = data
  const eventCounts = summary.event_counts ?? {}
  const channelCounts = summary.changes_by_channel ?? {}
  const maxChannel = Math.max(1, ...CHANNELS.map((channel) => channelCounts[channel] ?? 0))
  const lastRun = polling?.last_run ?? null

  return (
    <div className="page-stack">
      <section className="hero-card">
        <div className="hero-copy">
          <span className="eyebrow">Exactly-once change pipeline</span>
          <h2>Mọi thay đổi sản phẩm chỉ được ghi nhận đúng một lần.</h2>
          <p>
            Ba nguồn dữ liệu đi qua cùng một pipeline: chuẩn hoá, khoá theo sản phẩm, so sánh phiên bản và ghi
            transaction vào PostgreSQL. Bản trùng bị chặn, bản cũ bị bỏ qua.
          </p>
          <div className="hero-actions">
            <Link to="/ingestion" className="btn btn-light">
              <Sparkles size={16} /> Mở phòng demo
            </Link>
            <Link to="/changes" className="btn btn-ghost-light">
              Xem lịch sử thay đổi <ArrowRight size={15} />
            </Link>
          </div>
        </div>

        <div className="pipeline" aria-label="Luồng xử lý dữ liệu">
          <div className="pipeline-sources">
            <span className="pipeline-chip">
              <Clock size={14} /> Polling
            </span>
            <span className="pipeline-chip">
              <Webhook size={14} /> Webhook
            </span>
            <span className="pipeline-chip">
              <FileSpreadsheet size={14} /> Excel
            </span>
          </div>
          <div className="pipeline-line" />
          <div className="pipeline-core">
            <div className="pipeline-core-title">
              <Layers size={16} /> Common change pipeline
            </div>
            <div className="pipeline-steps">
              <span>Validate</span>
              <span>Chuẩn hoá</span>
              <span>Advisory lock</span>
              <span>Transaction</span>
            </div>
          </div>
          <div className="pipeline-line" />
          <div className="pipeline-target">
            <Database size={16} />
            <div>
              <strong>PostgreSQL</strong>
              <small>products · product_changes</small>
            </div>
          </div>
        </div>
      </section>

      <div className="kpi-grid">
        <div className="kpi-card">
          <div className="kpi-icon blue">
            <Package size={20} />
          </div>
          <div>
            <span className="kpi-label">Sản phẩm hiện tại</span>
            <strong className="kpi-value">{summary.products_total.toLocaleString('vi-VN')}</strong>
            <span className="kpi-hint">Trạng thái mới nhất trong DB</span>
          </div>
        </div>
        <div className="kpi-card">
          <div className="kpi-icon violet">
            <GitCommitVertical size={20} />
          </div>
          <div>
            <span className="kpi-label">Thay đổi đã lưu</span>
            <strong className="kpi-value">{summary.changes_total.toLocaleString('vi-VN')}</strong>
            <span className="kpi-hint">Mỗi (product_id, version) một lần</span>
          </div>
        </div>
        <div className="kpi-card">
          <div className="kpi-icon green">
            <CheckCircle2 size={20} />
          </div>
          <div>
            <span className="kpi-label">Lượt nhận thành công</span>
            <strong className="kpi-value">{summary.accepted_total.toLocaleString('vi-VN')}</strong>
            <span className="kpi-hint">Đã persist trước khi phản hồi</span>
          </div>
        </div>
        <div className="kpi-card">
          <div className="kpi-icon amber">
            <ShieldCheck size={20} />
          </div>
          <div>
            <span className="kpi-label">Đã chặn trùng / cũ</span>
            <strong className="kpi-value">{summary.duplicate_blocked.toLocaleString('vi-VN')}</strong>
            <span className="kpi-hint">duplicate + stale + conflict</span>
          </div>
        </div>
      </div>

      <div className="status-strip">
        <div className="status-strip-item">
          <span className={`dot ${polling?.enabled ? 'green' : 'gray'}`} />
          <div>
            <small>Scheduled polling</small>
            <strong>{polling?.enabled ? `Đang bật · mỗi ${polling.interval_seconds}s` : 'Đang tắt'}</strong>
          </div>
        </div>
        <div className="status-strip-item">
          <Radio size={16} />
          <div>
            <small>Watermark nguồn</small>
            <strong>{polling?.state.watermark ? formatShortTime(polling.state.watermark) : 'Chưa có'}</strong>
          </div>
        </div>
        <div className="status-strip-item">
          <Clock size={16} />
          <div>
            <small>Lần chạy gần nhất</small>
            <strong>
              {lastRun ? (
                <>
                  <ResultBadge result={lastRun.status} /> {lastRun.accepted} nhận · {lastRun.duplicate} trùng
                </>
              ) : (
                'Chưa chạy'
              )}
            </strong>
          </div>
        </div>
        <div className="status-strip-item">
          <Database size={16} />
          <div>
            <small>Lần đồng bộ thành công</small>
            <strong>{polling?.state.last_success_at ? formatShortTime(polling.state.last_success_at) : 'Chưa có'}</strong>
          </div>
        </div>
      </div>

      <div className="grid-2">
        <section className="card">
          <div className="card-header">
            <div>
              <h3>Phân bổ theo kênh</h3>
              <p className="card-subtitle">Số thay đổi được chấp nhận theo từng cơ chế ingestion</p>
            </div>
          </div>
          <div className="bar-list">
            {CHANNELS.map((channel) => {
              const value = channelCounts[channel] ?? 0
              return (
                <div className="bar-row" key={channel}>
                  <div className="bar-row-head">
                    <ChannelBadge channel={channel} />
                    <strong>{value.toLocaleString('vi-VN')}</strong>
                  </div>
                  <div className="bar-track">
                    <div
                      className={`bar-fill bar-${channel}`}
                      style={{ width: `${value > 0 ? Math.max(4, (value / maxChannel) * 100) : 0}%` }}
                    />
                  </div>
                </div>
              )
            })}
          </div>
        </section>

        <section className="card">
          <div className="card-header">
            <div>
              <h3>Kết quả xử lý ingestion</h3>
              <p className="card-subtitle">Bao gồm cả các lượt bị chặn và ghi log vận hành</p>
            </div>
          </div>
          <div className="result-grid">
            {RESULTS.map((result) => (
              <div className="result-tile" key={result}>
                <ResultBadge result={result} />
                <strong>{(eventCounts[result] ?? 0).toLocaleString('vi-VN')}</strong>
              </div>
            ))}
          </div>
          <div className="callout compact">
            <ShieldCheck size={16} />
            <span>
              Cùng một thay đổi gửi lặp hoặc đến từ kênh khác vẫn chỉ tạo một bản ghi trong <code>product_changes</code>.
            </span>
          </div>
        </section>
      </div>

      <div className="grid-2">
        <section className="card">
          <div className="card-header">
            <div>
              <h3>Thay đổi mới nhất</h3>
              <p className="card-subtitle">Các change đã được chấp nhận và persist</p>
            </div>
            <Link to="/changes" className="btn btn-ghost btn-sm">
              Tất cả <ArrowRight size={14} />
            </Link>
          </div>
          {summary.recent_changes.length === 0 ? (
            <EmptyState title="Chưa có thay đổi nào" hint="Chạy polling hoặc gửi webhook để bắt đầu." />
          ) : (
            <div className="table-wrap compact-table">
              <table>
                <thead>
                  <tr>
                    <th>Sản phẩm</th>
                    <th>Change</th>
                    <th>Kênh</th>
                    <th>Nhận lúc</th>
                  </tr>
                </thead>
                <tbody>
                  {summary.recent_changes.slice(0, 6).map((item) => (
                    <tr key={item.id}>
                      <td>
                        <div className="cell-main">{item.product_id}</div>
                        <div className="cell-sub">{item.product_name}</div>
                      </td>
                      <td>
                        <span className="mono">v{item.version}</span>
                        <div className="cell-sub" title={item.content_hash}>
                          {shortHash(item.content_hash)}
                        </div>
                      </td>
                      <td>
                        <ChannelBadge channel={item.channel} />
                      </td>
                      <td className="nowrap">{formatShortTime(item.received_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <section className="card">
          <div className="card-header">
            <div>
              <h3>Nhật ký ingestion gần đây</h3>
              <p className="card-subtitle">Accepted, duplicate, stale, conflict và rejected</p>
            </div>
            <Link to="/events" className="btn btn-ghost btn-sm">
              Tất cả <ArrowRight size={14} />
            </Link>
          </div>
          {summary.recent_events.length === 0 ? (
            <EmptyState title="Chưa có lượt ingestion" hint="Thử gửi webhook hoặc upload Excel." />
          ) : (
            <div className="event-feed">
              {summary.recent_events.slice(0, 7).map((event) => (
                <div className="event-feed-row" key={event.id}>
                  <ResultBadge result={event.result} />
                  <div className="event-feed-main">
                    <strong>
                      {event.product_id ? `${event.product_id} · v${event.version}` : 'Payload không hợp lệ'}
                    </strong>
                    <small>{event.message}</small>
                  </div>
                  <div className="event-feed-meta">
                    <ChannelBadge channel={event.channel} />
                    <small>{formatShortTime(event.created_at)}</small>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      </div>
    </div>
  )
}
