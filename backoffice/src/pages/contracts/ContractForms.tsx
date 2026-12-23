import { useState, type ReactNode } from 'react'
import { contractOpsApi, type Contract, type ContractEditBody, type ContractEditPlan, type ContractMode, type ContractView, type RegisterContractBody, type RenewBody } from '@/api/contractOps'
import { errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents, formatDate } from '@/utils/format'
import { centsToInput, isISODate, isMonth, monthShort, parseMoney, plural, toInt } from '../finance/money'
import { commercialApi } from '@/api/commercial'
import { useAsync } from '@/hooks/useAsync'
import { useModuleCatalog } from '@/hooks/useModuleCatalog'
import { PlanChooser } from './PlanChooser'
import { correctionsOf } from './ProposalEditorPage'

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

const MAX_STUDENTS = 1_000_000

/** Alunos: obrigatório por aluno (1 a 1.000.000); no valor fechado, vazio = 0. */
function checkCommon(e: Errors, f: { students: string; day: string }, perStudent: boolean) {
  const students = !perStudent && !f.students.trim() ? 0 : toInt(f.students)
  const day = toInt(f.day)
  if (perStudent ? !(students >= 1 && students <= MAX_STUDENTS) : !(students >= 0 && students <= MAX_STUDENTS)) {
    e.students = perStudent ? 'Use de 1 a 1.000.000 alunos.' : 'Use até 1.000.000 alunos (ou deixe vazio).'
  }
  if (!(day >= 1 && day <= 28)) e.day = 'Use um dia de 1 a 28.'
  return { students, day }
}

const STUDENTS_HINT = 'Mudar os alunos recalcula o mensal: preço por aluno × alunos, nunca abaixo do mínimo do plano.'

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
    mode: 'por_aluno' as ContractMode, plan_ids: [] as string[], plan_corrections: {} as Record<string, string>, setup_fee: true, students: '', upfront: false, pilot: false,
    value: '', fixed_period: 'mes' as 'mes' | 'ano', starts_on: view.today, months: '12', day: '10', notes: '',
  })
  const [errors, setErrors] = useState<Errors>({})
  const [body, setBody] = useState<RegisterContractBody | null>(null)
  const plans = useAsync(() => commercialApi.plans().then((r) => r.items.filter((p) => p.status === 'active')), [])
  const chosen = (plans.data ?? []).filter((p) => f.plan_ids.includes(p.id))
  const catalog = useModuleCatalog().data?.catalog ?? []
  const set = (patch: Partial<typeof f>) => setF((x) => ({ ...x, ...patch }))
  const fixed = f.mode === 'valor_fechado'

  function review() {
    const e: Errors = {}
    const { students, day } = checkCommon(e, f, !fixed)
    const months = toInt(f.months)
    if (!f.plan_ids.length) e.plan_ids = 'Escolha ao menos um plano.'
    for (const p of chosen.filter((x) => x.pricing === 'por_correcao')) {
      const n = Number(f.plan_corrections[p.id] ?? p.min_corrections)
      if (!(n >= (p.min_corrections ?? 1))) e[`corr_${p.id}`] = `O mínimo é ${(p.min_corrections ?? 0).toLocaleString('pt-BR')} correções por mês.`
    }
    if (!(months >= 1 && months <= 60)) e.months = 'Use de 1 a 60 meses.'
    if (!isISODate(f.starts_on)) e.starts_on = 'Informe o início.'
    const cents = fixed ? parseMoney(f.value) : 0
    if (fixed && !(cents > 0)) e.value = 'Informe o valor combinado, como 3.500,00.'
    const upfront = !fixed && f.upfront
    if (upfront && months % 12 !== 0) e.upfront = 'À vista só com duração em anos completos (12, 24, 36… meses).'
    if (f.pilot && upfront) e.pilot = 'Escola-piloto não combina com pagamento anual à vista.'
    else if (f.pilot && fixed && f.fixed_period === 'ano') e.pilot = 'Escola-piloto não combina com valor fechado por ano.'
    if (f.notes.length > 2000) e.notes = 'Até 2.000 caracteres.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBody({
      terms: {
        mode: f.mode, package: '', plan_ids: f.plan_ids, plan_corrections: correctionsOf(f), no_setup_fee: !f.setup_fee, students, upfront, pilot: f.pilot,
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
          {chosen.map((p) => p.name).join(' + ') || 'Plano'}
          {body.terms.students ? `, ${plural(body.terms.students, 'aluno', 'alunos')}` : ''}, professores ilimitados, por {plural(body.terms.months, 'mês', 'meses')} a partir de{' '}
          {formatDate(body.starts_on)}, vencimento no dia {body.billing_day}
          {fixed ? `, ${formatCents(body.terms.fixed_cents)} por ${body.terms.fixed_period === 'ano' ? 'ano' : 'mês'}` : ', preço dos planos somados'}
          {body.terms.upfront ? ', pagamento anual à vista' : ''}
          {body.terms.pilot ? ', escola-piloto (implantação isenta)' : body.terms.no_setup_fee ? ', sem implantação' : ''}. As mensalidades da vigência são criadas pelo sistema.
        </p>
      ) : (
        <>
          <p className="muted">Para cliente que fechou fora do sistema: o backend registra a proposta aceita por trás e cria as mensalidades.</p>
          <FormGrid>
            <Field label="Forma de cobrança">
              <select className="input" value={f.mode} onChange={(e) => set({ mode: e.target.value as ContractMode })}>
                <option value="por_aluno">Por aluno (preço do plano)</option>
                <option value="valor_fechado">Valor fechado</option>
              </select>
            </Field>
            <div className="field field--wide">
              <span className="field__label">Planos *</span>
              <span className="field__hint">{plans.error ?? 'Um plano principal e quantos adicionais quiser. Os preços somam.'}</span>
              <PlanChooser
                plans={plans.data ?? []}
                catalog={catalog}
                value={f.plan_ids}
                onChange={(ids) => set({ plan_ids: ids })}
                corrections={f.plan_corrections}
                onCorrections={(c) => set({ plan_corrections: c })}
                correctionErrors={Object.fromEntries(Object.entries(errors).filter(([k]) => k.startsWith('corr_')).map(([k, v]) => [k.slice(5), v ?? '']))}
                error={errors.plan_ids}
              />
            </div>
            <Field label="Alunos" required={!fixed} error={errors.students} hint={fixed ? 'Opcional no valor fechado.' : 'Professores são ilimitados.'}>
              <input className="input" inputMode="numeric" value={f.students} onChange={(e) => set({ students: digits(e.target.value) })} />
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
            {!fixed && (
              <CheckField label="Pagamento anual à vista" checked={f.upfront} onChange={(v) => set({ upfront: v })} error={errors.upfront} />
            )}
            <CheckField label="Cobrar implantação" hint="Na primeira mensalidade, pelo valor das condições comerciais." checked={f.setup_fee && !f.pilot} onChange={(v) => set({ setup_fee: v })} />
            <CheckField label="Escola-piloto" hint="Implantação isenta e desconto nos primeiros meses." checked={f.pilot} onChange={(v) => set({ pilot: v })} error={errors.pilot} />
            <Field label="Observações" error={errors.notes} wide>
              <textarea className="input" rows={3} maxLength={2000} value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
            </Field>
          </FormGrid>
        </>
      )}
    </TwoStep>
  )
}

