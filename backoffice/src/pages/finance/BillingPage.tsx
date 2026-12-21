import { useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { commercialApi } from '@/api/commercial'
import { contractOpsApi, type BillingCharge } from '@/api/contractOps'
import { useAuth } from '@/auth/AuthProvider'
import { useAsync } from '@/hooks/useAsync'
import { can } from '@/permissions/permissions'
import { Async, DataTable, Kpi, KpiGrid, matches, Modal, SearchInput, SelectFilter, type Column } from '@/ui'
import { formatCents, formatDate, formatMonth } from '@/utils/format'
import { CHARGE_STATUS, ChargeStatusBadge } from './labels'
import { LedgerPanel } from './ledger/LedgerPanel'
import { monthShort } from './money'

type Row = BillingCharge & { organization_id: string; organization_name: string }

/**
 * Cobranças (RF-006): mensalidades de todas as escolas com situação, filtros
 * e exportação. A cobrança do PRD é a mensalidade da SPEC-026 (D-13). Clicar
 * abre o livro da escola para registrar pagamento, desconto ou estorno.
 */
export function BillingPage() {
  const { operator } = useAuth()
  const [params, setParams] = useSearchParams()
  const state = useAsync(() => contractOpsApi.billing(), [])
  // A organização vem da lista de contratos (a /billing não traz).
  const orgs = useAsync(
    () => (can(operator, 'contratos.ler') ? commercialApi.contracts().then((r) => r.items) : Promise.resolve([])),
    [],
  )
  const [q, setQ] = useState('')
  const [org, setOrg] = useState('')
  const [period, setPeriod] = useState('')
  const [open, setOpen] = useState<BillingCharge | null>(null)
  const status = params.get('situacao') ?? ''
  const setStatus = (v: string) => setParams(v ? { situacao: v } : {}, { replace: true })

  const rows = useMemo<Row[] | undefined>(() => {
    if (!state.data) return undefined
    const bySchool = new Map((orgs.data ?? []).map((r) => [r.school_id, r]))
    return state.data.items.map((c) => {
      const r = bySchool.get(c.school_id)
      return { ...c, organization_id: r?.organization_id ?? '', organization_name: r?.organization_name ?? '' }
    })
  }, [state.data, orgs.data])

  const orgOptions = useMemo(() => {
    const m = new Map<string, string>()
    rows?.forEach((r) => r.organization_id && m.set(r.organization_id, r.organization_name))
    return [...m].map(([value, label]) => ({ value, label })).sort((a, b) => a.label.localeCompare(b.label))
  }, [rows])
  const periodOptions = useMemo(
    () => [...new Set(rows?.map((r) => r.period))].sort().reverse().map((p) => ({ value: p, label: monthShort(p) })),
    [rows],
  )

  const filtered = useMemo(
    () => rows?.filter((r) => (!status || r.status === status) && (!org || r.organization_id === org) && (!period || r.period === period) && matches(q, r.school_name, r.organization_name)),
    [rows, status, org, period, q],
  )

  const columns: Column<Row>[] = [
    { key: 'school', header: 'Escola', primary: true, sort: (r) => r.school_name.toLowerCase(), csv: (r) => r.school_name, render: (r) => <span className="cell-title">{r.school_name}</span> },
    { key: 'org', header: 'Organização', sort: (r) => r.organization_name.toLowerCase(), csv: (r) => r.organization_name, render: (r) => r.organization_name || '—', hideOnMobile: true },
    { key: 'period', header: 'Competência', sort: (r) => r.period, csv: (r) => r.period, render: (r) => monthShort(r.period) },
    { key: 'due', header: 'Vencimento', sort: (r) => r.due_on, csv: (r) => r.due_on, render: (r) => formatDate(r.due_on) },
    { key: 'gross', header: 'Bruto', align: 'right', sort: (r) => r.amount_cents, csv: (r) => (r.amount_cents / 100).toFixed(2), render: (r) => formatCents(r.amount_cents), hideOnMobile: true },
    { key: 'discount', header: 'Desconto', align: 'right', csv: (r) => (r.adjusted_cents / 100).toFixed(2), render: (r) => (r.adjusted_cents ? formatCents(r.adjusted_cents) : '—'), hideOnMobile: true },
    { key: 'net', header: 'Líquido', align: 'right', sort: (r) => r.amount_cents - r.adjusted_cents, csv: (r) => ((r.amount_cents - r.adjusted_cents) / 100).toFixed(2), render: (r) => formatCents(r.amount_cents - r.adjusted_cents) },
    { key: 'paid', header: 'Pago', align: 'right', csv: (r) => (r.paid_cents / 100).toFixed(2), render: (r) => formatCents(r.paid_cents), hideOnMobile: true },
    { key: 'balance', header: 'Saldo', align: 'right', sort: (r) => r.balance_cents, csv: (r) => (r.balance_cents / 100).toFixed(2), render: (r) => formatCents(r.balance_cents) },
    { key: 'status', header: 'Situação', sort: (r) => r.status, csv: (r) => CHARGE_STATUS[r.status]?.label ?? r.status, render: (r) => <ChargeStatusBadge status={r.status} partial={r.partial} /> },
  ]

  const filtering = !!(q || status || org || period)

  return (
    <div className="stack">
      {state.data && (
        <KpiGrid>
          <Kpi label="A receber no mês" value={formatCents(state.data.totals.due_month_cents)} />
          <Kpi label="Recebido no mês" value={formatCents(state.data.totals.paid_month_cents)} />
          <Kpi label="Em atraso" value={formatCents(state.data.totals.overdue_cents)} tone={state.data.totals.overdue_cents > 0 ? 'danger' : undefined} />
          <Kpi label="Previsto (contratos vigentes)" value={formatCents(state.data.totals.forecast_cents)} hint={`${state.data.totals.contracts} contrato(s)`} />
        </KpiGrid>
      )}
      <DataTable
        columns={columns}
        rows={filtered}
        rowKey={(r) => r.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        onRowClick={(r) => setOpen(r)}
        exportName="cobrancas"
        caption="Cobranças"
        emptyTitle={filtering ? 'Nenhuma cobrança com esses filtros' : 'Nenhuma cobrança'}
        emptyMessage={filtering ? undefined : 'As cobranças nascem dos contratos cadastrados em Planos e contratos.'}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Escola ou organização" />
            <SelectFilter label="Situação" value={status} onChange={setStatus} allLabel="Todas" options={Object.entries(CHARGE_STATUS).map(([value, s]) => ({ value, label: s.label }))} />
            <SelectFilter label="Organização" value={org} onChange={setOrg} allLabel="Todas" options={orgOptions} />
            <SelectFilter label="Competência" value={period} onChange={setPeriod} allLabel="Todas" options={periodOptions} />
          </>
        }
      />
      {open && <SchoolLedgerDrawer charge={open} onClose={() => setOpen(null)} onChanged={state.reload} />}
    </div>
  )
}

/** Gaveta com o livro da escola, a partir de uma cobrança. */
function SchoolLedgerDrawer({ charge, onClose, onChanged }: { charge: BillingCharge; onClose: () => void; onChanged: () => void }) {
  const state = useAsync(() => contractOpsApi.contract(charge.school_id), [charge.school_id])
  return (
    <Modal side wide title={`${charge.school_name} · ${formatMonth(charge.period)}`} onClose={onClose}>
      <div className="stack">
        <p className="muted small">
          <Link to={`/contratos/escola/${encodeURIComponent(charge.school_id)}`}>Abrir contrato da escola</Link>
        </p>
        <Async state={state}>
          {(v) => (
            <LedgerPanel
              compact
              view={v}
              focusChargeId={charge.id}
              onChange={(nv) => {
                state.setData(nv)
                onChanged()
              }}
            />
          )}
        </Async>
      </div>
    </Modal>
  )
}
