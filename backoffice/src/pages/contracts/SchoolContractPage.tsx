import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { commercialApi, type ContractRow } from '@/api/commercial'
import { contractOpsApi, type Contract, type ContractView } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Async, Badge, Button, Card, DataTable, EmptyState, ErrorState, Kpi, KpiGrid, LoadingState, Meter, PageHeader } from '@/ui'
import { formatCents, formatDate, formatDateTime, formatMicroUSD, formatMicroUSDUnit, formatNumber, microUSDToCents } from '@/utils/format'
import { CONTRACT_VERSION_STATUS } from '../finance/labels'
import { LedgerPanel } from '../finance/ledger/LedgerPanel'
import { EditContractForm, EndContractForm, RegisterContractForm, RenewContractForm } from './ContractForms'
import { ContractStatusBadge, LETRAMENTO_LABEL, MODE_LABEL, packageLabel } from './labels'
import { TermsCard } from './TermsCard'

type Action = 'register' | 'edit' | 'end' | 'renew' | null

/**
 * Contrato da escola (RF-005): termos 2.0, licenciamento, contrato vigente
 * (SPEC-024) com versões e ações, e mensalidades (SPEC-026).
 */
export function SchoolContractPage() {
  const { schoolId = '' } = useParams()
  const canFinance = useCan('financeiro.ler')
  const row = useAsync(() => commercialApi.contracts().then((r) => r.items.find((x) => x.school_id === schoolId) ?? null), [schoolId])
  const view = useAsync(() => contractOpsApi.contract(schoolId), [schoolId])
  const terms = useAsync(() => commercialApi.terms(schoolId), [schoolId])
  const plans = useAsync(() => commercialApi.plans().then((r) => r.items), [])

  if (row.error && !row.data) return <ErrorState message={row.error} onRetry={row.reload} />
  if (row.data === undefined) return <LoadingState />
  const r = row.data
  const name = r?.school_name ?? schoolId

  return (
    <>
      <PageHeader
        back={{ to: '/contratos', label: 'Contratos' }}
        title={
          <span className="row">
            {name} {r && <ContractStatusBadge status={r.status} />}
          </span>
        }
        subtitle={
          r?.organization_id ? (
            <>
              Organização: <Link to={`/organizacoes/${encodeURIComponent(r.organization_id)}`}>{r.organization_name}</Link>
            </>
          ) : (
            'Escola sem organização'
          )
        }
      />
      <div className="stack">
        <div className="grid-2">
          {terms.error || plans.error ? (
            <Card title="Termos do contrato">
              <ErrorState
                message={terms.error || plans.error}
                onRetry={() => {
                  terms.reload()
                  plans.reload()
                }}
              />
            </Card>
          ) : terms.data && plans.data ? (
            <TermsCard
              schoolId={schoolId}
              terms={terms.data}
              plans={plans.data}
              onChange={(t) => {
                terms.setData(t)
                row.reload()
              }}
            />
          ) : (
            <Card title="Termos do contrato">
              <LoadingState />
            </Card>
          )}
          {r ? (
            <LicensingCard row={r} />
          ) : (
            <Card title="Licenciamento">
              <EmptyState title="Escola não encontrada na lista de contratos" />
            </Card>
          )}
        </div>
        <Async state={view}>
          {(v) => (
            <ContractSection
              view={v}
              onChange={(nv) => {
                view.setData(nv)
                row.reload()
              }}
              showLedger={canFinance}
            />
          )}
        </Async>
      </div>
    </>
  )
}

