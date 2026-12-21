import { HEALTH_LABELS, type HealthClass } from '@/api/analytics'
import { Badge, type Tone } from '@/ui'
import { formatPercent } from '@/utils/format'

export const HEALTH_TONES: Record<HealthClass, Tone> = {
  excelente: 'ok',
  saudavel: 'ok',
  atencao: 'warn',
  critico: 'danger',
  implantacao: 'info',
  sem_dados: 'neutral',
}

/** Ordem de exibição das classes (distribuição e filtro). */
export const HEALTH_ORDER: HealthClass[] = ['excelente', 'saudavel', 'atencao', 'critico', 'implantacao', 'sem_dados']

export function HealthBadge({ value }: { value: HealthClass }) {
  return <Badge tone={HEALTH_TONES[value] ?? 'neutral'}>{HEALTH_LABELS[value] ?? value}</Badge>
}

/** Nota 0–100 com a classe. -1 = sem nota: mostra só o rótulo, nunca zero. */
export function HealthScore({ score, value }: { score: number; value: HealthClass }) {
  if (score < 0) return <HealthBadge value={value} />
  return (
    <span className="row">
      <strong className="health-score">{score}</strong>
      <HealthBadge value={value} />
    </span>
  )
}

/** Variação contra o período anterior, em texto ("+12%", "novo", "igual"). */
export function variation(current: number, previous: number): { text: string; tone?: 'ok' | 'warn' | 'danger' } {
  if (previous <= 0) return current > 0 ? { text: 'sem uso no período anterior', tone: 'ok' } : { text: 'sem uso nos dois períodos' }
  const f = (current - previous) / previous
  if (Math.abs(f) < 0.005) return { text: 'igual ao período anterior' }
  const sign = f > 0 ? '+' : ''
  return { text: `${sign}${formatPercent(f)} vs. período anterior`, tone: f > 0 ? 'ok' : f <= -0.3 ? 'danger' : 'warn' }
}

/** Variação curta para célula de tabela. */
export function variationShort(current: number, previous: number): string {
  if (previous <= 0) return current > 0 ? 'novo' : '—'
  const f = (current - previous) / previous
  return `${f > 0 ? '+' : ''}${formatPercent(f)}`
}
