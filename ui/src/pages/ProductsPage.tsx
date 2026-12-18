import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Package, Search } from 'lucide-react'
import { getProducts } from '../lib/api/cdms'
import { ChannelBadge, StatusBadge } from '../components/Badges'
import { EmptyState, ErrorBanner, Pagination, Spinner } from '../components/Common'
import { ReloadButton } from '../components/ReloadButton'
import { formatDateTime, formatPrice } from '../lib/format'
import { useDebouncedValue } from '../hooks/useDebouncedValue'
import { useResource } from '../hooks/useResource'
import { useRefreshToken } from '../providers/RefreshProvider'

const PAGE_SIZE = 12
const DEFAULT_POLL_MS = 10000
const POLL_OPTIONS: { ms: number; label: string }[] = [
  { ms: 0, label: 'Tắt' },
  { ms: 2000, label: '2s' },
  { ms: 5000, label: '5s' },
  { ms: 10000, label: '10s' },
]

export default function ProductsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const refreshToken = useRefreshToken()

  const page = Math.max(1, Number.parseInt(searchParams.get('page') ?? '1', 10) || 1)
  const search = searchParams.get('q') ?? ''

  const [searchInput, setSearchInput] = useState(search)
  const debouncedSearch = useDebouncedValue(searchInput, 300)
  const [pollMs, setPollMs] = useState(DEFAULT_POLL_MS)

  useEffect(() => {
    // Wait for the debounce to settle on the latest input before touching the URL,
    // otherwise an external URL change (back/forward) would be overwritten by stale input.
    if (debouncedSearch !== searchInput) return
    const next = debouncedSearch.trim()
    if (next === search) return
    setSearchParams(
      (prev) => {
        const params = new URLSearchParams(prev)
        if (next) params.set('q', next)
        else params.delete('q')
        params.delete('page')
        return params
      },
      { replace: true },
    )
  }, [debouncedSearch, searchInput, search, setSearchParams])

  useEffect(() => {
    setSearchInput((current) => (current.trim() === search ? current : search))
  }, [search])

  const { data, loading, error, reload } = useResource(
    (signal) => getProducts({ page, page_size: PAGE_SIZE, search }, signal),
    [page, search, refreshToken],
    { pollMs },
  )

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
            <h3>Kho sản phẩm hiện tại</h3>
            <p className="card-subtitle">
              Chỉ lưu trạng thái mới nhất của mỗi sản phẩm. Phiên bản cũ hơn bị từ chối, không ghi đè dữ liệu mới.
            </p>
          </div>
          <div className="toolbar">
            <div className="search-box">
              <Search size={16} />
              <input
                type="search"
                placeholder="Tìm theo tên, SKU, product_id…"
                value={searchInput}
                onChange={(event) => setSearchInput(event.target.value)}
                aria-label="Tìm sản phẩm"
              />
            </div>
            <label className="poll-control">
              <span className="poll-label">Tự động làm mới</span>
              <select
                className="select poll-select"
                value={pollMs}
                onChange={(event) => setPollMs(Number(event.target.value))}
                aria-label="Tự động làm mới dữ liệu"
                title={
                  pollMs === 0
                    ? 'Tắt tự động làm mới'
                    : `Tự động làm mới dữ liệu mỗi ${pollMs / 1000} giây`
                }
              >
                {POLL_OPTIONS.map((option) => (
                  <option key={option.ms} value={option.ms}>
                    {option.ms === 0 ? 'Tắt' : `Mỗi ${option.label}`}
                  </option>
                ))}
              </select>
            </label>
            <ReloadButton loading={loading} onClick={reload} />
          </div>
        </div>

        {error && <ErrorBanner message={error} onRetry={reload} />}

        {loading && !data ? (
          <Spinner label="Đang tải sản phẩm…" />
        ) : data && data.items.length === 0 ? (
          <EmptyState
            icon={<Package size={22} />}
            title={search ? 'Không tìm thấy sản phẩm phù hợp' : 'Chưa có sản phẩm trong CDMS'}
            hint={search ? 'Thử từ khoá khác.' : 'Chạy polling để kéo dữ liệu từ Inventory Emulator.'}
          />
        ) : data ? (
          <>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Sản phẩm</th>
                    <th>SKU</th>
                    <th className="align-right">Giá</th>
                    <th className="align-right">Tồn kho</th>
                    <th>Trạng thái</th>
                    <th>Phiên bản</th>
                    <th>Kênh gần nhất</th>
                    <th>Cập nhật nguồn</th>
                    <th>Ghi nhận lúc</th>
                  </tr>
                </thead>
                <tbody>
                  {data.items.map((product) => (
                    <tr key={product.product_id}>
                      <td className="cell-product">
                        <div className="cell-main">{product.name}</div>
                        <div className="cell-sub mono">{product.product_id}</div>
                      </td>
                      <td className="mono">{product.sku}</td>
                      <td className="align-right nowrap">{formatPrice(product.price)}</td>
                      <td className="align-right">
                        <span className={product.stock_quantity === 0 ? 'stock-zero' : ''}>
                          {product.stock_quantity.toLocaleString('vi-VN')}
                        </span>
                      </td>
                      <td>
                        <StatusBadge status={product.status} />
                      </td>
                      <td>
                        <span className="version-pill">v{product.version}</span>
                      </td>
                      <td>
                        <ChannelBadge channel={product.last_channel} />
                      </td>
                      <td className="nowrap">{formatDateTime(product.updated_at)}</td>
                      <td className="nowrap muted">{formatDateTime(product.ingested_at)}</td>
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
