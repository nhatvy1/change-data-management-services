import { Suspense } from 'react'
import { NavLink, Outlet, useLocation } from 'react-router-dom'
import { Activity, Database, RefreshCw, ShieldCheck } from 'lucide-react'
import { checkHealth } from '../lib/api/client'
import { CDMS_HEALTH_URL, EMULATOR_HEALTH_URL } from '../constants'
import { useResource } from '../hooks/useResource'
import { Spinner } from '../components/Common'
import { APP_ROUTES, findRoute } from './routes'
import { useRefresh } from '../providers/RefreshProvider'

export function AppLayout() {
  const location = useLocation()
  const refreshPage = useRefresh()
  const meta = findRoute(location.pathname)

  const { data: health, reload: reloadHealth } = useResource(
    async () => {
      const [api, emulator] = await Promise.all([checkHealth(CDMS_HEALTH_URL), checkHealth(EMULATOR_HEALTH_URL)])
      return { api, emulator }
    },
    [],
    { pollMs: 10000 },
  )

  const handleManualRefresh = () => {
    refreshPage()
    reloadHealth()
  }

  const apiHealthy = health?.api
  const emulatorHealthy = health?.emulator

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-mark">
            <Database size={20} />
          </div>
          <div>
            <strong>CDMS</strong>
            <small>Change Data Management</small>
          </div>
        </div>

        <div className="nav-section-label">Điều hướng</div>
        <nav className="nav" aria-label="Điều hướng chính">
          {APP_ROUTES.map((route) => {
            const Icon = route.icon
            return (
              <NavLink
                key={route.path}
                to={route.path}
                end={route.path === '/'}
                className={({ isActive }) => `nav-item ${isActive ? 'active' : ''}`}
              >
                {({ isActive }) => (
                  <>
                    <Icon size={17} />
                    <span>{route.navLabel}</span>
                    {isActive && <span className="nav-active-dot" />}
                  </>
                )}
              </NavLink>
            )
          })}
        </nav>

        <div className="sidebar-card">
          <div className="sidebar-card-icon">
            <ShieldCheck size={18} />
          </div>
          <strong>Exactly-once effect</strong>
          <p>
            At-least-once delivery + idempotent pipeline + transaction &amp; unique constraint trong PostgreSQL.
          </p>
        </div>

        <div className="sidebar-foot">
          <span>Go · Gin · PostgreSQL</span>
          <span>React · Vite</span>
        </div>
      </aside>

      <div className="main-area">
        <header className="topbar">
          <div className="topbar-title">
            <span className="eyebrow">Change Data Management Service</span>
            <h1>{meta.title}</h1>
            <p>{meta.subtitle}</p>
          </div>
          <div className="topbar-right">
            <div className="health-chips">
              <span
                className={`health-chip ${apiHealthy == null ? '' : apiHealthy ? 'up' : 'down'}`}
                title={CDMS_HEALTH_URL}
              >
                <span className="dot" />
                <Activity size={13} /> API
              </span>
              <span
                className={`health-chip ${emulatorHealthy == null ? '' : emulatorHealthy ? 'up' : 'down'}`}
                title={EMULATOR_HEALTH_URL}
              >
                <span className="dot" />
                Emulator
              </span>
            </div>
            <button
              type="button"
              className="btn btn-secondary btn-icon"
              onClick={handleManualRefresh}
              title="Làm mới dữ liệu"
              aria-label="Làm mới dữ liệu"
            >
              <RefreshCw size={16} />
            </button>
          </div>
        </header>

        <main className="content">
          <Suspense
            fallback={
              <div className="card">
                <Spinner label="Đang tải trang…" />
              </div>
            }
          >
            <Outlet />
          </Suspense>
        </main>
      </div>
    </div>
  )
}
