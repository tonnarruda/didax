import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { ArrowUpRightIcon } from './icons'

/** Indicador. Com `to`, leva à tela detalhada (RF-001). */
export function Kpi({ label, value, hint, tone, to }: { label: string; value: ReactNode; hint?: ReactNode; tone?: 'ok' | 'warn' | 'danger'; to?: string }) {
  const body = (
    <>
      <span className="kpi__label">{label}</span>
      <strong className={`kpi__value ${tone ? `kpi__value--${tone}` : ''}`}>{value}</strong>
      {hint && <span className="kpi__hint">{hint}</span>}
    </>
  )
  return to ? (
    <Link to={to} className="kpi kpi--link">
      <span className="kpi__link-icon">
        <ArrowUpRightIcon />
      </span>
      {body}
    </Link>
  ) : (
    <div className="kpi">{body}</div>
  )
}

export function KpiGrid({ children }: { children: ReactNode }) {
  return <div className="kpi-grid">{children}</div>
}
