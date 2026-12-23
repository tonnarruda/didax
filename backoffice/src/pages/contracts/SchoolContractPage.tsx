import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { commercialApi } from '@/api/commercial'
import { FINANCE_LABELS } from '@/api/schools'
import { contractOpsApi, type AIReserve, type Contract, type ContractView } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Async, Badge, Button, Card, DataTable, EmptyState, ErrorState, Kpi, KpiGrid, LoadingState, PageHeader } from '@/ui'
import { formatCents, formatDate, formatDateTime, formatMicroUSD, formatNumber } from '@/utils/format'
import { CONTRACT_VERSION_STATUS } from '../finance/labels'
import { LedgerPanel } from '../finance/ledger/LedgerPanel'
import { AIBudgetCard } from './AIBudgetCard'
import { BillableCountsCard } from './BillableCountsCard'
import { EditContractForm, EndContractForm, RegisterContractForm, RenewContractForm } from './ContractForms'
import { ContractStatusBadge, MODE_LABEL, packageLabel } from './labels'

type Action = 'register' | 'edit' | 'end' | 'renew' | null

/**
 * Contrato da escola (RF-005, SPEC-024/026): uma fonte só. O resumo do
 * topo (valor, alunos, vigência, financeiro), o contrato vigente com as
 * condições, as versões e as mensalidades. Plano e alunos licenciados vêm do
 * contrato (DIDAX-COM-002).
 */
export function SchoolContractPage() {
  const { schoolId = '' } = useParams()
  const canFinance = useCan('financeiro.ler')
  const canEdit = useCan('contratos.editar')
  const row = useAsync(() => commercialApi.contracts().then((r) => r.items.find((x) => x.school_id === schoolId) ?? null), [schoolId])
  const view = useAsync(() => contractOpsApi.contract(schoolId), [schoolId])
  const [action, setAction] = useState<Action>(null)

  if (row.error && !row.data) return <ErrorState message={row.error} onRetry={row.reload} />
  if (row.data === undefined) return <LoadingState />
  const r = row.data
  const name = r?.school_name ?? schoolId
  const v = view.data
  const c = v?.current ?? null
  const onSaved = (nv: ContractView) => {
    view.setData(nv)
    row.reload()
  }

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
        actions={
          canEdit &&
          v &&
          (c ? (
            <>
              <Button onClick={() => setAction('edit')}>Editar contrato</Button>
              {v.can_renew && <Button onClick={() => setAction('renew')}>Renovar</Button>}
              <Button variant="ghost" onClick={() => setAction('end')}>
                Encerrar contrato
              </Button>
            </>
          ) : (
            <Button variant="primary" onClick={() => setAction('register')}>
              Cadastrar contrato
            </Button>
          ))
        }
      />
      <Async state={view}>
        {(v) => (
          <div className="stack">
            {v.current ? <Summary view={v} c={v.current} /> : (
              <Card>
                <EmptyState
                  title="Escola sem contrato vigente"
                  message={canEdit ? 'Gere o contrato a partir de uma proposta aceita (Propostas) ou cadastre direto, se o cliente fechou fora do sistema.' : undefined}
                />
              </Card>
            )}
            {v.current && (
              <Card title="Condições do contrato" subtitle={`Versão ${v.current.version} · criada em ${formatDateTime(v.current.created_at)}`}>
                <ContractDetails c={v.current} reserve={v.ai_reserve} />
              </Card>
            )}
            {v.current && <BillableCountsCard schoolId={schoolId} contract={v.current} canEdit={canEdit} onChanged={onSaved} />}
            {v.current && <AIBudgetCard schoolId={schoolId} canEdit={canEdit} notApplicable={v.ai_reserve?.monthly_cents === 0} />}
            {canFinance ? <LedgerPanel view={v} onChange={onSaved} /> : <p className="muted small">Mensalidades e pagamentos ficam no Financeiro (sem acesso para o seu perfil).</p>}
            {v.versions.length > 1 && <Versions versions={v.versions} />}
          </div>
        )}
      </Async>
      {v && action === 'register' && <RegisterContractForm view={v} onClose={() => setAction(null)} onSaved={onSaved} />}
      {v && c && action === 'edit' && <EditContractForm view={v} onClose={() => setAction(null)} onSaved={onSaved} contract={c} />}
      {v && c && action === 'end' && <EndContractForm view={v} onClose={() => setAction(null)} onSaved={onSaved} contract={c} />}
      {v && c && action === 'renew' && <RenewContractForm view={v} onClose={() => setAction(null)} onSaved={onSaved} contract={c} />}
    </>
  )
}

