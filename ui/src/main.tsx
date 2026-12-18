import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from 'react-router-dom'
import { ErrorBoundary } from './app/ErrorBoundary'
import { RefreshProvider } from './providers/RefreshProvider'
import { ToastProvider } from './providers/ToastProvider'
import { router } from './app/router'
import './styles.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ErrorBoundary>
      <ToastProvider>
        <RefreshProvider>
          <RouterProvider router={router} />
        </RefreshProvider>
      </ToastProvider>
    </ErrorBoundary>
  </StrictMode>,
)
