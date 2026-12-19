import { Link } from 'react-router-dom'
import { Card, DataTable, EmptyState, ErrorState, LoadingState, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { schoolsApi } from '../services/api'
import type { Contract } from '../types'
import { CONTRACT_STATUS, DIVERGENCE_LABEL, FINANCE, MODULE_LABEL, lookup } from '../utils/labels'

const versionColumns: Column<Contract>[] = [
  { key: 'version', header: 'Versão', render: (c) => `v${c.version}` },
  { key: 'period', header: 'Vigência', render: (c) => `${formatDate(c.starts_on)} a ${formatDate(c.ends_on)}` },
  { key: 'value', header: 'Valor', align: 'right', render: (c) => (c.annual_cents > 0 ? `${formatCents(c.annual_cents)}/ano` : `${formatCents(c.monthly_cents)}/mês`) },
  { key: 'status', header: 'Situação', render: (c) => CONTRACT_STATUS[c.status] ?? c.status },
  { key: 'created', header: 'Registrado em', render: (c) => formatDate(c.created_at) },
]

/**
 * Aba Contrato (somente leitura): contrato vigente e versões. Alterar,
 * renovar e encerrar ficam no módulo Comercial.
 */
export function ContractTab({ schoolId }: { schoolId: string }) {
  const { data, error, loading, reload } = useAsync(() => schoolsApi.contract(schoolId), [schoolId])
  if (loading && !data) return <LoadingState />
  if (error || !data) return <ErrorState message={error} onRetry={reload} />

  const c = data.current
  const fin = lookup(FINANCE, data.finance)
  const manage = (
    <Link to={`/comercial/contratos/${schoolId}`} className="btn btn--secondary">
      Abrir no Comercial
    </Link>
  )
  if (!c) {
    return (
      <Card title="Contrato vigente" actions={manage}>
        <EmptyState title="Sem contrato vigente" message="Cadastre ou aplique uma proposta no módulo Comercial." />
      </Card>
    )
  }
  return (
    <>
      <Card
        title={
          <>
            Contrato vigente (v{c.version}){' '}
            {data.expired ? <StatusBadge tone="danger">Vencido</StatusBadge> : data.expiring ? <StatusBadge tone="warn">Vencendo</StatusBadge> : null}
          </>
        }
        actions={manage}
      >
        <dl className="dl">
          <div>
            <dt>Vigência</dt>
            <dd>
              {formatDate(c.starts_on)} a {formatDate(c.ends_on)}
            </dd>
          </div>
          <div>
            <dt>Pacote</dt>
            <dd>
              {c.package ? `DIDAX ${MODULE_LABEL[c.package] ?? c.package}` : '—'}
              {c.fluency ? ' + Letramento' : ''}
            </dd>
          </div>
          <div>
            <dt>Vagas de professor</dt>
            <dd>{formatNumber(c.teachers)}</dd>
          </div>
          <div>
            <dt>Créditos de IA</dt>
            <dd>
              {formatNumber(c.credits_per_teacher)} por professor · {formatNumber(c.franchise)} por mês
            </dd>
          </div>
          <div>
            <dt>Valor</dt>
            <dd>{c.annual_cents > 0 ? `${formatCents(c.annual_cents)} por ano` : `${formatCents(c.monthly_cents)} por mês`}</dd>
          </div>
          <div>
            <dt>Vencimento</dt>
            <dd>todo dia {c.billing_day}</dd>
          </div>
          <div>
            <dt>Situação financeira</dt>
            <dd>
              <StatusBadge tone={fin.tone}>{fin.label}</StatusBadge>
            </dd>
          </div>
          {c.notes && (
            <div>
              <dt>Observações</dt>
              <dd>{c.notes}</dd>
            </div>
          )}
        </dl>
      </Card>
      {data.divergences?.length > 0 && (
        <div className="notice" role="note">
          <strong>A escola está diferente do contrato:</strong>
          <ul>
            {data.divergences.map((d) => (
              <li key={d.field}>
                {DIVERGENCE_LABEL[d.field] ?? d.field}: contrato {d.contract}, escola {d.school}
              </li>
            ))}
          </ul>
        </div>
      )}
      <Card title="Versões do contrato">
        <DataTable columns={versionColumns} rows={data.versions ?? []} rowKey={(v) => v.id + v.version} empty="Nenhuma versão." />
      </Card>
    </>
  )
}
