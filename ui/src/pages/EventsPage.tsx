import { useSearchParams } from 'react-router-dom'
import { ScrollText } from 'lucide-react'
import { getEvents } from '../lib/api/cdms'
import { ChannelBadge, ResultBadge, channelLabel, resultLabel } from '../components/Badges'
import { EmptyState, ErrorBanner, Pagination, Spinner } from '../components/Common'
import { ReloadButton } from '../components/ReloadButton'
import { formatDateTime } from '../lib/format'
import { CHANNELS, RESULTS } from '../constants'
import { useResource } from '../hooks/useResource'
import { useRefreshToken } from '../providers/RefreshProvider'

const PAGE_SIZE = 20

export default function EventsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const refreshToken = useRefreshToken()

  const channel = searchParams.get('channel') ?? ''
  const result = searchParams.get('result') ?? ''
  const page = Math.max(1, Number.parseInt(searchParams.get('page') ?? '1', 10) || 1)

  const { data, loading, error, reload } = useResource(
    (signal) => getEvents({ page, page_size: PAGE_SIZE, channel, result }, signal),
    [channel, result, page, refreshToken],
    { pollMs: 7000 },
  )

  const updateFilter = (key: 'channel' | 'result', value: string) => {
    setSearchParams((prev) => {
      const params = new URLSearchParams(prev)
      if (value) params.set(key, value)
      else params.delete(key)
      params.delete('page')
      return params
    })
  }

  const setPage = (next: number) => {
    setSearchParams((prev) => {
      const params = new URLSearchParams(prev)
      if (next <= 1) params.delete('page')
      else params.set('page', String(next))
      return params
    })
  }

  return (
    <div className="page-stack">
      <section className="card">
        <div className="card-header wrap">
          <div>
            <h3>Nhật ký ingestion</h3>
            <p className="card-subtitle">
              Mọi lượt nhận dữ liệu đều được ghi nhận: kể cả bản trùng, bản cũ, xung đột hay payload lỗi.
            </p>
          </div>
          <div className="toolbar">
            <select
              className="select"
              value={channel}
              onChange={(event) => updateFilter('channel', event.target.value)}
              aria-label="Lọc theo kênh"
            >
              <option value="">Tất cả kênh</option>
              {CHANNELS.map((item) => (
                <option key={item} value={item}>
                  {channelLabel(item)}
                </option>
              ))}
            </select>
            <select
              className="select"
              value={result}
              onChange={(event) => updateFilter('result', event.target.value)}
              aria-label="Lọc theo kết quả"
            >
              <option value="">Tất cả kết quả</option>
              {RESULTS.map((item) => (
                <option key={item} value={item}>
                  {resultLabel(item)}
                </option>
              ))}
            </select>
            <ReloadButton loading={loading} onClick={reload} />
          </div>
        </div>

        {error && <ErrorBanner message={error} onRetry={reload} />}

        {loading && !data ? (
          <Spinner label="Đang tải nhật ký…" />
        ) : data && data.items.length === 0 ? (
          <EmptyState
            icon={<ScrollText size={22} />}
            title="Chưa có bản ghi phù hợp"
            hint="Thử bỏ bộ lọc hoặc gửi thêm dữ liệu."
          />
        ) : data ? (
          <>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Thời gian</th>
                    <th>Kênh</th>
                    <th>Kết quả</th>
                    <th>Sản phẩm</th>
                    <th>Change key</th>
                    <th>Thông báo</th>
                  </tr>
                </thead>
                <tbody>
                  {data.items.map((event) => (
                    <tr key={event.id}>
                      <td className="nowrap">{formatDateTime(event.created_at)}</td>
                      <td>
                        <ChannelBadge channel={event.channel} />
                      </td>
                      <td>
                        <ResultBadge result={event.result} />
                      </td>
                      <td>
                        {event.product_id ? (
                          <>
                            <div className="cell-main mono">{event.product_id}</div>
                            <div className="cell-sub">v{event.version}</div>
                          </>
                        ) : (
                          <span className="muted">—</span>
                        )}
                      </td>
                      <td className="mono">{event.change_key || '—'}</td>
                      <td className="cell-message">{event.message}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Pagination
              page={data.pagination.page}
              totalPages={data.pagination.total_pages}
              total={data.pagination.total}
              onChange={setPage}
              disabled={loading}
            />
          </>
        ) : null}
      </section>
    </div>
  )
}
