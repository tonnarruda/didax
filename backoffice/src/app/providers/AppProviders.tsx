import type { ReactNode } from 'react'
import { AuthProvider } from '@/auth/AuthProvider'
import { ToastProvider } from '@/components'
import { ErrorBoundary } from './ErrorBoundary'

export function AppProviders({ children }: { children: ReactNode }) {
  return (
    <ErrorBoundary>
      <ToastProvider>
        <AuthProvider>{children}</AuthProvider>
      </ToastProvider>
    </ErrorBoundary>
  )
}
