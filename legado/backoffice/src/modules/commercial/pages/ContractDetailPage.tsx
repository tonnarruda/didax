import { useCallback, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router-dom'
import { Button, Card, ConfirmDialog, EmptyState, ErrorState, LoadingState, MetricCard, PageHeader, Tabs } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCents, formatDate, formatNumber, formatUSD, formatUSDFine } from '@/utils/format'
import { AdjustmentForm } from '../components/AdjustmentForm'
import { ChargesTable } from '../components/ChargesTable'
import { ContractTerms } from '../components/ContractTerms'
import { EditContractForm } from '../components/EditContractForm'
import { EndContractForm } from '../components/EndContractForm'
import { EntriesTable } from '../components/EntriesTable'
import { PaymentForm } from '../components/PaymentForm'
import { RegisterContractForm } from '../components/RegisterContractForm'
import { RenewContractForm } from '../components/RenewContractForm'
import { StatementDownload } from '../components/StatementDownload'
import { VersionsTable } from '../components/VersionsTable'
import { STALE_MESSAGE, useVersionedAction } from '../hooks/useContractAction'
import { commercialApi } from '../services/api'
import type { Charge, ContractView, LedgerEntry } from '../types'
import { ENTRY_KIND } from '../utils/labels'

type Mode = 'edit' | 'renew' | 'end' | 'payment' | 'register' | null

