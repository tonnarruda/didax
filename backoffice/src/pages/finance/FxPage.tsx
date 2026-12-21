import { useState } from 'react'
import { contractOpsApi, type FxRate } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Badge, Button, Card, DataTable, Field, FormGrid, Kpi, KpiGrid, Modal, useToast, type Column } from '@/ui'
import { formatCents, formatDate, formatDateTime } from '@/utils/format'
import { isISODate, parseMoney, todayISO } from './money'

const columns: Column<FxRate>[] = [
  {
    key: 'from', header: 'Vigência', primary: true, sort: (r) => r.valid_from, csv: (r) => r.valid_from,
    render: (r) => (
      <>
        <span className="cell-title">
          {formatDate(r.valid_from)}
          {r.valid_to ? ` a ${formatDate(r.valid_to)}` : ' em diante'}
        </span>
        {r.superseded && <span className="cell-sub">Corrigida antes de valer</span>}
      </>
    ),
  },
  { key: 'rate', header: 'US$ 1 =', align: 'right', sort: (r) => r.brl_per_usd_cents, csv: (r) => (r.brl_per_usd_cents / 100).toFixed(2), render: (r) => formatCents(r.brl_per_usd_cents) },
  { key: 'status', header: 'Situação', render: (r) => (r.superseded ? <Badge>Substituída</Badge> : null) },
  { key: 'note', header: 'Observação', csv: (r) => r.note ?? '', render: (r) => r.note || '—', hideOnMobile: true },
  { key: 'by', header: 'Registrada', csv: (r) => r.created_by, render: (r) => <span className="cell-sub">{formatDateTime(r.created_at)} · {r.created_by || 'sistema'}</span>, hideOnMobile: true },
]

/** Câmbio US$ → R$ usado no custo da IA (DIDAX-BACKOFFICE-001 §3.6). */
export function FxPage() {
  const state = useAsync(() => contractOpsApi.fxRates(), [])
  const canEdit = useCan('financeiro.editar')
  const [adding, setAdding] = useState(false)
  const cur = state.data?.current
  return (
    <div className="stack">
      <Card
        title="Cotação vigente"
        subtitle="Converte o custo da IA (cobrado em dólar) para reais nos indicadores e nas propostas."
        actions={
          canEdit && (
            <Button variant="primary" onClick={() => setAdding(true)}>
              Nova cotação
            </Button>
          )
        }
      >
        <KpiGrid>
          <Kpi label="US$ 1 =" value={cur ? formatCents(cur.brl_per_usd_cents) : '—'} hint={cur ? `Desde ${formatDate(cur.valid_from)}` : 'Nenhuma cotação cadastrada'} />
        </KpiGrid>
      </Card>
      <DataTable
        caption="Histórico de cotações"
        columns={columns}
        rows={state.data ? [...state.data.items].sort((a, b) => b.valid_from.localeCompare(a.valid_from) || b.created_at.localeCompare(a.created_at)) : undefined}
        rowKey={(r) => r.id}
        loading={state.loading}
        error={state.error}
        onRetry={state.reload}
        exportName="cambio"
        emptyTitle="Nenhuma cotação cadastrada"
      />
      {adding && (
        <FxForm
          onClose={() => setAdding(false)}
          onSaved={() => {
            setAdding(false)
            state.reload()
          }}
        />
      )}
    </div>
  )
}

function FxForm({ onClose, onSaved }: { onClose: () => void; onSaved: () => void }) {
  const toast = useToast()
  const today = todayISO()
  const [rate, setRate] = useState('')
  const [from, setFrom] = useState(today)
  const [note, setNote] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)

  async function submit() {
    const e: Record<string, string> = {}
    const cents = parseMoney(rate)
    if (!Number.isFinite(cents) || cents < 100 || cents > 5000) e.rate = 'Use um valor de R$ 1,00 a R$ 50,00, como 5,43.'
    if (!isISODate(from)) e.from = 'Informe a data.'
    else if (from < today) e.from = 'A vigência não pode começar no passado.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    try {
      await contractOpsApi.addFxRate({ brl_per_usd_cents: cents, valid_from: from, note: note.trim() })
      toast.success('Cotação registrada.')
      onSaved()
    } catch (err) {
      if (err instanceof ApiError && err.details.some((d) => d.field === 'valid_from')) setErrors({ from: err.message })
      else toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Nova cotação do dólar"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            Registrar cotação
          </Button>
        </>
      }
    >
      <div className="stack">
        <p className="notice">
          A vigência começa hoje ou numa data futura, nunca no passado: o que já foi calculado com a cotação anterior não muda. Para corrigir uma cotação futura, cadastre outra
          com a mesma data.
        </p>
        <FormGrid>
          <Field label="US$ 1 em reais" required error={errors.rate}>
            <input className="input" inputMode="decimal" placeholder="5,43" value={rate} onChange={(e) => setRate(e.target.value)} />
          </Field>
          <Field label="Vale a partir de" required error={errors.from}>
            <input className="input" type="date" min={today} value={from} onChange={(e) => setFrom(e.target.value)} />
          </Field>
          <Field label="Observação" hint="Fonte da cotação, por exemplo." wide>
            <input className="input" value={note} maxLength={200} onChange={(e) => setNote(e.target.value)} />
          </Field>
        </FormGrid>
      </div>
    </Modal>
  )
}
