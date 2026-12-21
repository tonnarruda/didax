import { useState } from 'react'
import { aiOpsApi, type ProviderBalance, type ProviderTopup as Topup } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, DataTable, Field, FormGrid, Kpi, KpiGrid, Modal, useToast, type Column } from '@/ui'
import { formatCents, formatDate, formatDateTime, formatNumber } from '@/utils/format'
import { packageLabel } from '../contracts/labels'
import { centsToUnits, formatMicroUSD, parseMoney } from './money'

type FormKind = 'topup' | 'check'

const MAX_USD_CENTS = 100_000_00

const columns: Column<Topup>[] = [
  { key: 'at', header: 'Data', primary: true, sort: (t) => t.at, csv: (t) => t.at, render: (t) => <span className="cell-title">{formatDateTime(t.at)}</span> },
  { key: 'kind', header: 'Tipo', csv: (t) => (t.kind === 'aporte' ? 'Aporte' : 'Conferência'), render: (t) => (t.kind === 'aporte' ? <Badge tone="info">Aporte</Badge> : <Badge>Conferência</Badge>) },
  { key: 'amount', header: 'Valor (US$)', align: 'right', sort: (t) => t.amount_micro_usd, csv: (t) => (t.amount_micro_usd / 1e6).toFixed(2), render: (t) => formatMicroUSD(t.amount_micro_usd) },
  { key: 'note', header: 'Observação', csv: (t) => t.note, render: (t) => t.note || '—', hideOnMobile: true },
]

/** "12 dias", "1 dia", "sem gasto". */
export function daysLeftText(days: number): string {
  if (days < 0) return 'Sem gasto recente'
  return `${formatNumber(days)} ${days === 1 ? 'dia' : 'dias'}`
}

/** Até 15 dias de saldo: aporte em breve; até 7: urgente. */
export const daysLeftTone = (days: number) => (days < 0 ? undefined : days <= 7 ? 'danger' : days <= 15 ? 'warn' : 'ok')

/**
 * Saldo no provedor: conta pré-paga da DIDAX na Anthropic (não é saldo de
 * escola). Aportes e conferências com o Console; o backend não lê o saldo
 * da Anthropic (sem Admin API), então a conferência é digitada. Registrar
 * exige financeiro.editar.
 */
