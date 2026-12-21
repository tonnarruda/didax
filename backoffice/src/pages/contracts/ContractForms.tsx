import { useState, type ReactNode } from 'react'
import { contractOpsApi, type Contract, type ContractEditBody, type ContractEditPlan, type ContractMode, type ContractView, type RegisterContractBody, type RenewBody } from '@/api/contractOps'
import { errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents, formatDate } from '@/utils/format'
import { centsToInput, isISODate, isMonth, monthShort, parseMoney, plural, toInt } from '../finance/money'
import { LETRAMENTO_LABEL, PACKAGES, planLevelLabel } from './labels'

/**
 * Formulários do contrato da escola (SPEC-024/026): cadastrar, editar com
 * prévia, encerrar e renovar. Só checam preenchimento; quem decide é o backend.
 */

type Errors = Record<string, string>
interface FormProps {
  view: ContractView
  onClose: () => void
  onSaved: (v: ContractView) => void
}

const digits = (v: string) => v.replace(/\D/g, '')

/** Contrato com valor digitado por mês (valor fechado mensal). */
export const fixedMonthly = (c: Pick<Contract, 'mode' | 'annual_cents'>) => c.mode === 'valor_fechado' && !(c.annual_cents > 0)

function checkCommon(e: Errors, f: { teachers: string; credits: string; day: string }) {
  const teachers = toInt(f.teachers)
  const credits = toInt(f.credits)
  const day = toInt(f.day)
  if (!(teachers >= 1 && teachers <= 5000)) e.teachers = 'Use de 1 a 5.000 professores.'
  if (!(credits >= 0 && credits <= 10000)) e.credits = 'Use de 0 a 10.000 créditos.'
  if (!(day >= 1 && day <= 28)) e.day = 'Use um dia de 1 a 28.'
  return { teachers, credits, day }
}

function useAction() {
  const toast = useToast()
  const [busy, setBusy] = useState(false)
  async function run<T>(fn: () => Promise<T>, success?: string): Promise<T | undefined> {
    setBusy(true)
    try {
      const r = await fn()
      if (success) toast.success(success)
      return r
    } catch (err) {
      toast.error(errorMessage(err))
      return undefined
    } finally {
      setBusy(false)
    }
  }
  return { run, busy }
}

function TwoStep({ title, confirming, busy, onBack, onClose, onReview, onConfirm, reviewLabel = 'Revisar', confirmLabel, danger, children }: {
  title: string
  confirming: boolean
  busy: boolean
  onBack: () => void
  onClose: () => void
  onReview: () => void
  onConfirm: () => void
  reviewLabel?: string
  confirmLabel: string
  danger?: boolean
  children: ReactNode
}) {
  return (
    <Modal
      wide
      title={title}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={confirming ? onBack : onClose}>
            {confirming ? 'Voltar' : 'Cancelar'}
          </Button>
          {confirming ? (
            <Button variant={danger ? 'danger' : 'primary'} busy={busy} onClick={onConfirm}>
              {confirmLabel}
            </Button>
          ) : (
            <Button variant="primary" busy={busy} onClick={onReview}>
              {reviewLabel}
            </Button>
          )}
        </>
      }
    >
      <form
        className="stack"
        noValidate
        onSubmit={(e) => {
          e.preventDefault()
          if (confirming) onConfirm()
          else onReview()
        }}
      >
        {children}
      </form>
    </Modal>
  )
}

// --- Cadastrar ----------------------------------------------------------

