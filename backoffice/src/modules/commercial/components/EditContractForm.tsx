import { useState } from 'react'
import { Button, Card, ConfirmDialog, FormField, useToast } from '@/components'
import { commercialApi } from '../services/api'
import type { Contract, ContractEditBody, ContractEditPlan } from '../types'
import { monthShort, plural } from '../utils/labels'
import { editFormFrom, fixedMonthly, validateEdit, type EditForm, type Errors } from '../validations/contract'
import type { ContractFormProps } from './types'

/** Frases da prévia a partir do plano que o backend devolveu (ED-03). Só texto. */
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

/**
 * Edição do contrato com prévia: PUT ?preview=1 mostra o efeito nas
 * mensalidades; só depois da confirmação grava a versão nova. A data de
 * vigência (mês a partir do qual vale) é obrigatória (§3.4).
 */
export function EditContractForm({ contract: c, run, busy, onSaved, onCancel }: ContractFormProps & { contract: Contract }) {
  const toast = useToast()
  const [form, setForm] = useState<EditForm>(() => editFormFrom(c))
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<{ body: ContractEditBody; plan: ContractEditPlan } | null>(null)
  const [blocked, setBlocked] = useState('')
  const set = (patch: Partial<EditForm>) => setForm((f) => ({ ...f, ...patch }))
  const digits = (v: string) => v.replace(/\D/g, '')

  async function preview(e: React.FormEvent) {
    e.preventDefault()
    setBlocked('')
    const r = validateEdit(c, form)
    if (r.errors) return setErrors(r.errors)
    setErrors({})
    if (!r.body) return toast.info('Nada mudou no contrato.')
    const body = r.body
    const plan = await run(() => commercialApi.previewEdit(c.school_id, body))
    if (!plan) return
    if (plan.blocked?.length) {
      setBlocked(`Não dá para aplicar: ${plan.blocked.map(monthShort).join(', ')} já têm pagamento ou ajuste. Estorne antes.`)
      return
    }
    setPending({ body, plan })
  }

  async function confirm() {
    if (!pending) return
    const v = await run(() => commercialApi.updateContract(c.school_id, pending.body), 'Contrato alterado: nova versão registrada.')
    setPending(null)
    if (v) onSaved(v)
  }

  return (
    <Card title="Editar contrato">
      <form onSubmit={preview} noValidate aria-label="Editar contrato">
        <p className="muted">A alteração cria uma nova versão; as mensalidades anteriores à data de vigência continuam com o valor da época.</p>
        {blocked && (
          <p className="notice" role="alert">
            {blocked}
          </p>
        )}
        <div className="form-grid">
          <FormField label="Data de vigência da alteração (mês)" required error={errors.effective_from} hint="A partir de qual mês o novo valor vale.">
            <input className="input" type="month" value={form.effective_from} onChange={(e) => set({ effective_from: e.target.value })} />
          </FormField>
          <FormField label="Vagas de professor" error={errors.teachers}>
            <input className="input" inputMode="numeric" value={form.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />
          </FormField>
          <FormField label="Créditos de IA por professor (mês)" error={errors.credits_per_teacher}>
            <input className="input" inputMode="numeric" value={form.credits_per_teacher} onChange={(e) => set({ credits_per_teacher: digits(e.target.value) })} />
          </FormField>
          <FormField label="Dia do vencimento" error={errors.billing_day} hint="De 1 a 28.">
            <input className="input" inputMode="numeric" value={form.billing_day} onChange={(e) => set({ billing_day: digits(e.target.value) })} />
          </FormField>
          <FormField label="Fim da vigência" error={errors.ends_on}>
            <input className="input" type="date" value={form.ends_on} onChange={(e) => set({ ends_on: e.target.value })} />
          </FormField>
          {fixedMonthly(c) && (
            <FormField label="Valor por mês (R$)" error={errors.value}>
              <input className="input" inputMode="decimal" value={form.value} onChange={(e) => set({ value: e.target.value })} />
            </FormField>
          )}
        </div>
        <FormField label="Condições comerciais" error={errors.notes}>
          <textarea className="input" rows={3} value={form.notes} onChange={(e) => set({ notes: e.target.value })} />
        </FormField>
        <div className="form-actions">
          <Button variant="ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" busy={busy}>
            Ver prévia
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={!!pending}
        title="Salvar a nova versão do contrato?"
        message={
          pending && (
            <ul>
              {editPlanLines(pending.plan, pending.body.effective_from).map((l) => (
                <li key={l}>{l}</li>
              ))}
            </ul>
          )
        }
        confirmLabel="Salvar contrato"
        busy={busy}
        onConfirm={confirm}
        onCancel={() => setPending(null)}
      />
    </Card>
  )
}
