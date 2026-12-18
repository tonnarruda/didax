import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'

export interface MetricCardProps {
  label: string
  value: ReactNode
  hint?: ReactNode
  /** Rótulo obrigatório para valor estimado (§3.1: estimado ≠ recebido). */
  estimated?: boolean
  to?: string
  updatedAt?: string
}

export function MetricCard({ label, value, hint, estimated, to, updatedAt }: MetricCardProps) {
  const body = (
    <>
      <span className="metric__label">
        {label}
        {estimated && <span className="metric__est"> (estimado)</span>}
      </span>
      <strong className="metric__value">{value}</strong>
      {hint && <span className="metric__hint">{hint}</span>}
      {updatedAt && <span className="metric__updated">Atualizado em {updatedAt}</span>}
    </>
  )
  return to ? (
    <Link to={to} className="metric metric--link">
      {body}
    </Link>
  ) : (
    <div className="metric">{body}</div>
  )
}
