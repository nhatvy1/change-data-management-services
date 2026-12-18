import { useCallback, useState } from 'react'
import { uploadExcel } from '../../../lib/api/cdms'
import { errorMessage } from '../../../lib/errors'
import { useToast } from '../../../providers/ToastProvider'
import type { ExcelImportSummary } from '../../../types/api'

export type ExcelController = ReturnType<typeof useExcelImport>

export function useExcelImport() {
  const { notify } = useToast()
  const [file, setFile] = useState<File | null>(null)
  const [busy, setBusy] = useState(false)
  const [summary, setSummary] = useState<ExcelImportSummary | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [fileInputKey, setFileInputKey] = useState(0)

  const upload = useCallback(async () => {
    if (!file) {
      notify('error', 'Hãy chọn file .xlsx trước khi upload')
      return
    }
    setBusy(true)
    setError(null)
    try {
      const next = await uploadExcel(file)
      setSummary(next)
      notify(
        next.failed > 0 ? 'error' : 'success',
        `Excel: ${next.accepted} nhận · ${next.duplicate} trùng · ${next.rejected} bị từ chối${
          next.failed ? ` · ${next.failed} lỗi` : ''
        }`,
      )
      setFile(null)
      setFileInputKey((key) => key + 1)
    } catch (err) {
      const message = errorMessage(err)
      setError(message)
      notify('error', message)
    } finally {
      setBusy(false)
    }
  }, [file, notify])

  return { file, setFile, busy, summary, error, fileInputKey, upload }
}