/** Caixa de seleção no grid do formulário, com dica e erro. */
function CheckField({ label, hint, checked, onChange, error }: { label: string; hint?: string; checked: boolean; onChange: (v: boolean) => void; error?: string }) {
  return (
    <div className="field">
      <label className="check">
        <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
        <span>{label}</span>
      </label>
      {hint && <span className="field__hint">{hint}</span>}
      {error && (
        <span className="field__error" role="alert">
          {error}
        </span>
      )}
    </div>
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
    students: c.students ? String(c.students) : '', day: String(c.billing_day), ends_on: c.ends_on, notes: c.notes ?? '',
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
    const { students, day } = checkCommon(e, f, c.mode === 'por_aluno')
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
    if (students !== c.students) body.students = students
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
            <Field label="Alunos" error={errors.students} hint={c.mode === 'por_aluno' ? STUDENTS_HINT : 'Opcional no valor fechado.'}>
              <input className="input" inputMode="numeric" value={f.students} onChange={(e) => set({ students: digits(e.target.value) })} />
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
            <Field label="Observações" error={errors.notes} wide>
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
  const [f, setF] = useState({ months: '12', students: c.students ? String(c.students) : '', day: String(c.billing_day), value: centsToInput(c.monthly_cents), notes: c.notes ?? '' })
  const [errors, setErrors] = useState<Errors>({})
  const [body, setBody] = useState<RenewBody | null>(null)
  const set = (patch: Partial<typeof f>) => setF((x) => ({ ...x, ...patch }))

  function review() {
    const e: Errors = {}
    const { students, day } = checkCommon(e, f, c.mode === 'por_aluno')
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
    if (students !== c.students) b.students = students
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
          Novo contrato de {plural(body.months, 'mês', 'meses')}, começando depois do fim do atual ({formatDate(c.ends_on)})
          {(body.students ?? c.students) > 0 ? `, com ${plural(body.students ?? c.students, 'aluno', 'alunos')}` : ''}. A renovação não cobra implantação nem repete o desconto de
          piloto. O contrato atual fica como renovado.
        </p>
      ) : (
        <FormGrid>
          <Field label="Duração (meses)" required error={errors.months}>
            <input className="input" inputMode="numeric" value={f.months} onChange={(e) => set({ months: digits(e.target.value) })} />
          </Field>
          <Field label="Alunos" error={errors.students} hint={c.mode === 'por_aluno' ? STUDENTS_HINT : 'Opcional no valor fechado.'}>
            <input className="input" inputMode="numeric" value={f.students} onChange={(e) => set({ students: digits(e.target.value) })} />
          </Field>
          <Field label="Dia do vencimento" error={errors.day}>
            <input className="input" inputMode="numeric" value={f.day} onChange={(e) => set({ day: digits(e.target.value) })} />
          </Field>
          {fixedMonthly(c) && (
            <Field label="Valor por mês (R$)" error={errors.value}>
              <input className="input" inputMode="decimal" value={f.value} onChange={(e) => set({ value: e.target.value })} />
            </Field>
          )}
          <Field label="Observações" wide>
            <textarea className="input" rows={3} maxLength={2000} value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
          </Field>
        </FormGrid>
      )}
    </TwoStep>
  )
}