function LicensingCard({ row }: { row: ContractRow }) {
  const l = row.licensing
  const tone = l.over ? 'danger' : l.percent >= 90 ? 'warn' : 'ok'
  return (
    <Card title="Licenciamento" subtitle="Alunos licenciados no contrato × cadastrados × ativos.">
      <div className="stack">
        <KpiGrid>
          <Kpi label="Licenciados" value={l.licensed ? formatNumber(l.licensed) : '—'} />
          <Kpi label="Cadastrados" value={formatNumber(l.registered)} tone={l.over ? 'danger' : undefined} />
          <Kpi label="Ativos" value={formatNumber(l.active)} hint="Com conta ativa" />
          <Kpi label="Uso da licença" value={l.licensed ? `${l.percent}%` : '—'} tone={l.licensed ? tone : undefined} />
        </KpiGrid>
        {l.licensed > 0 && <Meter value={l.percent} tone={tone} label={`Uso da licença: ${l.percent}%`} />}
        {!l.licensed && <p className="muted">Defina os alunos licenciados nos termos do contrato para acompanhar o uso.</p>}
        {l.over && (
          <p className="notice notice--danger" role="alert">
            {formatNumber(l.registered - l.licensed)} aluno(s) acima da licença contratada. O sistema só alerta: bloqueio ou cobrança adicional dependem da política comercial.
          </p>
        )}
      </div>
    </Card>
  )
}

function ContractSection({ view: v, onChange, showLedger }: { view: ContractView; onChange: (v: ContractView) => void; showLedger: boolean }) {
  const canEdit = useCan('contratos.editar')
  const [action, setAction] = useState<Action>(null)
  const c = v.current
  const props = { view: v, onClose: () => setAction(null), onSaved: onChange }

  return (
    <>
      <Card
        title="Contrato vigente"
        subtitle={c ? `Versão ${c.version} · criada em ${formatDateTime(c.created_at)}` : undefined}
        actions={
          canEdit &&
          (c ? (
            <>
              <Button size="sm" onClick={() => setAction('edit')}>
                Editar
              </Button>
              {v.can_renew && (
                <Button size="sm" onClick={() => setAction('renew')}>
                  Renovar
                </Button>
              )}
              <Button size="sm" variant="danger" onClick={() => setAction('end')}>
                Encerrar
              </Button>
            </>
          ) : (
            <Button size="sm" variant="primary" onClick={() => setAction('register')}>
              Cadastrar contrato
            </Button>
          ))
        }
      >
        {c ? (
          <div className="stack">
            {v.expired && <p className="notice notice--danger">O contrato venceu em {formatDate(c.ends_on)}. Renove ou encerre.</p>}
            {!v.expired && v.expiring && <p className="notice notice--warn">O contrato vence em {formatDate(c.ends_on)}.</p>}
            {v.divergences.length > 0 && (
              <div className="notice notice--warn">
                <p>O cadastro da escola diverge do contrato:</p>
                <ul className="ledger-preview">
                  {v.divergences.map((d) => (
                    <li key={d.field}>
                      {d.field}: contrato {d.contract}, escola {d.school}
                    </li>
                  ))}
                </ul>
              </div>
            )}
            <ContractDetails c={c} view={v} />
          </div>
        ) : (
          <EmptyState title="Escola sem contrato vigente" message={canEdit ? 'Cadastre o contrato ou aplique uma proposta aceita.' : undefined} />
        )}
      </Card>
      {v.versions.length > 0 && <Versions versions={v.versions} />}
      {showLedger ? <LedgerPanel view={v} onChange={onChange} /> : <p className="muted small">Mensalidades e pagamentos ficam no Financeiro (sem acesso para o seu perfil).</p>}
      {action === 'register' && <RegisterContractForm {...props} />}
      {action === 'edit' && c && <EditContractForm {...props} contract={c} />}
      {action === 'end' && c && <EndContractForm {...props} contract={c} />}
      {action === 'renew' && c && <RenewContractForm {...props} contract={c} />}
    </>
  )
}

