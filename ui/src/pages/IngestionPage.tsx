import { EmulatorPanel } from '../features/ingestion/components/EmulatorPanel'
import { ExcelPanel } from '../features/ingestion/components/ExcelPanel'
import { PollingPanel } from '../features/ingestion/components/PollingPanel'
import { ResultLegend } from '../features/ingestion/components/ResultLegend'
import { WebhookPanel } from '../features/ingestion/components/WebhookPanel'
import { useEmulator } from '../features/ingestion/hooks/useEmulator'
import { useExcelImport } from '../features/ingestion/hooks/useExcelImport'
import { usePolling } from '../features/ingestion/hooks/usePolling'
import { useWebhookSender } from '../features/ingestion/hooks/useWebhookSender'

export default function IngestionPage() {
  const emulator = useEmulator()
  const polling = usePolling()
  const webhook = useWebhookSender({
    product: emulator.selectedProduct,
    refreshProduct: emulator.randomUpdate,
  })
  const excel = useExcelImport()

  return (
    <div className="page-stack">
      <EmulatorPanel emulator={emulator} />

      <div className="grid-2 ingestion-grid">
        <PollingPanel polling={polling} />
        <WebhookPanel
          webhook={webhook}
          products={emulator.products}
          selectedId={emulator.selectedId}
          selectedProduct={emulator.selectedProduct}
          onSelect={emulator.select}
          emulatorLoading={emulator.loading}
        />
      </div>

      <ExcelPanel excel={excel} />

      <ResultLegend lastRun={polling.status?.last_run ?? null} />
    </div>
  )
}