/** Contrato da escola: termos vigentes, mensalidades, recebimentos e histórico de versões. */
export function ContractDetailPage() {
  const { schoolId = '' } = useParams()
  const location = useLocation()
  const schoolName = (location.state as { schoolName?: string } | null)?.schoolName
  const { data: view, error, loading, reload, setData } = useAsync(() => commercialApi.contract(schoolId), [schoolId])
  const { run, busy, stale, clearStale } = useVersionedAction(reload)
  const [mode, setMode] = useState<Mode>(null)
  const [adjusting, setAdjusting] = useState<Charge | null>(null)
  const [reversing, setReversing] = useState<LedgerEntry | null>(null)
  const [tab, setTab] = useState('charges')

  const saved = useCallback(
    (v: ContractView) => {
      setData(v)
      setMode(null)
      setAdjusting(null)
      clearStale()
    },
    [setData, clearStale],
  )
  const cancel = () => {
    setMode(null)
    setAdjusting(null)
  }

  async function reverse() {
    if (!view || !reversing) return
    const e = reversing
    const fn = e.kind === 'pagamento' ? commercialApi.reversePayment : commercialApi.reverseAdjustment
    const v = await run(() => fn(view.school_id, e.id, view.ledger_version), `${ENTRY_KIND[e.kind]} estornado.`)
    setReversing(null)
    if (v) saved(v)
  }

  const header = (
    <PageHeader
      breadcrumb={<Link to="/comercial/contratos">Contratos</Link>}
      title={schoolName ? `Contrato · ${schoolName}` : 'Contrato da escola'}
      subtitle={
        <>
          Escola <code>{schoolId}</code> · <Link to={`/escolas/${encodeURIComponent(schoolId)}`}>ver escola</Link>
        </>
      }
    />
  )

  if (loading && !view)
    return (
      <>
        {header}
        <LoadingState />
      </>
    )
  if (error && !view)
    return (
      <>
        {header}
        <ErrorState message={error} onRetry={reload} />
      </>
    )
  if (!view) return null

  const c = view.current
  const formProps = { view, run, busy, onSaved: saved, onCancel: cancel }
  const last = view.versions.length ? [...view.versions].sort((a, b) => b.created_at.localeCompare(a.created_at))[0] : null

  return (
    <>
      {header}
      {stale && (
        <p className="notice" role="alert">
          {STALE_MESSAGE}
        </p>
      )}
      {view.divergences.length > 0 && (
        <div className="notice" role="status">
          <strong>A escola está diferente do contrato:</strong>
          <ul>
            {view.divergences.map((d) => (
              <li key={d.field}>
                {d.field}: contrato {d.contract}, escola {d.school}
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className="grid grid--metrics">
        <MetricCard label="Receita contratada" value={formatCents(view.summary.contracted_cents)} hint="soma das mensalidades do contrato" />
        <MetricCard label="Recebido" value={formatCents(view.summary.received_cents)} hint="pagamentos registrados" />
        <MetricCard label="A receber" value={formatCents(view.summary.to_receive_cents)} />
        <MetricCard label="Vencido em aberto" value={formatCents(view.summary.overdue_cents)} />
      </div>

      {c && c.franchise > 0 && (
        <>
          <h3 className="section-title">Custo de IA de referência na Anthropic</h3>
          <div className="grid grid--metrics">
            <MetricCard
              label="Por mês"
              estimated
              value={formatUSD(c.ai_reference_monthly_micro_usd / 1e6)}
              hint={`${formatNumber(c.franchise)} créditos × ${formatUSDFine(c.ai_reference_per_credit_micro_usd / 1e6)} por crédito`}
            />
            <MetricCard
              label="No contrato inteiro"
              estimated
              value={formatUSD(c.ai_reference_total_micro_usd / 1e6)}
              hint={`${c.months} ${c.months === 1 ? 'mês' : 'meses'} de vigência`}
            />
          </div>
          <p className="muted">
            É o teto que a franquia pode consumir, pelo custo de referência por crédito, não o gasto medido. A conta da Anthropic é uma só para
            todas as escolas: o valor a aportar está em Financeiro e Custos › Consumo de IA, no saldo da conta.
          </p>
        </>
      )}

      {c ? (
        <Card
          title="Termos vigentes"
          actions={
            <>
              <Button onClick={() => setMode('edit')} disabled={mode === 'edit'}>
                Editar
              </Button>
              {view.can_renew && (
                <Button onClick={() => setMode('renew')} disabled={mode === 'renew'}>
                  Renovar
                </Button>
              )}
              <Button variant="primary" onClick={() => setMode('payment')} disabled={mode === 'payment'}>
                Registrar pagamento
              </Button>
              <Button variant="danger" onClick={() => setMode('end')} disabled={mode === 'end'}>
                Encerrar
              </Button>
            </>
          }
        >
          <ContractTerms contract={c} view={view} />
        </Card>
      ) : (
        <Card title="Sem contrato vigente">
          <EmptyState
            title={last ? 'Esta escola não tem contrato vigente' : 'Esta escola ainda não tem contrato'}
            message={
              last?.status === 'encerrado'
                ? `O contrato foi encerrado em ${formatDate(last.ended_on)} (${last.end_reason}). As mensalidades até o encerramento continuam abaixo.`
                : 'Cliente que fechou fora do sistema: cadastre o contrato aqui. Venda que passou por proposta: aplique a proposta aceita em Planos e preços.'
            }
            action={
              mode !== 'register' && (
                <Button variant="primary" onClick={() => setMode('register')}>
                  Cadastrar contrato
                </Button>
              )
            }
          />
          {view.charges.some((ch) => ch.balance_cents > 0 && ch.status !== 'cancelada') && (
            <div className="form-actions">
              <Button onClick={() => setMode('payment')}>Registrar pagamento</Button>
            </div>
          )}
        </Card>
      )}

      {mode === 'edit' && c && <EditContractForm {...formProps} contract={c} />}
      {mode === 'renew' && c && <RenewContractForm {...formProps} contract={c} />}
      {mode === 'end' && c && <EndContractForm {...formProps} contract={c} />}
      {mode === 'payment' && <PaymentForm {...formProps} />}
      {mode === 'register' && <RegisterContractForm {...formProps} />}
      {adjusting && <AdjustmentForm {...formProps} charge={adjusting} />}

      <Tabs
        tabs={[
          { id: 'charges', label: `Mensalidades (${view.charges.length})` },
          { id: 'entries', label: `Pagamentos e ajustes (${view.entries.length})` },
          { id: 'versions', label: `Histórico de versões (${view.versions.length})` },
          { id: 'statement', label: 'Extrato' },
        ]}
        active={tab}
        onChange={setTab}
      >
        {tab === 'charges' && <ChargesTable charges={view.charges} onAdjust={(ch) => (setMode(null), setAdjusting(ch))} />}
        {tab === 'entries' && <EntriesTable entries={view.entries} charges={view.charges} onReverse={setReversing} />}
        {tab === 'versions' && <VersionsTable versions={view.versions} />}
        {tab === 'statement' && (
          <>
            <p className="muted">Extrato de créditos de IA da escola no mês, em CSV (abre no Excel).</p>
            <StatementDownload schoolId={view.school_id} />
          </>
        )}
      </Tabs>

      <ConfirmDialog
        open={!!reversing}
        danger
        title={reversing?.kind === 'pagamento' ? 'Estornar este pagamento?' : 'Estornar este desconto?'}
        message={
          reversing
            ? `${ENTRY_KIND[reversing.kind]} de ${formatCents(reversing.amount_cents)} (${formatDate(reversing.paid_on || reversing.created_at)}) será estornado. As mensalidades voltam a ter o saldo de antes. O estorno fica registrado.`
            : ''
        }
        confirmLabel="Estornar"
        busy={busy}
        onConfirm={reverse}
        onCancel={() => setReversing(null)}
      />
    </>
  )
}
