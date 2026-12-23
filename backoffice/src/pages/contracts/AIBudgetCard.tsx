import { useState } from 'react'
import { contractOpsApi, type SchoolAIBudget } from '@/api/contractOps'
import { errorMessage } from '@/services/errors'
import { useAsync } from '@/hooks/useAsync'
import { Badge, Button, Card, ErrorState, Field, FormGrid, Kpi, KpiGrid, LoadingState, Meter, Modal, useToast } from '@/ui'
import { formatCents, formatDate, formatDateTime } from '@/utils/format'
import { centsToInput, parseMoney } from '../finance/money'

/**
 * Franquia mensal de IA da escola (DIDAX-COM-003 §6). A Didax libera um valor
 * por mês; toda a IA da escola, exceto o Letramento, desconta dele pelo custo
 * real. Acabou, a IA para até virar o mês ou a Didax liberar extra. A escola
 * vê só o percentual; aqui a operação vê em reais.
 */
/**
 * notApplicable: o plano da escola não tem recurso que gaste IA da franquia
 * (só Letramento, DIDAX-COM-004). Sem franquia aí é o normal, não alerta.
 */
export function AIBudgetCard({ schoolId, canEdit, notApplicable = false }: { schoolId: string; canEdit: boolean; notApplicable?: boolean }) {
  const state = useAsync(() => contractOpsApi.aiBudget(schoolId), [schoolId])
  const [dialog, setDialog] = useState<'monthly' | 'extra' | null>(null)

  if (state.error && !state.data) return <Card title="Franquia de IA"><ErrorState message={state.error} onRetry={state.reload} /></Card>
  if (!state.data) return <Card title="Franquia de IA"><LoadingState /></Card>
  const b = state.data

  return (
    <Card
      title="Franquia de IA"
      subtitle="Valor por mês para toda a IA da escola, exceto o Letramento. Acabou, a IA da escola para até o mês virar."
      actions={
        canEdit && !(notApplicable && !b.configured) && (
          <>
            <Button onClick={() => setDialog('monthly')}>{b.configured ? 'Alterar valor mensal' : 'Definir franquia'}</Button>
            {b.configured && <Button variant="primary" onClick={() => setDialog('extra')}>Liberar mais neste mês</Button>}
          </>
        )
      }
    >
      {b.configured ? (
        <Configured b={b} />
      ) : notApplicable ? (
        <p className="notice">Não se aplica: o plano não tem planos, avaliações, correção, materiais nem quiz. O Letramento é pago pelo pacote de correções.</p>
      ) : (
        <Unconfigured b={b} />
      )}
      {dialog === 'monthly' && <MonthlyDialog schoolId={schoolId} b={b} onClose={() => setDialog(null)} onSaved={state.setData} />}
      {dialog === 'extra' && <ExtraDialog schoolId={schoolId} b={b} onClose={() => setDialog(null)} onSaved={state.setData} />}
    </Card>
  )
}

const LEVEL: Record<SchoolAIBudget['level'], { label: string; tone: 'ok' | 'warn' | 'danger' }> = {
  ok: { label: 'Dentro da franquia', tone: 'ok' },
  warn: { label: 'Acabando', tone: 'warn' },
  exhausted: { label: 'Esgotado · IA parada', tone: 'danger' },
}

function Configured({ b }: { b: SchoolAIBudget }) {
  const lv = LEVEL[b.level]
  const forecast =
    b.level === 'exhausted' ? `IA parada até ${formatDate(b.resets_on)}` : b.projected_end_on ? `No ritmo do mês, acaba em ${formatDate(b.projected_end_on)}` : 'No ritmo do mês, dura até o fim do mês'
  return (
    <div className="stack">
      <div className="ai-budget-bo">
        <div className="row">
          <Badge tone={lv.tone === 'ok' ? 'ok' : lv.tone}>{lv.label}</Badge>
          <span className="muted small">{forecast}</span>
        </div>
        <Meter value={b.percent} label={`Franquia de IA usada: ${b.percent}%`} tone={lv.tone} />
      </div>
      <KpiGrid>
        <Kpi label="Usado no mês" value={`${b.percent}%`} hint={`${formatCents(b.spent_cents)} de ${formatCents(b.limit_cents)}`} tone={lv.tone === 'ok' ? undefined : lv.tone} />
        <Kpi label="Franquia mensal" value={formatCents(b.monthly_cents)} hint={b.suggested_cents ? `Sugerido pelo contrato: ${formatCents(b.suggested_cents)}` : 'Sem sugestão (contrato sem alunos)'} />
        <Kpi label="Extra neste mês" value={b.extra_cents ? formatCents(b.extra_cents) : '—'} hint="Some na virada do mês" />
        <Kpi label="Renova em" value={formatDate(b.resets_on)} hint={`Câmbio ${formatCents(b.brl_per_usd_cents)} / US$`} />
      </KpiGrid>
      {b.updated_at && (
        <p className="muted small">
          Valor mensal alterado em {formatDateTime(b.updated_at)}
          {b.updated_by ? ` por ${b.updated_by}` : ''}. A escola vê só o percentual, nunca os valores.
        </p>
      )}
    </div>
  )
}

