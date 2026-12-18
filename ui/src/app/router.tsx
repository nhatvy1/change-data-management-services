import { lazy } from 'react'
import { Navigate, createBrowserRouter, useRouteError } from 'react-router-dom'
import { AppLayout } from './AppLayout'

const DashboardPage = lazy(() => import('../pages/DashboardPage'))
const ProductsPage = lazy(() => import('../pages/ProductsPage'))
const ChangesPage = lazy(() => import('../pages/ChangesPage'))
const IngestionPage = lazy(() => import('../pages/IngestionPage'))
const EventsPage = lazy(() => import('../pages/EventsPage'))

function RouteError() {
  const error = useRouteError()
  const message = error instanceof Error ? error.message : 'Không thể tải trang.'
  return (
    <div className="app-shell">
      <main className="content">
        <div className="card">
          <div className="empty-state">
            <strong>Không thể hiển thị trang</strong>
            <span>{message}</span>
            <a className="btn btn-primary" href="/">
              Về trang tổng quan
            </a>
          </div>
        </div>
      </main>
    </div>
  )
}

export const router = createBrowserRouter([
  {
    path: '/',
    element: <AppLayout />,
    errorElement: <RouteError />,
    children: [
      { index: true, element: <DashboardPage /> },
      { path: 'products', element: <ProductsPage /> },
      { path: 'changes', element: <ChangesPage /> },
      { path: 'ingestion', element: <IngestionPage /> },
      { path: 'events', element: <EventsPage /> },
      { path: '*', element: <Navigate to="/" replace /> },
    ],
  },
])
