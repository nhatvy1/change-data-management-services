import { Download, FileSpreadsheet, FlaskConical, Loader2, Upload } from 'lucide-react'
import { ResultBadge } from '../../../components/Badges'
import { ErrorBanner } from '../../../components/Common'
import { templateUrl } from '../../../lib/api/cdms'
import { emulatorExportUrl } from '../../../lib/api/emulator'
import type { ExcelController } from '../hooks/useExcelImport'

export function ExcelPanel({ excel }: { excel: ExcelController }) {
  const { file, setFile, busy, summary, error, fileInputKey, upload } = excel

  return (
    <section className="card">
      <div className="card-header wrap">
        <div className="title-with-icon">
          <div className="section-icon green">
            <FileSpreadsheet size={18} />
          </div>
          <div>
            <h3>Excel Upload</h3>
            <p className="card-subtitle">
              Upload file <code>.xlsx</code> qua <code>POST /api/v1/ingest/excel</code>. Xử lý từng dòng, dòng lỗi
              không làm fail cả file.
            </p>
          </div>
        </div>
        <div className="toolbar">
          <a className="btn btn-secondary" href={templateUrl} download>
            <Download size={15} /> File mẫu (có 1 dòng trùng)
          </a>
          <a className="btn btn-secondary" href={emulatorExportUrl} download>
            <Download size={15} /> Xuất dữ liệu Emulator
          </a>
        </div>
      </div>

      <div className="excel-layout">
        <div className="upload-panel">
          <label className="file-drop">
            <input
              key={fileInputKey}
              type="file"
              accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
              onChange={(event) => setFile(event.target.files?.[0] ?? null)}
            />
            <div className="file-drop-icon">
              <Upload size={20} />
            </div>
            <div>
              <strong>{file ? file.name : 'Chọn file Excel (.xlsx)'}</strong>
              <small>
                {file
                  ? `${(file.size / 1024).toFixed(1)} KB · sẵn sàng upload`
                  : 'Tối đa 10 MiB · 10.000 dòng · cột: product_id, sku, name, description, price, stock_quantity, status, version, updated_at'}
              </small>
            </div>
          </label>
          <button type="button" className="btn btn-primary" onClick={() => void upload()} disabled={busy || !file}>
            {busy ? <Loader2 size={16} className="spin" /> : <Upload size={16} />}
            {busy ? 'Đang xử lý…' : 'Upload & xử lý'}
          </button>
          <div className="excel-tips">
            <FlaskConical size={15} />
            <span>
              Gợi ý demo: bấm <strong>Xuất dữ liệu Emulator</strong> rồi upload lại — toàn bộ dòng sẽ là{' '}
              <strong>duplicate</strong> nếu đã polling trước đó. File mẫu có sẵn 2 sản phẩm mới và 1 dòng trùng.
            </span>
          </div>
        </div>

        <div className="excel-result">
          {error && <ErrorBanner message={error} />}
          {!summary && !error && (
            <div className="empty-state small">
              <FileSpreadsheet size={22} />
              <strong>Chưa có kết quả import</strong>
              <span>Chọn file và bấm “Upload & xử lý” để xem kết quả từng dòng.</span>
            </div>
          )}
          {summary && (
            <>
              <div className="excel-summary-grid">
                <div className="summary-chip">
                  <small>Tổng dòng</small>
                  <strong>{summary.total_rows}</strong>
                </div>
                <div className="summary-chip green">
                  <small>Accepted</small>
                  <strong>{summary.accepted}</strong>
                </div>
                <div className="summary-chip amber">
                  <small>Duplicate</small>
                  <strong>{summary.duplicate}</strong>
                </div>
                <div className="summary-chip">
                  <small>Stale</small>
                  <strong>{summary.stale}</strong>
                </div>
                <div className="summary-chip red">
                  <small>Conflict</small>
                  <strong>{summary.conflict}</strong>
                </div>
                <div className="summary-chip red">
                  <small>Rejected</small>
                  <strong>{summary.rejected}</strong>
                </div>
                <div className="summary-chip red">
                  <small>Failed</small>
                  <strong>{summary.failed}</strong>
                </div>
              </div>
              <div className="table-wrap excel-rows">
                <table>
                  <thead>
                    <tr>
                      <th>Dòng</th>
                      <th>Sản phẩm</th>
                      <th>Version</th>
                      <th>Kết quả</th>
                      <th>Thông báo</th>
                    </tr>
                  </thead>
                  <tbody>
                    {summary.rows.map((row) => (
                      <tr key={`${row.row}-${row.result}`}>
                        <td>{row.row}</td>
                        <td className="mono">{row.product_id || '—'}</td>
                        <td>{row.version || '—'}</td>
                        <td>
                          <ResultBadge result={row.result} />
                        </td>
                        <td className="cell-message">{row.message}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </>
          )}
        </div>
      </div>
    </section>
  )
}
