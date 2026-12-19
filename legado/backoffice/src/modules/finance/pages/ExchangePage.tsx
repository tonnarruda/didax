import { useState } from 'react'
import { Button, Card, ConfirmDialog, DataTable, ErrorState, FormField, LoadingState, MetricCard, PageHeader, StatusBadge, type Column, type Tone } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { formatCents, formatDate, formatDateTime } from '@/utils/format'
import { financeApi } from '../services/api'
import type { FxRate } from '../types'
import { fxStatus, parseReaisToCents, todayBRT, type FxStatus } from '../utils/fx'

const TONE: Record<FxStatus, Tone> = { Vigente: 'ok', Agendada: 'info', Encerrada: 'neutral', Substituída: 'warn' }

/**
 * Câmbio (§3.6): cadastro de cotações com vigência e histórico. As regras de
 * conversão ficam no backend; a tela só cadastra e mostra.
 */
export function ExchangePage() {
  const rates = useAsync(() => financeApi.fxRates(), [])
  const today = todayBRT()
  const [value, setValue] = useState('')
  const [validFrom, setValidFrom] = useState(today)
  const [note, setNote] = useState('')
  const [errors, setErrors] = useState<{ value?: string; validFrom?: string }>({})
  const [confirm, setConfirm] = useState(false)
  const cents = parseReaisToCents(value)

  const save = useMutation((c: number, from: string, n: string) => financeApi.addFxRate(c, from, n), {
    success: 'Cotação cadastrada.',
    onDone: () => {
      setConfirm(false)
      setValue('')
      setNote('')
      setValidFrom(todayBRT())
      rates.reload()
    },
  })

  function review() {
    const e: typeof errors = {}
    if (!Number.isFinite(cents) || cents <= 0) e.value = 'Informe o valor em reais, ex.: 5,85.'
    else if (cents < 100 || cents > 5000) e.value = 'A cotação precisa estar entre R$ 1,00 e R$ 50,00.'
    if (!validFrom) e.validFrom = 'Informe o início da vigência.'
    else if (validFrom < today) e.validFrom = 'A vigência não pode começar no passado: o que já foi calculado não muda.'
    setErrors(e)
    if (!e.value && !e.validFrom) setConfirm(true)
  }

  const currentId = rates.data?.current?.id
  const columns: Column<FxRate>[] = [
    { key: 'value', header: 'Cotação (R$ por US$)', render: (r) => formatCents(r.brl_per_usd_cents), sortValue: (r) => r.brl_per_usd_cents, align: 'right' },
    { key: 'from', header: 'Início', render: (r) => formatDate(r.valid_from), sortValue: (r) => r.valid_from },
    { key: 'to', header: 'Fim', render: (r) => (r.valid_to ? formatDate(r.valid_to) : '—'), sortValue: (r) => r.valid_to ?? '' },
    {
      key: 'status',
      header: 'Situação',
      render: (r) => {
        const st = fxStatus(r, currentId, today)
        return <StatusBadge tone={TONE[st]}>{st}</StatusBadge>
      },
    },
    { key: 'by', header: 'Cadastrada por', render: (r) => r.created_by || '—' },
    { key: 'at', header: 'Em', render: (r) => formatDateTime(r.created_at), sortValue: (r) => r.created_at },
    { key: 'note', header: 'Observação', render: (r) => r.note || '—' },
  ]

  const cur = rates.data?.current
  return (
    <>
      <PageHeader title="Câmbio" subtitle="Cadastro de câmbio: cotação do dólar usada para converter o custo de IA em reais." />
      <p className="notice" role="note">
        Cada dia de custo de IA é convertido pela cotação em vigor naquele dia; dias anteriores à primeira cotação cadastrada seguem a regra antiga (câmbio do
        contrato ou da tabela de preços). A tabela de preços e as propostas novas usam a cotação vigente; contratos já fechados guardam a cotação da época. Uma
        cotação nova só vale de hoje em diante: o que já foi calculado não muda.
      </p>

      {rates.loading && !rates.data ? (
        <LoadingState />
      ) : rates.error ? (
        <ErrorState message={rates.error} onRetry={rates.reload} />
      ) : (
        <section className="grid grid--metrics" aria-label="Cotação vigente">
          <MetricCard
            label="Cotação vigente"
            value={cur ? formatCents(cur.brl_per_usd_cents) : 'Nenhuma cadastrada'}
            hint={cur ? `Desde ${formatDate(cur.valid_from)} · origem: cadastro de câmbio` : 'Sem cotação no cadastro de câmbio: vale a regra antiga.'}
          />
        </section>
      )}

      <Card title="Nova cotação">
        <form
          className="form-grid"
          aria-label="Nova cotação"
          noValidate
          onSubmit={(e) => {
            e.preventDefault()
            review()
          }}
        >
          <FormField label="Cotação (R$ por US$ 1,00)" required error={errors.value} hint="Ex.: 5,85">
            <input className="input" inputMode="decimal" value={value} onChange={(e) => setValue(e.target.value)} />
          </FormField>
          <FormField label="Início da vigência" required error={errors.validFrom} hint="Hoje ou uma data futura.">
            <input className="input" type="date" min={today} value={validFrom} onChange={(e) => setValidFrom(e.target.value)} />
          </FormField>
          <FormField label="Observação" hint="Fica no histórico e na auditoria.">
            <input className="input" value={note} onChange={(e) => setNote(e.target.value)} maxLength={300} />
          </FormField>
          <div className="form-actions">
            <Button variant="primary" type="submit">
              Cadastrar cotação
            </Button>
          </div>
        </form>
      </Card>

      <Card title="Histórico">
        <DataTable
          columns={columns}
          rows={rates.data?.items}
          rowKey={(r) => r.id}
          loading={rates.loading}
          error={rates.error}
          onRetry={rates.reload}
          empty="Nenhuma cotação cadastrada."
        />
      </Card>

      <ConfirmDialog
        open={confirm}
        title="Cadastrar cotação"
        message={`Cadastrar ${Number.isFinite(cents) ? formatCents(cents) : ''} por dólar a partir de ${formatDate(validFrom)}? Custos de dias anteriores não são recalculados.`}
        confirmLabel="Cadastrar"
        busy={save.busy}
        onCancel={() => setConfirm(false)}
        onConfirm={() => void save.run(cents, validFrom, note.trim())}
      />
    </>
  )
}