function Unconfigured({ b }: { b: SchoolAIBudget }) {
  return (
    <div className="stack">
      <p className="notice notice--warn">
        Escola sem franquia: a IA não é limitada pelo valor. Gasto neste mês: {formatCents(b.spent_cents)}.
        {b.suggested_cents > 0 && ` Sugerido pelo contrato: ${formatCents(b.suggested_cents)} por mês.`}
      </p>
    </div>
  )
}

function useSave() {
  const toast = useToast()
  const [busy, setBusy] = useState(false)
  async function run(fn: () => Promise<SchoolAIBudget>, ok: string, onSaved: (b: SchoolAIBudget) => void, onClose: () => void) {
    setBusy(true)
    try {
      onSaved(await fn())
      toast.success(ok)
      onClose()
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }
  return { run, busy }
}

/** Último dia do mês corrente: a véspera de resets_on (AAAA-MM-DD). */
function lastDay(resetsOn: string): string {
  const d = new Date(`${resetsOn}T12:00:00Z`)
  d.setUTCDate(d.getUTCDate() - 1)
  return d.toISOString().slice(0, 10)
}

type DialogProps = { schoolId: string; b: SchoolAIBudget; onClose: () => void; onSaved: (b: SchoolAIBudget) => void }

function MonthlyDialog({ schoolId, b, onClose, onSaved }: DialogProps) {
  const [value, setValue] = useState(centsToInput(b.monthly_cents || b.suggested_cents))
  const [error, setError] = useState('')
  const { run, busy } = useSave()
  function save() {
    const cents = parseMoney(value)
    if (!Number.isFinite(cents) || cents < 0) {
      setError('Informe o valor em reais (0 desliga a franquia).')
      return
    }
    void run(() => contractOpsApi.setAIBudget(schoolId, cents), cents === 0 ? 'Franquia desligada.' : 'Franquia mensal salva.', onSaved, onClose)
  }
  return (
    <Modal
      title="Franquia mensal de IA"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={busy}>Cancelar</Button>
          <Button variant="primary" onClick={save} busy={busy}>Salvar</Button>
        </>
      }
    >
      <FormGrid>
        <Field
          label="Valor por mês (R$)"
          required
          error={error}
          hint={b.suggested_cents ? `Reserva sugerida pelo contrato: ${formatCents(b.suggested_cents)}. Vale a partir de agora, inclusive neste mês.` : 'Vale a partir de agora, inclusive neste mês.'}
        >
          <input className="input" inputMode="decimal" value={value} onChange={(e) => setValue(e.target.value)} />
        </Field>
      </FormGrid>
    </Modal>
  )
}

function ExtraDialog({ schoolId, b, onClose, onSaved }: DialogProps) {
  const [value, setValue] = useState('')
  const [note, setNote] = useState('')
  const [error, setError] = useState('')
  const { run, busy } = useSave()
  function save() {
    const cents = parseMoney(value)
    if (!Number.isFinite(cents) || cents < 100) {
      setError('Informe ao menos R$ 1,00.')
      return
    }
    void run(() => contractOpsApi.releaseAIBudget(schoolId, cents, note.trim()), 'Extra liberado neste mês.', onSaved, onClose)
  }
  return (
    <Modal
      title="Liberar mais IA neste mês"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={busy}>Cancelar</Button>
          <Button variant="primary" onClick={save} busy={busy}>Liberar</Button>
        </>
      }
    >
      <FormGrid>
        <Field label="Valor extra (R$)" required error={error} hint={`Vale só neste mês, até ${formatDate(lastDay(b.resets_on))}; fica registrado na auditoria.`}>
          <input className="input" inputMode="decimal" value={value} onChange={(e) => setValue(e.target.value)} />
        </Field>
        <Field label="Motivo" hint="Ex.: semana de provas, combinado com a coordenação." wide>
          <input className="input" value={note} maxLength={200} onChange={(e) => setNote(e.target.value)} />
        </Field>
      </FormGrid>
    </Modal>
  )
}