export function RegisterContractForm({ view, onClose, onSaved }: FormProps) {
  const { run, busy } = useAction()
  const [f, setF] = useState({
    mode: 'valor_fechado' as ContractMode, package: 'core', fluency: false, teachers: '', letramento: '', credits: '100',
    value: '', fixed_period: 'mes' as 'mes' | 'ano', starts_on: view.today, months: '12', day: '10', notes: '',
  })
  const [errors, setErrors] = useState<Errors>({})
  const [body, setBody] = useState<RegisterContractBody | null>(null)
  const set = (patch: Partial<typeof f>) => setF((x) => ({ ...x, ...patch }))
  const fixed = f.mode === 'valor_fechado'

  function review() {
    const e: Errors = {}
    const { teachers, credits, day } = checkCommon(e, f)
    const months = toInt(f.months)
    if (!(months >= 1 && months <= 60)) e.months = 'Use de 1 a 60 meses.'
    if (!isISODate(f.starts_on)) e.starts_on = 'Informe o início.'
    const lt = f.fluency && f.letramento.trim() ? toInt(f.letramento) : f.fluency ? teachers : 0
    if (f.fluency && !(lt >= 1 && lt <= teachers)) e.letramento = 'De 1 até o total de professores.'
    const cents = fixed ? parseMoney(f.value) : 0
    if (fixed && !(cents > 0)) e.value = 'Informe o valor combinado, como 3.500,00.'
    if (f.notes.length > 2000) e.notes = 'Até 2.000 caracteres.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBody({
      terms: {
        mode: f.mode, package: f.package, fluency: f.fluency, letramento_teachers: lt, teachers, credits_per_teacher: credits,
        fixed_cents: cents, fixed_period: fixed ? f.fixed_period : '', months, notes: f.notes.trim(),
      },
      starts_on: f.starts_on,
      billing_day: day,
    })
  }

  return (
    <TwoStep
      title="Cadastrar contrato"
      confirming={!!body}
      busy={busy}
      onBack={() => setBody(null)}
      onClose={onClose}
      onReview={review}
      confirmLabel="Cadastrar contrato"
      onConfirm={async () => {
        if (!body) return
        const v = await run(() => contractOpsApi.registerContract(view.school_id, body), 'Contrato cadastrado.')
        if (v) {
          onSaved(v)
          onClose()
        }
      }}
    >
      {body ? (
        <p className="notice">
          {planLevelLabel(body.terms.package, body.terms.fluency)}, {plural(body.terms.teachers, 'vaga', 'vagas')} de professor, por {plural(body.terms.months, 'mês', 'meses')} a partir de{' '}
          {formatDate(body.starts_on)}, vencimento no dia {body.billing_day}
          {fixed ? `, ${formatCents(body.terms.fixed_cents)} por ${body.terms.fixed_period === 'ano' ? 'ano' : 'mês'}` : ', preço da tabela'}. As mensalidades da vigência são criadas pelo sistema.
        </p>
      ) : (
        <>
          <p className="muted">Para cliente que fechou fora do sistema: o backend registra a proposta aceita por trás e cria as mensalidades.</p>
          <FormGrid>
            <Field label="Forma de cobrança">
              <select className="input" value={f.mode} onChange={(e) => set({ mode: e.target.value as ContractMode })}>
                <option value="valor_fechado">Valor fechado</option>
                <option value="por_professor">Por professor (preço da tabela)</option>
              </select>
            </Field>
            <Field label="Nível">
              <select className="input" value={f.package} onChange={(e) => set({ package: e.target.value })}>
                {PACKAGES.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.label}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Vagas de professor" required error={errors.teachers}>
              <input className="input" inputMode="numeric" value={f.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />
            </Field>
            <Field label="Créditos de IA por professor/mês" error={errors.credits}>
              <input className="input" inputMode="numeric" value={f.credits} onChange={(e) => set({ credits: digits(e.target.value) })} />
            </Field>
            {fixed && (
              <>
                <Field label="Valor combinado (R$)" required error={errors.value}>
                  <input className="input" inputMode="decimal" placeholder="0,00" value={f.value} onChange={(e) => set({ value: e.target.value })} />
                </Field>
                <Field label="O valor é por">
                  <select className="input" value={f.fixed_period} onChange={(e) => set({ fixed_period: e.target.value as 'mes' | 'ano' })}>
                    <option value="mes">Mês</option>
                    <option value="ano">Ano</option>
                  </select>
                </Field>
              </>
            )}
            <Field label="Início" required error={errors.starts_on}>
              <input className="input" type="date" value={f.starts_on} onChange={(e) => set({ starts_on: e.target.value })} />
            </Field>
            <Field label="Duração (meses)" required error={errors.months}>
              <input className="input" inputMode="numeric" value={f.months} onChange={(e) => set({ months: digits(e.target.value) })} />
            </Field>
            <Field label="Dia do vencimento" required error={errors.day} hint="De 1 a 28.">
              <input className="input" inputMode="numeric" value={f.day} onChange={(e) => set({ day: digits(e.target.value) })} />
            </Field>
            <label className="check">
              <input type="checkbox" checked={f.fluency} onChange={(e) => set({ fluency: e.target.checked })} />
              <span>Incluir {LETRAMENTO_LABEL}</span>
            </label>
            {f.fluency && (
              <Field label={`Professores com ${LETRAMENTO_LABEL}`} error={errors.letramento} hint="Vazio = todas as vagas.">
                <input className="input" inputMode="numeric" value={f.letramento} onChange={(e) => set({ letramento: digits(e.target.value) })} />
              </Field>
            )}
            <Field label="Condições comerciais" error={errors.notes} wide>
              <textarea className="input" rows={3} maxLength={2000} value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
            </Field>
          </FormGrid>
        </>
      )}
    </TwoStep>
  )
}

