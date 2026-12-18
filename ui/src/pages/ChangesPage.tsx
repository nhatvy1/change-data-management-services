import { useSearchParams } from 'react-router-dom'
import { GitCommitVertical, Info } from 'lucide-react'
import { getChanges } from '../lib/api/cdms'
import { ChannelBadge, channelLabel } from '../components/Badges'
import { EmptyState, ErrorBanner, Pagination, Spinner } from '../components/Common'
import { ReloadButton } from '../components/ReloadButton'
import { formatDateTime, shortHash } from '../lib/format'
import { CHANNELS } from '../constants'
import { useResource } from '../hooks/useResource'
import { useRefreshToken } from '../providers/RefreshProvider'

const PAGE_SIZE = 15
const FILTERS = [{ value: '', label: 'Tất cả kênh' }, ...CHANNELS.map((value) => ({ value, label: channelLabel(value) }))]

export default function ChangesPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const refreshToken = useRefreshToken()

  const channel = searchParams.get('channel') ?? ''
  const page = Math.max(1, Number.parseInt(searchParams.get('page') ?? '1', 10) || 1)

  const { data, loading, error, reload } = useResource(
    (signal) => getChanges({ page, page_size: PAGE_SIZE, channel }, signal),
    [channel, page, refreshToken],
  )

  const selectChannel = (value: string) => {
    setSearchParams((prev) => {
      const params = new URLSearchParams(prev)
      if (value) params.set('channel', value)
      else params.delete('channel')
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
      <div className="callout">
        <Info size={17} />
        <span>
          <strong>Change identity = (product_id, version).</strong> Bảng <code>product_changes</code> chỉ lưu metadata
          của các thay đổi hợp lệ, không lưu snapshot cũ. Unique constraint <code>(product_id, version)</code> bảo vệ
          invariant khi xử lý đồng thời.
        </span>
      </div>

      <section className="card">
        <div className="card-header wrap">
          <div>
            <h3>Lịch sử thay đổi đã chấp nhận</h3>
            <p className="card-subtitle">Mỗi dòng tương ứng một change key duy nhất đã được persist thành công</p>
          </div>
          <div className="toolbar">
            <div className="segmented" role="group" aria-label="Lọc theo kênh">
              {FILTERS.map((filter) => (
                <button
                  key={filter.value}
                  type="button"
                  className={channel === filter.value ? 'active' : ''}
                  aria-pressed={channel === filter.value}
                  onClick={() => selectChannel(filter.value)}
                >
                  {filter.label}
                </button>
              ))}
            </div>
            <ReloadButton loading={loading} onClick={reload} />
          </div>
        </div>

        {error && <ErrorBanner message={error} onRetry={reload} />}

        {loading && !data ? (
          <Spinner label="Đang tải lịch sử thay đổi…" />
        ) : data && data.items.length === 0 ? (
          <EmptyState
            icon={<GitCommitVertical size={22} />}
            title="Chưa có thay đổi nào được lưu"
            hint={channel ? 'Thử chọn kênh khác.' : 'Các thay đổi hợp lệ sẽ xuất hiện tại đây.'}
          />
        ) : data ? (
          <>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Change key</th>
                    <th>Sản phẩm</th>
                    <th>Kênh</th>
                    <th>Event ID</th>
                    <th>Content hash</th>
                    <th>Cập nhật nguồn</th>
                    <th>Nhận lúc</th>
                  </tr>
                </thead>
                <tbody>
                  {data.items.map((change) => (
                    <tr key={change.id}>
                      <td className="mono strong">{change.change_key}</td>
                      <td>
                        <div className="cell-main">{change.product_id}</div>
                        <div className="cell-sub">{change.product_name}</div>
                      </td>
                      <td>
                        <ChannelBadge channel={change.channel} />
                      </td>
                      <td className="mono muted">{change.event_id || '—'}</td>
                      <td className="mono muted" title={change.content_hash}>
                        {shortHash(change.content_hash)}
                      </td>
                      <td className="nowrap">{formatDateTime(change.source_updated_at)}</td>
                      <td className="nowrap">{formatDateTime(change.received_at)}</td>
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