export function ProviderBalancePage() {
  const state = useAsync(() => aiOpsApi.providerBalance(), [])
  const canEdit = useCan('financeiro.editar')
  const [form, setForm] = useState<FormKind | null>(null)
  return (
    <Async state={state}>
      {(a: ProviderBalance) => (
        <div className="stack">
          <Card
            title="Saldo no provedor (Anthropic)"
            subtitle="Conta pré-paga da DIDAX. Disponível = comprado − gasto medido desde a última conferência. Valores estimados; confira no Console."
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
              {a.days_left >= 0 && a.days_left <= 7 && (
                <p className="notice notice--warn" role="alert">
                  No ritmo atual, o saldo dura {daysLeftText(a.days_left)}. Registre um aporte antes que a IA pare para todas as escolas.
                </p>
              )}
              <KpiGrid>
                <Kpi
                  label="Disponível (estimado)"
                  value={formatMicroUSD(a.available_micro_usd)}
                  tone={a.available_micro_usd <= 0 ? 'danger' : undefined}
                  hint={a.check ? `Conferido em ${formatDateTime(a.check.at)}` : 'Sem conferência com o Console'}
                />
                <Kpi label="Comprado" value={formatMicroUSD(a.purchased_micro_usd)} hint={a.spent_since ? `Desde ${formatDate(a.spent_since)}` : 'Nenhum aporte'} />
                <Kpi label="Gasto medido" value={formatMicroUSD(a.spent_micro_usd)} hint={`${formatNumber(a.spent_calls)} chamadas`} />
                <Kpi label="Gasto por dia" value={a.daily_burn_micro_usd > 0 ? formatMicroUSD(a.daily_burn_micro_usd) : '—'} hint="Média dos últimos 30 dias" />
                <Kpi label="Dias de saldo no ritmo atual" value={daysLeftText(a.days_left)} tone={daysLeftTone(a.days_left)} />
              </KpiGrid>
              {(a.spent_partial > 0 || a.spent_unpriced > 0) && (
                <p className="muted small">
                  Desde a conferência: {formatNumber(a.spent_partial)} chamada(s) interrompida(s) (saída estimada) e {formatNumber(a.spent_unpriced)} sem preço na tabela (custo não
                  somado).
                </p>
              )}
            </div>
          </Card>
          {a.reserve && <ReserveCard balance={a} />}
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

/**
 * Reserva das escolas: quanto do saldo considerar para os contratos vigentes
 * no próximo mês, pelo uso pesado do DIDAX-COM-001 §4.1 (parâmetros em
 * IA e consumo › Limites), e o aporte sugerido.
 */
function ReserveCard({ balance: a }: { balance: ProviderBalance }) {
  const r = a.reserve!
  const covered = a.suggested_topup_micro_usd <= 0
  return (
    <Card title="Reserva das escolas" subtitle="Quanto separar do saldo para os contratos vigentes no próximo mês, no uso pesado do COM-001 §4.1. Letramento fora.">
      <div className="stack">
        <KpiGrid>
          <Kpi label="Reserva do mês" value={formatMicroUSD(r.monthly_micro_usd)} hint={`${formatCents(r.monthly_cents)} · ${formatNumber(r.schools.length)} escola(s)`} />
          <Kpi label="Disponível" value={formatMicroUSD(a.available_micro_usd)} tone={covered ? 'ok' : 'warn'} hint={covered ? 'Cobre a reserva' : 'Não cobre a reserva'} />
          <Kpi label="Aporte sugerido" value={covered ? '—' : formatMicroUSD(a.suggested_topup_micro_usd)} tone={covered ? undefined : 'warn'} hint="Reserva − disponível" />
        </KpiGrid>
        {r.unestimated.length > 0 && <p className="muted small">Sem estimativa (valor fechado, sem alunos no contrato): {r.unestimated.join(', ')}.</p>}
        <DataTable
          caption="Reserva por escola"
          rows={r.schools}
          rowKey={(x) => x.school_id}
          exportName="reserva-ia-escolas"
          emptyTitle="Nenhum contrato vigente com alunos"
          pageSize={15}
          columns={[
            { key: 'school', header: 'Escola', primary: true, sort: (x) => x.school_name, csv: (x) => x.school_name, render: (x) => <span className="cell-title">{x.school_name}</span> },
            { key: 'pkg', header: 'Plano', csv: (x) => packageLabel(x.package), render: (x) => packageLabel(x.package) },
            { key: 'students', header: 'Alunos', align: 'right', sort: (x) => x.students, csv: (x) => String(x.students), render: (x) => formatNumber(x.students) },
            { key: 'teachers', header: 'Professores estimados', align: 'right', csv: (x) => String(x.teachers_estimated), render: (x) => formatNumber(x.teachers_estimated), hideOnMobile: true },
            { key: 'brl', header: 'Por mês (R$)', align: 'right', sort: (x) => x.monthly_cents, csv: (x) => (x.monthly_cents / 100).toFixed(2), render: (x) => formatCents(x.monthly_cents), hideOnMobile: true },
            { key: 'usd', header: 'Por mês (US$)', align: 'right', sort: (x) => x.monthly_micro_usd, csv: (x) => (x.monthly_micro_usd / 1e6).toFixed(2), render: (x) => formatMicroUSD(x.monthly_micro_usd) },
          ]}
        />
      </div>
    </Card>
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
      if (topup) await aiOpsApi.addTopup(centsToUnits(cents), note.trim())
      else await aiOpsApi.addBalanceCheck(centsToUnits(cents), note.trim())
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
