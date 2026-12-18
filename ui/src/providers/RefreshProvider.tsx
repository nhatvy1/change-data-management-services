import { createContext, useCallback, useContext, useMemo, useState } from 'react'
import type { ReactNode } from 'react'

interface RefreshContextValue {
  token: number
  refresh: () => void
}

const RefreshContext = createContext<RefreshContextValue | null>(null)

function useRefreshContext(): RefreshContextValue {
  const context = useContext(RefreshContext)
  if (!context) throw new Error('Refresh hooks must be used inside <RefreshProvider>')
  return context
}

/** Topbar "refresh" action: triggers a refetch of the currently mounted page. */
export function useRefresh(): () => void {
  return useRefreshContext().refresh
}

/** Add this token to resource deps so the page refetches on manual refresh. */
export function useRefreshToken(): number {
  return useRefreshContext().token
}

export function RefreshProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState(0)
  const refresh = useCallback(() => setToken((value) => value + 1), [])
  const value = useMemo(() => ({ token, refresh }), [token, refresh])
  return <RefreshContext.Provider value={value}>{children}</RefreshContext.Provider>
}
