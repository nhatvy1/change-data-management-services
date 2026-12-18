import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { AlertTriangle, CheckCircle2, Info, X } from 'lucide-react'
import type { ToastKind } from '../types/ui'

interface ToastState {
  id: number
  kind: ToastKind
  message: string
}

interface ToastContextValue {
  notify: (kind: ToastKind, message: string) => void
}

const ToastContext = createContext<ToastContextValue | null>(null)

export function useToast(): ToastContextValue {
  const context = useContext(ToastContext)
  if (!context) throw new Error('useToast must be used inside <ToastProvider>')
  return context
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toast, setToast] = useState<ToastState | null>(null)
  const timer = useRef<number | null>(null)

  const dismiss = useCallback(() => {
    if (timer.current) window.clearTimeout(timer.current)
    setToast(null)
  }, [])

  const notify = useCallback((kind: ToastKind, message: string) => {
    if (timer.current) window.clearTimeout(timer.current)
    const id = Date.now()
    setToast({ id, kind, message })
    timer.current = window.setTimeout(() => {
      setToast((current) => (current?.id === id ? null : current))
    }, 5000)
  }, [])

  useEffect(() => {
    return () => {
      if (timer.current) window.clearTimeout(timer.current)
    }
  }, [])

  const value = useMemo(() => ({ notify }), [notify])

  return (
    <ToastContext.Provider value={value}>
      {children}
      {toast && (
        <div className={`toast toast-${toast.kind}`} role={toast.kind === 'error' ? 'alert' : 'status'}>
          <span className="toast-icon">
            {toast.kind === 'success' && <CheckCircle2 size={18} />}
            {toast.kind === 'error' && <AlertTriangle size={18} />}
            {toast.kind === 'info' && <Info size={18} />}
          </span>
          <span className="toast-message">{toast.message}</span>
          <button type="button" className="toast-close" onClick={dismiss} aria-label="Đóng thông báo">
            <X size={15} />
          </button>
        </div>
      )}
    </ToastContext.Provider>
  )
}
