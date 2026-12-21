import { useState } from 'react'
import { contractOpsApi, type Topup } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, DataTable, Field, FormGrid, Kpi, KpiGrid, Modal, useToast, type Column } from '@/ui'
import { formatDate, formatDateTime, formatNumber } from '@/utils/format'
import { centsToUnits, formatMicroUSD, parseMoney } from './money'

type FormKind = 'topup' | 'check'

const MAX_USD_CENTS = 100_000_00

const columns: Column<Topup>[] = [
  { key: 'at', header: 'Data', primary: true, sort: (t) => t.at, csv: (t) => t.at, render: (t) => <span className="cell-title">{formatDateTime(t.at)}</span> },
  { key: 'kind', header: 'Tipo', csv: (t) => (t.kind === 'aporte' ? 'Aporte' : 'Conferência'), render: (t) => (t.kind === 'aporte' ? <Badge tone="info">Aporte</Badge> : <Badge>Conferência</Badge>) },
  { key: 'amount', header: 'Valor (US$)', align: 'right', sort: (t) => t.amount_micro_usd, csv: (t) => (t.amount_micro_usd / 1e6).toFixed(2), render: (t) => formatMicroUSD(t.amount_micro_usd) },
  { key: 'note', header: 'Observação', csv: (t) => t.note, render: (t) => t.note || '—', hideOnMobile: true },
]

/**
 * Custos da IA: aportes na conta da Anthropic e conferências de saldo com o
 * Console. O backend não lê o saldo da Anthropic (sem Admin API): a
 * conferência é digitada. Registrar exige financeiro.editar.
 */
export function AiCostsPage() {
  const state = useAsync(() => contractOpsApi.credits(), [])
  const canEdit = useCan('financeiro.editar')
  const [form, setForm] = useState<FormKind | null>(null)
  return (
    <Async state={state}>
      {({ anthropic: a }) => (
        <div className="stack">
          <Card
            title="Saldo da conta Anthropic"
            subtitle="Disponível = comprado − gasto medido desde a última conferência. Valores estimados; confira no Console."
            actions={
              canEdit && (
                <>
                  <Button onClick={() => setForm('check')}>Conferir saldo</Button>
                  <Button variant="primary" onClick={() => setForm('topup')}>
                    Registrar aporte
                  </Button>
                </>
              )
            }
          >
            <div className="stack">
              {a.below_committed && (
                <p className="notice notice--warn" role="alert">
                  O disponível ({formatMicroUSD(a.available_micro_usd)}) não cobre o que as escolas ainda podem gastar neste mês ({formatMicroUSD(a.committed_unspent_micro_usd)}).
                </p>
              )}
              <KpiGrid>
                <Kpi
                  label="Disponível (estimado)"
                  value={formatMicroUSD(a.available_micro_usd)}
                  tone={a.below_committed ? 'danger' : undefined}
                  hint={a.check ? `Conferido em ${formatDateTime(a.check.at)}` : 'Sem conferência com o Console'}
                />
                <Kpi label="Comprado" value={formatMicroUSD(a.purchased_micro_usd)} hint={a.spent_since ? `Desde ${formatDate(a.spent_since)}` : 'Nenhum aporte'} />
                <Kpi label="Gasto medido" value={formatMicroUSD(a.spent_micro_usd)} hint={`${formatNumber(a.spent_calls)} chamadas`} />
                <Kpi label="Comprometido no mês" value={formatMicroUSD(a.committed_unspent_micro_usd)} hint="Franquias restantes + pacotes válidos" />
                <Kpi
                  label="Aporte sugerido"
                  value={formatMicroUSD(a.suggested_topup_micro_usd)}
                  tone={a.suggested_topup_micro_usd > 0 ? 'warn' : 'ok'}
                  hint={a.suggested_topup_micro_usd > 0 ? 'O que falta para cobrir o mês' : 'O disponível cobre o mês'}
                />
              </KpiGrid>
              {(a.spent_partial > 0 || a.spent_unpriced > 0) && (
                <p className="muted small">
                  Desde a conferência: {formatNumber(a.spent_partial)} chamada(s) interrompida(s) (saída estimada) e {formatNumber(a.spent_unpriced)} sem preço na tabela (custo não
                  somado).
                </p>
              )}
            </div>
          </Card>
          <DataTable
            caption="Aportes e conferências"
            columns={columns}
            rows={[...a.topups].sort((x, y) => y.at.localeCompare(x.at))}
            rowKey={(t) => t.id}
            exportName="aportes-anthropic"
            emptyTitle="Nenhum aporte registrado"
            pageSize={15}
          />
          {form && (
            <TopupForm
              kind={form}
              onClose={() => setForm(null)}
              onSaved={() => {
                setForm(null)
                state.reload()
              }}
            />
          )}
        </div>
      )}
    </Async>
  )
}

function TopupForm({ kind, onClose, onSaved }: { kind: FormKind; onClose: () => void; onSaved: () => void }) {
  const toast = useToast()
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [error, setError] = useState<string>()
  const [confirming, setConfirming] = useState(false)
  const [busy, setBusy] = useState(false)
  const cents = parseMoney(amount)
  const topup = kind === 'topup'

  function review() {
    const min = topup ? 100 : 0
    if (!Number.isFinite(cents) || cents < min || cents > MAX_USD_CENTS) {
      setError(topup ? 'Informe de US$ 1,00 a US$ 100.000,00.' : 'Informe o saldo do Console, de US$ 0,00 a US$ 100.000,00.')
      return
    }
    setError(undefined)
    setConfirming(true)
  }

  async function save() {
    setBusy(true)
    try {
      if (topup) await contractOpsApi.addTopup(centsToUnits(cents), note.trim())
      else await contractOpsApi.addBalanceCheck(centsToUnits(cents), note.trim())
      toast.success(topup ? 'Aporte registrado.' : 'Conferência registrada.')
      onSaved()
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const usd = formatMicroUSD(Number.isFinite(cents) ? cents * 10_000 : 0)
  return (
    <Modal
      title={topup ? 'Registrar aporte' : 'Conferir saldo com o Console'}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={confirming ? () => setConfirming(false) : onClose}>
            {confirming ? 'Voltar' : 'Cancelar'}
          </Button>
          {confirming ? (
            <Button variant="primary" busy={busy} onClick={() => void save()}>
              Registrar
            </Button>
          ) : (
            <Button variant="primary" onClick={review}>
              Revisar
            </Button>
          )}
        </>
      }
    >
      {confirming ? (
        <p className="notice">
          {topup
            ? `Registrar aporte de ${usd} na conta da Anthropic?`
            : `Registrar que o Console mostra ${usd}? O saldo passa a ser calculado a partir desta conferência.`}
        </p>
      ) : (
        <FormGrid>
          <Field label={topup ? 'Valor do aporte (US$)' : 'Saldo no Console (US$)'} required error={error}>
            <input className="input" inputMode="decimal" placeholder="0,00" value={amount} onChange={(e) => setAmount(e.target.value)} />
          </Field>
          <Field label="Observação" hint="Fica na auditoria.">
            <input className="input" value={note} maxLength={300} onChange={(e) => setNote(e.target.value)} />
          </Field>
        </FormGrid>
      )}
    </Modal>
  )
}
