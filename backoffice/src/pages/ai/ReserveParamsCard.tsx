import { useEffect, useState } from 'react'
import { aiOpsApi, type AIReserveParams } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Button, Card, ErrorState, Field, FormGrid, LoadingState, useToast } from '@/ui'
import { formatCents, formatDateTime } from '@/utils/format'
import { centsToInput, parseMoney } from '../finance/money'

interface Draft {
  correction: string
  core: string
  gestao: string
  perTeacher: string
}

const draftOf = (p: AIReserveParams): Draft => ({
  correction: centsToInput(p.correction_per_student_cents),
  core: centsToInput(p.teacher_cents.core ?? 0),
  gestao: centsToInput(p.teacher_cents.gestao ?? 0),
  perTeacher: String(p.students_per_teacher),
})

/** Exemplo da escola média (400 alunos) com os parâmetros digitados, para conferir a conta. */
export function reserveExample(students: number, correctionCents: number, teacherCents: number, perTeacher: number): number {
  if (perTeacher < 1) return 0
  return students * correctionCents + Math.ceil(students / perTeacher) * teacherCents
}

/**
 * Parâmetros da reserva de IA na Anthropic por escola (DIDAX-COM-001 §4.1):
 * correção por aluno + planejamento do professor de uso alto, por plano,
 * com os professores estimados pelos alunos (professores são ilimitados).
 */
export function ReserveParamsCard() {
  const canEdit = useCan('ia_consumo.editar')
  const toast = useToast()
  const state = useAsync(() => aiOpsApi.reserveParams(), [])
  const [d, setD] = useState<Draft | null>(null)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    if (state.data) setD(draftOf(state.data))
  }, [state.data])

  if (state.error && !state.data) {
    return (
      <Card title="Reserva de IA por escola (Anthropic)">
        <ErrorState message={state.error} onRetry={state.reload} />
      </Card>
    )
  }
  if (!d || !state.data) {
    return (
      <Card title="Reserva de IA por escola (Anthropic)">
        <LoadingState />
      </Card>
    )
  }
  const set = (k: keyof Draft, v: string) => setD((x) => (x ? { ...x, [k]: v } : x))
  const correction = parseMoney(d.correction)
  const core = parseMoney(d.core)
  const gestao = parseMoney(d.gestao)
  const perTeacher = /^\d+$/.test(d.perTeacher) ? Number(d.perTeacher) : 0

  async function save() {
    const e: Record<string, string> = {}
    if (!Number.isFinite(correction) || correction < 0) e.correction = 'Use um valor como 0,25.'
    if (!Number.isFinite(core) || core < 0) e.core = 'Use um valor como 2,15.'
    if (!Number.isFinite(gestao) || gestao < 0) e.gestao = 'Use um valor como 3,00.'
    if (perTeacher < 1 || perTeacher > 1000) e.perTeacher = 'De 1 a 1.000 alunos.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    try {
      const saved = await aiOpsApi.saveReserveParams({
        correction_per_student_cents: correction,
        teacher_cents: { core, gestao },
        students_per_teacher: perTeacher,
      })
      state.setData(saved)
      toast.success('Parâmetros da reserva salvos.')
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const ok = Number.isFinite(correction) && Number.isFinite(core) && Number.isFinite(gestao) && perTeacher > 0
  const p = state.data
  return (
    <Card
      title="Reserva de IA por escola (Anthropic)"
      subtitle="Quanto separar do saldo da Anthropic para cada contrato, no uso pesado do DIDAX-COM-001 §4.1. A venda é por aluno; o planejamento é gasto pelo professor."
      actions={
        canEdit && (
          <Button variant="primary" busy={busy} onClick={() => void save()}>
            Salvar parâmetros
          </Button>
        )
      }
    >
      <div className="stack">
        <FormGrid>
          <Field label="Correção por aluno/mês (R$)" error={errors.correction} hint="Uso pesado: 2 provas de 20 discursivas (COM-001: R$ 0,25).">
            <input className="input" inputMode="decimal" value={d.correction} disabled={!canEdit} onChange={(e) => set('correction', e.target.value)} />
          </Field>
          <Field label="Alunos por professor" error={errors.perTeacher} hint="Estima os professores, que são ilimitados (COM-001 §6: 20).">
            <input className="input" inputMode="numeric" value={d.perTeacher} disabled={!canEdit} onChange={(e) => set('perTeacher', e.target.value.replace(/\D/g, ''))} />
          </Field>
          <Field label="Professor de uso alto, Core (R$/mês)" error={errors.core} hint="20 planos, 10 bancos e 8 avaliações, com 50% de folga (R$ 2,15).">
            <input className="input" inputMode="decimal" value={d.core} disabled={!canEdit} onChange={(e) => set('core', e.target.value)} />
          </Field>
          <Field label="Professor de uso alto, Gestão (R$/mês)" error={errors.gestao} hint="Core + 20 materiais, 10 quizzes e 10 edições, com 50% de folga (R$ 3,00).">
            <input className="input" inputMode="decimal" value={d.gestao} disabled={!canEdit} onChange={(e) => set('gestao', e.target.value)} />
          </Field>
        </FormGrid>
        {ok && (
          <p className="muted small">
            Exemplo, escola de 400 alunos: Core {formatCents(reserveExample(400, correction, core, perTeacher))}/mês · Gestão{' '}
            {formatCents(reserveExample(400, correction, gestao, perTeacher))}/mês. Convertido em dólar pelo câmbio do cadastro.
          </p>
        )}
        {p.updated_at && !p.updated_at.startsWith('0001') && (
          <p className="muted small">
            Alterado em {formatDateTime(p.updated_at)}
            {p.updated_by ? ` por ${p.updated_by}` : ''}.
          </p>
        )}
      </div>
    </Card>
  )
}