function ContractDetails({ c, view }: { c: Contract; view: ContractView }) {
  const st = CONTRACT_VERSION_STATUS[c.status]
  return (
    <dl className="dl">
      <dt>Situação</dt>
      <dd>
        <Badge tone={st?.tone}>{st?.label ?? c.status}</Badge>
      </dd>
      <dt>Forma de cobrança</dt>
      <dd>{MODE_LABEL[c.mode] ?? c.mode}</dd>
      <dt>Nível</dt>
      <dd>
        {packageLabel(c.package)}
        {c.fluency ? ` + ${LETRAMENTO_LABEL} (${formatNumber(c.letramento_teachers || c.teachers)} professores)` : ''}
      </dd>
      <dt>Valor negociado</dt>
      <dd className="strong">
        {formatCents(c.monthly_cents)}/mês{c.annual_cents > 0 ? ` · ${formatCents(c.annual_cents)}/ano` : ''}
      </dd>
      <dt>Vigência</dt>
      <dd>
        {formatDate(c.starts_on)} a {formatDate(c.ends_on)} ({formatNumber(c.months)} meses) · vencimento dia {c.billing_day}
      </dd>
      <dt>Vagas de professor</dt>
      <dd>{formatNumber(c.teachers)}</dd>
      <dt>Créditos de IA</dt>
      <dd>
        {formatNumber(c.credits_per_teacher)} por professor/mês · franquia {formatNumber(view.credits_monthly)}/mês
        {view.credits_monthly_next && view.credits_monthly_next !== view.credits_monthly ? ` (${formatNumber(view.credits_monthly_next)} a partir de ${view.credits_next_period})` : ''}
      </dd>
      <dt>IA reservada (referência)</dt>
      <dd>
        {c.ai_reference_monthly_micro_usd > 0 ? (
          <>
            <span className="strong">{formatMicroUSD(c.ai_reference_monthly_micro_usd)}/mês</span>
            {c.brl_per_usd_cents > 0 && ` (${formatCents(microUSDToCents(c.ai_reference_monthly_micro_usd, c.brl_per_usd_cents))} pelo câmbio do contrato)`}
            {' · '}
            {formatMicroUSD(c.ai_reference_total_micro_usd)} nos {formatNumber(c.months)} meses
            <span className="cell-sub">
              Franquia de {formatNumber(c.franchise)} créditos × {formatMicroUSDUnit(c.ai_reference_per_credit_micro_usd)} por crédito. É o teto de custo de IA que o contrato prevê, não cobrança.
            </span>
          </>
        ) : (
          '— (contrato sem franquia de créditos)'
        )}
      </dd>
      {c.ended_on && (
        <>
          <dt>Encerrado em</dt>
          <dd>
            {formatDate(c.ended_on)} · {c.end_reason}
          </dd>
        </>
      )}
      <dt>Condições comerciais</dt>
      <dd className="pre">{c.notes || '—'}</dd>
    </dl>
  )
}

function Versions({ versions }: { versions: Contract[] }) {
  return (
    <Card title="Versões do contrato" subtitle="Cada alteração ou renovação gera uma versão; o histórico não é apagado.">
      <DataTable
        rows={[...versions].sort((a, b) => b.version - a.version)}
        rowKey={(c) => c.id + c.version}
        pageSize={10}
        columns={[
          { key: 'v', header: 'Versão', primary: true, render: (c) => <span className="cell-title">v{c.version}</span> },
          { key: 'status', header: 'Situação', render: (c) => <Badge tone={CONTRACT_VERSION_STATUS[c.status]?.tone}>{CONTRACT_VERSION_STATUS[c.status]?.label ?? c.status}</Badge> },
          { key: 'monthly', header: 'Mensal', align: 'right', render: (c) => formatCents(c.monthly_cents) },
          { key: 'term', header: 'Vigência', render: (c) => `${formatDate(c.starts_on)} a ${formatDate(c.ends_on)}` },
          { key: 'teachers', header: 'Professores', align: 'right', render: (c) => formatNumber(c.teachers), hideOnMobile: true },
          { key: 'by', header: 'Criada', render: (c) => <span className="cell-sub">{formatDateTime(c.created_at)} · {c.created_by || 'sistema'}</span>, hideOnMobile: true },
        ]}
      />
    </Card>
  )
}