// --- Editar com prévia -------------------------------------------------------

export function editPlanLines(plan: ContractEditPlan, from: string): string[] {
  const months = (l: string[]) => l.map(monthShort).join(', ')
  const out: string[] = []
  if (plan.update?.length) out.push(`${plural(plan.update.length, 'mensalidade passa', 'mensalidades passam')} a ter o valor novo a partir de ${monthShort(from)}.`)
  if (plan.kept?.length) out.push(`${months(plan.kept)} mantém o valor anterior por já ter pagamento ou ajuste.`)
  if (plan.added?.length) out.push(`Mensalidades novas no fim: ${months(plan.added)}.`)
  if (plan.cancel?.length) out.push(`Mensalidades canceladas: ${months(plan.cancel)}.`)
  if (!out.length) out.push('Nenhuma mensalidade muda de valor.')
  return out
}

export function EditContractForm({ view, contract: c, onClose, onSaved }: FormProps & { contract: Contract }) {
  const { run, busy } = useAction()
  const [f, setF] = useState({
    teachers: String(c.teachers), credits: String(c.credits_per_teacher), day: String(c.billing_day), ends_on: c.ends_on, notes: c.notes ?? '',
    value: centsToInput(c.monthly_cents), effective_from: '',
  })
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<{ body: ContractEditBody; plan: ContractEditPlan } | null>(null)
  const [notice, setNotice] = useState('')
  const set = (patch: Partial<typeof f>) => {
    setNotice('')
    setF((x) => ({ ...x, ...patch }))
  }

  async function review() {
    const e: Errors = {}
    const { teachers, credits, day } = checkCommon(e, f)
    if (!isISODate(f.ends_on)) e.ends_on = 'Informe a data de fim.'
    else if (f.ends_on < c.starts_on) e.ends_on = 'O fim não pode ser antes do início.'
    if (!isMonth(f.effective_from)) e.effective_from = 'Informe o mês a partir do qual a alteração vale.'
    let monthly: number | undefined
    if (fixedMonthly(c)) {
      monthly = parseMoney(f.value)
      if (!(monthly > 0)) e.value = 'Informe o valor por mês, como 3.500,00.'
    }
    if (f.notes.length > 2000) e.notes = 'Até 2.000 caracteres.'
    setErrors(e)
    if (Object.keys(e).length) return
    const body: ContractEditBody = { version: c.version, effective_from: f.effective_from }
    if (teachers !== c.teachers) body.teachers = teachers
    if (credits !== c.credits_per_teacher) body.credits_per_teacher = credits
    if (day !== c.billing_day) body.billing_day = day
    if (f.ends_on !== c.ends_on) body.ends_on = f.ends_on
    if (f.notes.trim() !== (c.notes ?? '')) body.notes = f.notes.trim()
    if (monthly !== undefined && monthly !== c.monthly_cents) body.monthly_cents = monthly
    if (Object.keys(body).length <= 2) {
      setNotice('Nada mudou no contrato.')
      return
    }
    const plan = await run(() => contractOpsApi.previewEdit(view.school_id, body))
    if (!plan) return
    if (plan.blocked?.length) {
      setNotice(`Não dá para aplicar: ${plan.blocked.map(monthShort).join(', ')} já têm pagamento ou ajuste. Estorne antes.`)
      return
    }
    setPending({ body, plan })
  }

  return (
    <TwoStep
      title="Editar contrato"
      confirming={!!pending}
      busy={busy}
      onBack={() => setPending(null)}
      onClose={onClose}
      onReview={() => void review()}
      reviewLabel="Ver prévia"
      confirmLabel="Salvar nova versão"
      onConfirm={async () => {
        if (!pending) return
        const v = await run(() => contractOpsApi.updateContract(view.school_id, pending.body), 'Contrato alterado: nova versão registrada.')
        if (v) {
          onSaved(v)
          onClose()
        }
      }}
    >
      {pending ? (
        <div className="notice">
          <p>Efeito nas mensalidades:</p>
          <ul className="ledger-preview">
            {editPlanLines(pending.plan, pending.body.effective_from).map((l) => (
              <li key={l}>{l}</li>
            ))}
          </ul>
        </div>
      ) : (
        <>
          <p className="muted">A alteração cria uma nova versão; as mensalidades anteriores ao mês de vigência continuam com o valor da época.</p>
          {notice && (
            <p className="notice notice--warn" role="alert">
              {notice}
            </p>
          )}
          <FormGrid>
            <Field label="Vale a partir de (mês)" required error={errors.effective_from}>
              <input className="input" type="month" value={f.effective_from} onChange={(e) => set({ effective_from: e.target.value })} />
            </Field>
            <Field label="Vagas de professor" error={errors.teachers}>
              <input className="input" inputMode="numeric" value={f.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />
            </Field>
            <Field label="Créditos de IA por professor/mês" error={errors.credits}>
              <input className="input" inputMode="numeric" value={f.credits} onChange={(e) => set({ credits: digits(e.target.value) })} />
            </Field>
            <Field label="Dia do vencimento" error={errors.day} hint="De 1 a 28.">
              <input className="input" inputMode="numeric" value={f.day} onChange={(e) => set({ day: digits(e.target.value) })} />
            </Field>
            <Field label="Fim da vigência" error={errors.ends_on}>
              <input className="input" type="date" value={f.ends_on} onChange={(e) => set({ ends_on: e.target.value })} />
            </Field>
            {fixedMonthly(c) && (
              <Field label="Valor por mês (R$)" error={errors.value}>
                <input className="input" inputMode="decimal" value={f.value} onChange={(e) => set({ value: e.target.value })} />
              </Field>
            )}
            <Field label="Condições comerciais" error={errors.notes} wide>
              <textarea className="input" rows={3} maxLength={2000} value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
            </Field>
          </FormGrid>
        </>
      )}
    </TwoStep>
  )
}

// --- Encerrar -------------------------------------------------------------

export function EndContractForm({ view, contract: c, onClose, onSaved }: FormProps & { contract: Contract }) {
  const { run, busy } = useAction()
  const today = view.today
  const [endedOn, setEndedOn] = useState(today)
  const [reason, setReason] = useState('')
  const [errors, setErrors] = useState<Errors>({})
  const [confirming, setConfirming] = useState(false)

  function review() {
    const e: Errors = {}
    if (!isISODate(endedOn)) e.ended_on = 'Informe a data do encerramento.'
    else if (endedOn < c.starts_on || endedOn > c.ends_on) e.ended_on = 'Use uma data dentro da vigência do contrato.'
    else if (today && endedOn > today) e.ended_on = 'O encerramento vale até hoje. Para terminar numa data futura, edite o fim da vigência.'
    if (!reason.trim()) e.reason = 'Diga o motivo do encerramento.'
    setErrors(e)
    if (!Object.keys(e).length) setConfirming(true)
  }

  return (
    <TwoStep
      title="Encerrar contrato"
      danger
      confirming={confirming}
      busy={busy}
      onBack={() => setConfirming(false)}
      onClose={onClose}
      onReview={review}
      confirmLabel="Encerrar contrato"
      onConfirm={async () => {
        const v = await run(() => contractOpsApi.endContract(view.school_id, { version: c.version, ended_on: endedOn, reason: reason.trim() }), 'Contrato encerrado.')
        if (v) {
          onSaved(v)
          onClose()
        }
      }}
    >
      {confirming ? (
        <p className="notice notice--danger">
          Encerrar o contrato em {formatDate(endedOn)}? As mensalidades depois dessa data são canceladas (o histórico fica). Motivo: {reason.trim()}. Esta operação não pode ser
          desfeita.
        </p>
      ) : (
        <FormGrid>
          <Field label="Data do encerramento" required error={errors.ended_on}>
            <input className="input" type="date" min={c.starts_on} max={today} value={endedOn} onChange={(e) => setEndedOn(e.target.value)} />
          </Field>
          <Field label="Motivo" required error={errors.reason} hint="Vai para o histórico e a auditoria.">
            <input className="input" value={reason} maxLength={200} onChange={(e) => setReason(e.target.value)} />
          </Field>
        </FormGrid>
      )}
    </TwoStep>
  )
}

// --- Renovar --------------------------------------------------------------

export function RenewContractForm({ view, contract: c, onClose, onSaved }: FormProps & { contract: Contract }) {
  const { run, busy } = useAction()
  const [f, setF] = useState({ months: '12', teachers: String(c.teachers), credits: String(c.credits_per_teacher), day: String(c.billing_day), value: centsToInput(c.monthly_cents), notes: c.notes ?? '' })
  const [errors, setErrors] = useState<Errors>({})
  const [body, setBody] = useState<RenewBody | null>(null)
  const set = (patch: Partial<typeof f>) => setF((x) => ({ ...x, ...patch }))

  function review() {
    const e: Errors = {}
    const { teachers, credits, day } = checkCommon(e, f)
    const months = toInt(f.months)
    if (!(months >= 1 && months <= 60)) e.months = 'Use de 1 a 60 meses.'
    let monthly: number | undefined
    if (fixedMonthly(c)) {
      monthly = parseMoney(f.value)
      if (!(monthly > 0)) e.value = 'Informe o valor por mês.'
    }
    setErrors(e)
    if (Object.keys(e).length) return
    const b: RenewBody = { version: c.version, months }
    if (teachers !== c.teachers) b.teachers = teachers
    if (credits !== c.credits_per_teacher) b.credits_per_teacher = credits
    if (day !== c.billing_day) b.billing_day = day
    if (monthly !== undefined && monthly !== c.monthly_cents) b.monthly_cents = monthly
    if (f.notes.trim() !== (c.notes ?? '')) b.notes = f.notes.trim()
    setBody(b)
  }

  return (
    <TwoStep
      title="Renovar contrato"
      confirming={!!body}
      busy={busy}
      onBack={() => setBody(null)}
      onClose={onClose}
      onReview={review}
      confirmLabel="Renovar"
      onConfirm={async () => {
        if (!body) return
        const v = await run(() => contractOpsApi.renewContract(view.school_id, body), 'Contrato renovado.')
        if (v) {
          onSaved(v)
          onClose()
        }
      }}
    >
      {body ? (
        <p className="notice">
          Novo contrato de {plural(body.months, 'mês', 'meses')}, começando depois do fim do atual ({formatDate(c.ends_on)}), com {plural(body.teachers ?? c.teachers, 'vaga', 'vagas')}{' '}
          de professor. O contrato atual fica como renovado.
        </p>
      ) : (
        <FormGrid>
          <Field label="Duração (meses)" required error={errors.months}>
            <input className="input" inputMode="numeric" value={f.months} onChange={(e) => set({ months: digits(e.target.value) })} />
          </Field>
          <Field label="Vagas de professor" error={errors.teachers}>
            <input className="input" inputMode="numeric" value={f.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />
          </Field>
          <Field label="Créditos de IA por professor/mês" error={errors.credits}>
            <input className="input" inputMode="numeric" value={f.credits} onChange={(e) => set({ credits: digits(e.target.value) })} />
          </Field>
          <Field label="Dia do vencimento" error={errors.day}>
            <input className="input" inputMode="numeric" value={f.day} onChange={(e) => set({ day: digits(e.target.value) })} />
          </Field>
          {fixedMonthly(c) && (
            <Field label="Valor por mês (R$)" error={errors.value}>
              <input className="input" inputMode="decimal" value={f.value} onChange={(e) => set({ value: e.target.value })} />
            </Field>
          )}
          <Field label="Condições comerciais" wide>
            <textarea className="input" rows={3} maxLength={2000} value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
          </Field>
        </FormGrid>
      )}
    </TwoStep>
  )
}
