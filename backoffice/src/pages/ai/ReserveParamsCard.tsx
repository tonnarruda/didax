import { useEffect, useState } from 'react'
import { aiOpsApi, type AIReserveParams } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Button, Card, ErrorState, Field, FormGrid, LoadingState, useToast } from '@/ui'
import { formatCents, formatDateTime } from '@/utils/format'
import { centsToInput, parseMoney } from '../finance/money'

/**
 * Recursos com IA do professor (DIDAX-COM-004): a reserva soma os do plano.
 * As dicas trazem a base medida do DIDAX-COM-001 §4.1, com 50% de folga.
 */
export const TEACHER_MODULES = [
  { key: 'planejamento', label: 'Planos de aula', hint: '20 planos × R$ 0,022, com folga (R$ 0,66).' },
  { key: 'avaliacoes', label: 'Questões e avaliações', hint: '10 bancos e 8 avaliações, com folga (R$ 1,49).' },
  { key: 'materiais', label: 'Materiais', hint: '20 slides ou fichas × R$ 0,008, com folga (R$ 0,24).' },
  { key: 'quiz_ao_vivo', label: 'Quiz ao vivo', hint: '20 quizzes e edições × R$ 0,0185, com folga (R$ 0,56).' },
]

const CORE_IA = ['planejamento', 'avaliacoes']

type Draft = { correction: string; perTeacher: string } & Record<string, string>

const draftOf = (p: AIReserveParams): Draft => ({
  correction: centsToInput(p.correction_per_student_cents),
  perTeacher: String(p.students_per_teacher),
  ...Object.fromEntries(TEACHER_MODULES.map((m) => [m.key, centsToInput(p.teacher_module_cents?.[m.key] ?? 0)])),
})

/** Exemplo de escola com os parâmetros digitados, para conferir a conta. */
export function reserveExample(students: number, correctionCents: number, teacherCents: number, perTeacher: number): number {
  if (perTeacher < 1) return 0
  return students * correctionCents + Math.ceil(students / perTeacher) * teacherCents
}

/**
 * Parâmetros da reserva de IA na Anthropic por escola (DIDAX-COM-001 §4.1):
 * correção por aluno (só com o recurso Correção) + planejamento do professor
 * de uso alto, somando os recursos de IA do plano. Plano só de Letramento não
 * tem reserva: o pacote paga.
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
  const set = (k: string, v: string) => setD((x) => (x ? { ...x, [k]: v } : x))
  const correction = parseMoney(d.correction)
  const perTeacher = /^\d+$/.test(d.perTeacher) ? Number(d.perTeacher) : 0
  const cents = Object.fromEntries(TEACHER_MODULES.map((m) => [m.key, parseMoney(d[m.key])]))
  const valid = (v: number) => Number.isFinite(v) && v >= 0
  const sum = (keys: string[]) => keys.reduce((s, k) => s + (cents[k] ?? 0), 0)

  async function save() {
    const e: Record<string, string> = {}
    if (!valid(correction)) e.correction = 'Use um valor como 0,25.'
    for (const m of TEACHER_MODULES) if (!valid(cents[m.key])) e[m.key] = 'Use um valor como 0,66.'
    if (perTeacher < 1 || perTeacher > 1000) e.perTeacher = 'De 1 a 1.000 alunos.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    try {
      const saved = await aiOpsApi.saveReserveParams({
        correction_per_student_cents: correction,
        teacher_module_cents: cents,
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

  const ok = valid(correction) && TEACHER_MODULES.every((m) => valid(cents[m.key])) && perTeacher > 0
  const p = state.data
  return (
    <Card
      title="Reserva de IA por escola (Anthropic)"
      subtitle="Quanto separar do saldo da Anthropic para cada contrato, no uso pesado do DIDAX-COM-001 §4.1. A conta soma os recursos de IA do plano; o Letramento fica fora, pago pelo pacote."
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
          <Field label="Correção por aluno/mês (R$)" error={errors.correction} hint="Só com o recurso Correção. Uso pesado: 2 provas de 20 discursivas (R$ 0,25).">
            <input className="input" inputMode="decimal" value={d.correction} disabled={!canEdit} onChange={(e) => set('correction', e.target.value)} />
          </Field>
          <Field label="Alunos por professor" error={errors.perTeacher} hint="Estima os professores, que são ilimitados (COM-001 §6: 20).">
            <input className="input" inputMode="numeric" value={d.perTeacher} disabled={!canEdit} onChange={(e) => set('perTeacher', e.target.value.replace(/\D/g, ''))} />
          </Field>
          <p className="form-section">Professor de uso alto, por recurso (R$/mês)</p>
          {TEACHER_MODULES.map((m) => (
            <Field key={m.key} label={m.label} error={errors[m.key]} hint={m.hint}>
              <input className="input" inputMode="decimal" value={d[m.key]} disabled={!canEdit} onChange={(e) => set(m.key, e.target.value)} />
            </Field>
          ))}
        </FormGrid>
        {ok && (
          <p className="muted small">
            Exemplo, escola de 400 alunos: Core {formatCents(reserveExample(400, correction, sum(CORE_IA), perTeacher))}/mês · Core + Gestão{' '}
            {formatCents(reserveExample(400, correction, sum(TEACHER_MODULES.map((m) => m.key)), perTeacher))}/mês · só Letramento R$ 0,00 (sem franquia).
            Convertido em dólar pelo câmbio do cadastro.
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
