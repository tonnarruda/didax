import { useState } from 'react'
import { contractOpsApi, type Charge, type ContractView, type LedgerEntry } from '@/api/contractOps'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Button, Card, ConfirmDialog, DataTable, Kpi, KpiGrid, useToast, type Column } from '@/ui'
import { formatCents, formatDate, formatDateTime } from '@/utils/format'
import { ChargeStatusBadge, ENTRY_KIND, EntryStatusBadge } from '../labels'
import { monthShort } from '../money'
import { AdjustmentDialog } from './AdjustmentDialog'
import { PaymentDialog } from './PaymentDialog'
import '../finance.css'

/**
 * Mensalidades e livro de pagamentos de uma escola (SPEC-026, RF-006).
 * Usado na página do contrato e na gaveta de Cobranças. Edição exige
 * financeiro.editar.
 */
export function LedgerPanel({ view, onChange, focusChargeId, compact }: { view: ContractView; onChange: (v: ContractView) => void; focusChargeId?: string; compact?: boolean }) {
  const canEdit = useCan('financeiro.editar')
  const toast = useToast()
  const [paying, setPaying] = useState(false)
  const [adjusting, setAdjusting] = useState<Charge | null>(null)
  const [reversing, setReversing] = useState<LedgerEntry | null>(null)
  const [busy, setBusy] = useState(false)
  const s = view.summary
  const hasOpen = view.charges.some((c) => c.status !== 'cancelada' && c.balance_cents > 0)
  const byId = new Map(view.charges.map((c) => [c.id, c]))

  const chargeColumns: Column<Charge>[] = [
    {
      key: 'period', header: 'Competência', primary: true, sort: (c) => c.period, csv: (c) => c.period,
      render: (c) => (
        <>
          <span className="cell-title">{monthShort(c.period)}</span>
          {c.id === focusChargeId && <span className="cell-sub">Selecionada</span>}
          {c.previous_price && <span className="cell-sub">Valor anterior à alteração do contrato</span>}
          {c.status === 'cancelada' && c.cancel_reason && <span className="cell-sub">{c.cancel_reason}</span>}
        </>
      ),
    },
    { key: 'due', header: 'Vencimento', sort: (c) => c.due_on, csv: (c) => c.due_on, render: (c) => formatDate(c.due_on) },
    { key: 'gross', header: 'Valor bruto', align: 'right', csv: (c) => (c.amount_cents / 100).toFixed(2), render: (c) => formatCents(c.amount_cents), hideOnMobile: true },
    { key: 'discount', header: 'Desconto', align: 'right', csv: (c) => (c.adjusted_cents / 100).toFixed(2), render: (c) => (c.adjusted_cents ? formatCents(c.adjusted_cents) : '—'), hideOnMobile: true },
    { key: 'net', header: 'Líquido', align: 'right', csv: (c) => ((c.amount_cents - c.adjusted_cents) / 100).toFixed(2), render: (c) => formatCents(c.amount_cents - c.adjusted_cents) },
    { key: 'paid', header: 'Pago', align: 'right', csv: (c) => (c.paid_cents / 100).toFixed(2), render: (c) => formatCents(c.paid_cents), hideOnMobile: true },
    { key: 'balance', header: 'Saldo', align: 'right', sort: (c) => c.balance_cents, csv: (c) => (c.balance_cents / 100).toFixed(2), render: (c) => formatCents(c.balance_cents) },
    { key: 'status', header: 'Situação', csv: (c) => c.status, render: (c) => <ChargeStatusBadge status={c.status} partial={c.partial} /> },
  ]
  if (canEdit)
    chargeColumns.push({
      key: 'actions', header: 'Ações',
      render: (c) =>
        c.status !== 'cancelada' && c.balance_cents > 0 ? (
          <Button size="sm" variant="ghost" onClick={() => setAdjusting(c)}>
            Desconto
          </Button>
        ) : null,
    })

  const entryColumns: Column<LedgerEntry>[] = [
    { key: 'on', header: 'Data', primary: true, sort: (e) => e.paid_on, csv: (e) => e.paid_on, render: (e) => <span className="cell-title">{formatDate(e.paid_on)}</span> },
    { key: 'kind', header: 'Tipo', csv: (e) => ENTRY_KIND[e.kind] ?? e.kind, render: (e) => ENTRY_KIND[e.kind] ?? e.kind },
    { key: 'amount', header: 'Valor', align: 'right', csv: (e) => (e.amount_cents / 100).toFixed(2), render: (e) => (e.kind === 'marco' ? '—' : formatCents(e.amount_cents)) },
    {
      key: 'months', header: 'Mensalidades', hideOnMobile: true,
      render: (e) => {
        const ids = e.allocations.length ? e.allocations.map((a) => a.charge_id) : e.charge_id ? [e.charge_id] : []
        return ids.flatMap((id) => (byId.has(id) ? [monthShort(byId.get(id)!.period)] : [])).join(', ') || '—'
      },
    },
    { key: 'note', header: 'Origem / motivo', csv: (e) => e.note, render: (e) => <span className="ledger-note">{e.note || '—'}</span> },
    { key: 'status', header: 'Situação', csv: (e) => (e.reversed ? 'Estornado' : ''), render: (e) => <EntryStatusBadge entry={e} /> },
    { key: 'by', header: 'Registrado', hideOnMobile: true, csv: (e) => e.created_by, render: (e) => <span className="cell-sub">{formatDateTime(e.created_at)} · {e.created_by || 'sistema'}</span> },
  ]
  if (canEdit)
    entryColumns.push({
      key: 'actions', header: 'Ações',
      render: (e) =>
        !e.reversed && (e.kind === 'pagamento' || e.kind === 'ajuste') ? (
          <Button size="sm" variant="ghost" onClick={() => setReversing(e)}>
            Estornar
          </Button>
        ) : null,
    })

  async function reverse() {
    if (!reversing) return
    setBusy(true)
    try {
      const v =
        reversing.kind === 'pagamento'
          ? await contractOpsApi.reversePayment(view.school_id, reversing.id, view.ledger_version)
          : await contractOpsApi.reverseAdjustment(view.school_id, reversing.id, view.ledger_version)
      toast.success(reversing.kind === 'pagamento' ? 'Pagamento estornado.' : 'Desconto estornado.')
      onChange(v)
      setReversing(null)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const entries = view.entries

  return (
    <div className="stack">
      {!compact && (
        <KpiGrid>
          <Kpi label="Contratado" value={formatCents(s.contracted_cents)} hint="Soma das mensalidades não canceladas" />
          <Kpi label="Recebido" value={formatCents(s.received_cents)} />
          <Kpi label="A receber" value={formatCents(s.to_receive_cents)} />
          <Kpi label="Em atraso" value={formatCents(s.overdue_cents)} tone={s.overdue_cents > 0 ? 'danger' : undefined} />
        </KpiGrid>
      )}
      <Card
        title="Mensalidades"
        subtitle="Cobrança registrada manualmente; processamento automático e emissão fiscal ficam fora do escopo."
        actions={
          canEdit &&
          hasOpen && (
            <Button variant="primary" onClick={() => setPaying(true)}>
              Registrar pagamento
            </Button>
          )
        }
      >
        <DataTable
          columns={chargeColumns}
          rows={[...view.charges].sort((a, b) => a.period.localeCompare(b.period))}
          rowKey={(c) => c.id}
          emptyTitle="Nenhuma mensalidade"
          emptyMessage="As mensalidades são criadas quando o contrato é cadastrado."
          exportName={compact ? undefined : `mensalidades-${view.school_id}`}
          pageSize={compact ? 12 : 24}
        />
      </Card>
      <Card title="Histórico financeiro" subtitle="Pagamentos, descontos e estornos. Nada é apagado: o estorno fica registrado.">
        <DataTable
          columns={entryColumns}
          rows={[...entries].sort((a, b) => b.created_at.localeCompare(a.created_at))}
          rowKey={(e) => e.id}
          emptyTitle="Nenhum pagamento registrado"
          pageSize={10}
        />
      </Card>
      {paying && <PaymentDialog view={view} focusChargeId={focusChargeId} onClose={() => setPaying(false)} onSaved={onChange} />}
      {adjusting && <AdjustmentDialog view={view} charge={adjusting} onClose={() => setAdjusting(null)} onSaved={onChange} />}
      {reversing && (
        <ConfirmDialog
          danger
          title={reversing.kind === 'pagamento' ? 'Estornar pagamento' : 'Estornar desconto'}
          message={
            <>
              <p>
                {ENTRY_KIND[reversing.kind]} de {formatCents(reversing.amount_cents)} em {formatDate(reversing.paid_on)}
                {reversing.note ? ` (${reversing.note})` : ''}.
              </p>
              <p>O valor volta a ficar em aberto nas mensalidades e o lançamento aparece como Estornado no histórico. Esta operação não pode ser desfeita.</p>
            </>
          }
          confirmLabel="Estornar"
          busy={busy}
          onClose={() => setReversing(null)}
          onConfirm={() => void reverse()}
        />
      )}
    </div>
  )
}
