import { useState } from 'react'
import { Button, Card, ConfirmDialog, DataTable, ErrorState, FormField, LoadingState, MetricCard, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { formatDate, formatDateTime } from '@/utils/format'
import { financeApi } from '../services/api'
import type { Topup } from '../types'
import { formatMicroUSD } from '../utils/money'

type FormKind = 'topup' | 'check'

const topupColumns: Column<Topup>[] = [
  { key: 'at', header: 'Data', render: (t) => formatDateTime(t.at), sortValue: (t) => t.at },
  { key: 'kind', header: 'Tipo', render: (t) => (t.kind === 'aporte' ? <StatusBadge tone="info">Aporte</StatusBadge> : <StatusBadge>Conferência</StatusBadge>) },
  { key: 'amount', header: 'Valor (US$)', render: (t) => formatMicroUSD(t.amount_micro_usd), sortValue: (t) => t.amount_micro_usd, align: 'right' },
  { key: 'note', header: 'Observação', render: (t) => t.note || '—' },
]

/** "1.234,56" ou "1234.56" → número; NaN se inválido. */
export function parseAmount(raw: string): number {
  const s = raw.trim()
  if (!s) return NaN
  const normalized = s.includes(',') ? s.replace(/\./g, '').replace(',', '.') : s
  return /^\d+(\.\d+)?$/.test(normalized) ? Number(normalized) : NaN
}

/**
 * Saldo da conta Anthropic: aportes registrados, gasto medido e conferência
 * com o Console. O backend não lê o saldo da Anthropic (sem Admin API); a
 * conferência é digitada pelo operador.
 */
export function AnthropicBalanceCard() {
  const credits = useAsync(() => financeApi.credits(), [])
  const [form, setForm] = useState<FormKind | null>(null)
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [confirm, setConfirm] = useState(false)
  const [fieldError, setFieldError] = useState<string>()

  const close = () => {
    setForm(null)
    setConfirm(false)
    setAmount('')
    setNote('')
    setFieldError(undefined)
  }
  const save = useMutation(
    (kind: FormKind, usd: number, n: string) => (kind === 'topup' ? financeApi.addTopup(usd, n) : financeApi.addBalanceCheck(usd, n)),
    {
      success: 'Registro salvo.',
      onDone: () => {
        close()
        credits.reload()
      },
    },
  )

  const parsed = parseAmount(amount)
  function review() {
    if (!Number.isFinite(parsed) || (form === 'topup' && parsed === 0)) {
      setFieldError(form === 'topup' ? 'Informe um valor maior que zero.' : 'Informe o saldo mostrado no Console (pode ser zero).')
      return
    }
    setFieldError(undefined)
    setConfirm(true)
  }

  const a = credits.data?.anthropic
  return (
    <Card
      title="Saldo da conta Anthropic"
      actions={
        <>
          <Button onClick={() => setForm('check')}>Conferir saldo</Button>
          <Button variant="primary" onClick={() => setForm('topup')}>
            Registrar aporte
          </Button>
        </>
      }
    >
      {credits.loading && !a ? (
        <LoadingState />
      ) : credits.error ? (
        <ErrorState message={credits.error} onRetry={credits.reload} />
      ) : a ? (
        <>
          {a.below_committed && (
            <p className="notice" role="alert">
              O disponível ({formatMicroUSD(a.available_micro_usd)}) não cobre o que as escolas ainda podem gastar neste mês ({formatMicroUSD(a.committed_unspent_micro_usd)}).
            </p>
          )}
          <div className="grid grid--metrics">
            <MetricCard
              label="Disponível"
              estimated
              value={formatMicroUSD(a.available_micro_usd)}
              hint={a.check ? `Conferido em ${formatDateTime(a.check.at)}` : 'Comprado − gasto medido, sem conferência'}
            />
            <MetricCard label="Comprado" value={formatMicroUSD(a.purchased_micro_usd)} hint={a.spent_since ? `Aportes desde ${formatDate(a.spent_since)}` : 'Nenhum aporte'} />
            <MetricCard label="Gasto medido" estimated value={formatMicroUSD(a.spent_micro_usd)} hint={`${a.spent_calls} chamadas desde a base do saldo`} />
            <MetricCard label="Comprometido no mês" value={formatMicroUSD(a.committed_unspent_micro_usd)} hint="Franquias restantes + pacotes válidos" />
            <MetricCard
              label="Aporte sugerido"
              estimated
              value={formatMicroUSD(a.suggested_topup_micro_usd)}
              hint={a.suggested_topup_micro_usd > 0 ? 'Comprometido − disponível: o que falta para cobrir o mês' : 'O disponível já cobre o comprometido do mês'}
            />
          </div>
          {(a.spent_partial > 0 || a.spent_unpriced > 0) && (
            <p className="muted">
              Desde a conferência: {a.spent_partial} chamadas interrompidas (saída estimada) e {a.spent_unpriced} sem preço na tabela (custo não somado).
            </p>
          )}
          <h3 className="section-title">Aportes e conferências</h3>
          <DataTable columns={topupColumns} rows={[...a.topups].reverse()} rowKey={(t) => t.id} empty="Nenhum aporte registrado." pageSize={10} />
        </>
      ) : null}

      {form && (
        <form
          className="form-grid"
          aria-label={form === 'topup' ? 'Registrar aporte' : 'Conferir saldo'}
          onSubmit={(e) => {
            e.preventDefault()
            review()
          }}
        >
          <FormField label={form === 'topup' ? 'Valor do aporte (US$)' : 'Saldo no Console da Anthropic (US$)'} required error={fieldError}>
            <input className="input" inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} />
          </FormField>
          <FormField label="Observação" hint="Fica na auditoria.">
            <input className="input" value={note} onChange={(e) => setNote(e.target.value)} maxLength={300} />
          </FormField>
          <div className="form-actions">
            <Button variant="ghost" onClick={close}>
              Cancelar
            </Button>
            <Button variant="primary" type="submit">
              Revisar
            </Button>
          </div>
        </form>
      )}
      <ConfirmDialog
        open={confirm}
        title={form === 'topup' ? 'Registrar aporte' : 'Registrar conferência de saldo'}
        message={
          form === 'topup'
            ? `Registrar aporte de ${formatMicroUSD(Math.round(parsed * 1e6))} na conta Anthropic?`
            : `Registrar que o Console mostra ${formatMicroUSD(Math.round(parsed * 1e6))}? O saldo passa a ser calculado a partir desta conferência.`
        }
        confirmLabel="Registrar"
        busy={save.busy}
        onCancel={() => setConfirm(false)}
        onConfirm={() => form && void save.run(form, parsed, note.trim())}
      />
    </Card>
  )
}