/** Resumo do topo: o que se cobra, de quantos alunos, até quando e como está o pagamento. */
function Summary({ view: v, c }: { view: ContractView; c: Contract }) {
  const over = c.students > 0 && v.active_students > c.students
  const annual = c.annual_cents > 0
  const finance = v.finance === 'em_atraso' ? 'danger' : v.finance === 'em_dia' ? 'ok' : undefined
  return (
    <div className="stack">
      {v.expired && <p className="notice notice--danger">O contrato venceu em {formatDate(c.ends_on)}. Renove ou encerre.</p>}
      {!v.expired && v.expiring && <p className="notice notice--warn">O contrato vence em {formatDate(c.ends_on)}: já pode renovar.</p>}
      {v.divergences.length > 0 && (
        <div className="notice notice--warn">
          <p>O cadastro da escola diverge do contrato:</p>
          <ul className="ledger-preview">
            {v.divergences.map((d) => (
              <li key={d.field}>
                {DIVERGENCE_LABELS[d.field] ?? d.field}: contrato {d.contract}, escola {d.school}
              </li>
            ))}
          </ul>
        </div>
      )}
      <KpiGrid>
        <Kpi
          label={annual ? 'Valor anual' : 'Mensalidade'}
          value={formatCents(annual ? c.annual_cents : c.monthly_cents)}
          hint={c.mode === 'por_aluno' ? `${formatCents(c.student_price_cents)} por aluno · mínimo ${formatCents(c.minimum_cents)}` : 'Valor fechado'}
        />
        <Kpi
          label="Alunos"
          value={c.students ? formatNumber(c.students) : '—'}
          hint={over ? `${formatNumber(v.active_students)} ativos hoje: acima do contratado` : `${formatNumber(v.active_students)} ativos hoje`}
          tone={over ? 'warn' : undefined}
        />
        <Kpi label="Vigência até" value={formatDate(c.ends_on)} hint={`Desde ${formatDate(c.starts_on)} · vencimento dia ${c.billing_day}`} tone={v.expired ? 'danger' : v.expiring ? 'warn' : undefined} />
        <Kpi label="Financeiro" value={FINANCE_LABELS[v.finance] ?? v.finance} hint={v.summary.overdue_cents > 0 ? `${formatCents(v.summary.overdue_cents)} em atraso` : `${formatCents(v.summary.received_cents)} recebidos`} tone={finance} />
      </KpiGrid>
    </div>
  )
}

/** Campos que o backend compara entre contrato e cadastro da escola. */
export const DIVERGENCE_LABELS: Record<string, string> = {
  alunos: 'Alunos ativos acima dos contratados',
  limite_professores: 'Limite de professores (o contrato libera ilimitados)',
  modulos: 'Módulos do nível',
}

function ContractDetails({ c, reserve }: { c: Contract; reserve: AIReserve | null }) {
  const perStudent = c.mode === 'por_aluno'
  return (
    <dl className="dl">
      <dt>Plano</dt>
      <dd>
        {c.level_label || packageLabel(c.package)} · {MODE_LABEL[c.mode] ?? c.mode}
        <span className="cell-sub">
          Professores ilimitados.{' '}
          {(c.modules ?? []).some((m) => m === 'producao_textual' || m === 'redacao_enem')
            ? 'As correções do Letramento são pagas em pacotes.'
            : 'Letramento é vendido à parte, em pacotes de correções.'}
        </span>
      </dd>
      {perStudent && (
        <>
          <dt>Preço por aluno</dt>
          <dd>
            {formatCents(c.student_price_cents)}/mês · mínimo {formatCents(c.minimum_cents)}/mês
          </dd>
        </>
      )}
      <dt>Pagamento</dt>
      <dd>{c.upfront_discount_pct > 0 ? `Anual à vista, com ${c.upfront_discount_pct}% de desconto` : c.annual_cents > 0 ? 'Anual' : 'Mensal'}</dd>
      <dt>Implantação</dt>
      <dd>{c.setup_fee_cents > 0 ? `${formatCents(c.setup_fee_cents)}, somada à 1ª mensalidade` : c.pilot_months > 0 ? 'Isenta (escola-piloto)' : 'Sem implantação'}</dd>
      {c.pilot_months > 0 && (
        <>
          <dt>Escola-piloto</dt>
          <dd>
            {c.pilot_months} primeiros meses com {c.pilot_discount_pct}% de desconto
          </dd>
        </>
      )}
      {c.discount_approved_by && (
        <>
          <dt>Desconto estratégico</dt>
          <dd>Aprovado por {c.discount_approved_by}</dd>
        </>
      )}
      <dt>Responsável comercial</dt>
      <dd>
        {c.sales_rep || '—'}
        <span className="cell-sub">
          {c.commission_pct > 0 && c.commission_months > 0
            ? `Comissão de ${c.commission_pct}% do recebido nas ${c.commission_months} primeiras mensalidades (sem implantação e impostos).`
            : c.renewed_from
              ? 'Renovação: sem comissão.'
              : 'Sem comissão.'}
        </span>
      </dd>
      <dt>Vigência</dt>
      <dd>
        {formatDate(c.starts_on)} a {formatDate(c.ends_on)} ({formatNumber(c.months)} meses)
      </dd>
      <dt>Reserva de IA (Anthropic)</dt>
      <dd>
        {reserve && reserve.monthly_cents === 0 ? (
          <span className="muted">Sem reserva nem franquia: o plano não tem recurso que gaste IA da franquia (o Letramento é pago pelo pacote).</span>
        ) : reserve ? (
          <>
            <span className="strong">
              {formatMicroUSD(reserve.monthly_micro_usd)}/mês ({formatCents(reserve.monthly_cents)}) · {formatMicroUSD(reserve.term_micro_usd)} na vigência
            </span>
            <span className="cell-sub">
              Uso pesado: {formatNumber(reserve.students)} alunos × {formatCents(reserve.correction_cents / Math.max(reserve.students, 1))} de correção +{' '}
              {formatNumber(reserve.teachers_estimated)} professores estimados × {formatCents(reserve.planning_cents / Math.max(reserve.teachers_estimated, 1))} de
              planejamento. Interno: a escola não vê. Letramento fora (pago pelo pacote).
            </span>
          </>
        ) : (
          <span className="muted">Sem estimativa: o contrato não tem alunos (valor fechado).</span>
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
      {c.notes && (
        <>
          <dt>Observações</dt>
          <dd className="pre">{c.notes}</dd>
        </>
      )}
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
          { key: 'students', header: 'Alunos', align: 'right', render: (c) => (c.students ? formatNumber(c.students) : '—'), hideOnMobile: true },
          { key: 'by', header: 'Criada', render: (c) => <span className="cell-sub">{formatDateTime(c.created_at)} · {c.created_by || 'sistema'}</span>, hideOnMobile: true },
        ]}
      />
    </Card>
  )
}
