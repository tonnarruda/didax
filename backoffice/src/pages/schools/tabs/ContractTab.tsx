import { Link } from 'react-router-dom'
import { schoolOpsApi } from '@/api/schoolOps'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { ApiError } from '@/services/errors'
import { Badge, Card, EmptyState, ErrorState, Kpi, KpiGrid, LoadingState } from '@/ui'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { FinanceBadge } from '../../shared/labels'
import { PACKAGES } from '../profile'
import { CONTRACT_STATUS_LABELS } from '../labels'

/** Aba Contrato: resumo. Detalhe e edição ficam em Planos e contratos. */
export function ContractTab({ school }: { school: School }) {
  const state = useAsync(() => schoolOpsApi.contract(school.id).catch((e) => (e instanceof ApiError && e.status === 404 ? null : Promise.reject(e))), [school.id])
  const link = (
    <Link to={`/contratos/escola/${encodeURIComponent(school.id)}`} className="btn btn--secondary btn--sm">
      Abrir contrato completo
    </Link>
  )
  if (state.error) return <ErrorState message={state.error} onRetry={state.reload} />
  if (state.data === undefined) return <LoadingState />
  const v = state.data
  const c = v?.current
  if (!c) {
    return (
      <Card title="Contrato" actions={link}>
        <EmptyState title="Sem contrato vigente" message="Cadastre o contrato em Planos e contratos." />
      </Card>
    )
  }
  const statusLabel = v.expired ? 'Vencido' : CONTRACT_STATUS_LABELS[c.status] ?? c.status
  return (
    <div className="stack">
      <KpiGrid>
        <Kpi label="Mensalidade" value={formatCents(c.monthly_cents)} />
        <Kpi label="Contratado" value={formatCents(v.summary.contracted_cents)} />
        <Kpi label="Recebido" value={formatCents(v.summary.received_cents)} />
        <Kpi label="Em atraso" value={formatCents(v.summary.overdue_cents)} tone={v.summary.overdue_cents > 0 ? 'danger' : undefined} />
      </KpiGrid>
      <Card title={`Contrato v${c.version}`} actions={link}>
        <dl className="dl">
          <dt>Status</dt>
          <dd>
            <span className="row">
              <Badge tone={v.expired ? 'danger' : c.status === 'vigente' ? 'ok' : 'neutral'}>{statusLabel}</Badge>
              {v.expiring && !v.expired && <Badge tone="warn">Vence em breve</Badge>}
            </span>
          </dd>
          <dt>Vigência</dt>
          <dd>
            {formatDate(c.starts_on)} a {formatDate(c.ends_on)}
          </dd>
          <dt>Plano</dt>
          <dd>{c.level_label || PACKAGES.find((p) => p.id === c.package)?.label || c.package || '—'}</dd>
          <dt>Alunos</dt>
          <dd>
            {c.students ? formatNumber(c.students) : '—'} contratados · {formatNumber(v.active_students)} ativos
          </dd>
          <dt>Professores</dt>
          <dd>Ilimitados</dd>
          <dt>Dia de cobrança</dt>
          <dd>{c.billing_day || '—'}</dd>
          <dt>Financeiro</dt>
          <dd>
            <FinanceBadge value={v.finance} />
          </dd>
        </dl>
      </Card>
    </div>
  )
}
