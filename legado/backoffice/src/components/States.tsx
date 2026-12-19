import type { ReactNode } from 'react'
import { Button } from './Button'

export function LoadingState({ label = 'Carregando…' }: { label?: string }) {
  return (
    <div className="state state--loading" role="status" aria-live="polite">
      <span className="spinner" aria-hidden />
      <span>{label}</span>
    </div>
  )
}

export function EmptyState({ title = 'Nada por aqui', message, action }: { title?: string; message?: ReactNode; action?: ReactNode }) {
  return (
    <div className="state state--empty">
      <strong>{title}</strong>
      {message && <p>{message}</p>}
      {action}
    </div>
  )
}

export function ErrorState({ title = 'Não foi possível carregar', message, onRetry }: { title?: string; message?: ReactNode; onRetry?: () => void }) {
  return (
    <div className="state state--error" role="alert">
      <strong>{title}</strong>
      {message && <p>{message}</p>}
      {onRetry && <Button onClick={onRetry}>Tentar de novo</Button>}
    </div>
  )
}
