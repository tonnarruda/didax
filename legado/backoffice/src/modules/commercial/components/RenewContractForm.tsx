import { useState } from 'react'
import { Button, Card, ConfirmDialog, FormField } from '@/components'
import { formatDate } from '@/utils/format'
import { commercialApi } from '../services/api'
import type { Contract, RenewBody } from '../types'
import { fixedMonthly, renewFormFrom, validateRenew, type Errors, type RenewForm } from '../validations/contract'
import type { ContractFormProps } from './types'

/** Renovação: cria o contrato que sucede o vigente (POST /contract/renew). */
export function RenewContractForm({ contract: c, run, busy, onSaved, onCancel }: ContractFormProps & { contract: Contract }) {
  const [form, setForm] = useState<RenewForm>(() => renewFormFrom(c))
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<RenewBody | null>(null)
  const set = (patch: Partial<RenewForm>) => setForm((f) => ({ ...f, ...patch }))
  const digits = (v: string) => v.replace(/\D/g, '')

  function submit(e: React.FormEvent) {
    e.preventDefault()
    const r = validateRenew(c, form)
    if (r.errors) return setErrors(r.errors)
    setErrors({})
    setPending(r.body)
  }

  async function confirm() {
    if (!pending) return
    const body = pending
    const v = await run(() => commercialApi.renewContract(c.school_id, body), 'Contrato renovado. As novas mensalidades já aparecem abaixo.')
    setPending(null)
    if (v) onSaved(v)
  }

  return (
    <Card title="Renovar contrato">
      <form onSubmit={submit} noValidate aria-label="Renovar contrato">
        <p className="muted">O novo contrato começa no dia seguinte ao fim do atual ({formatDate(c.ends_on)}).</p>
        <div className="form-grid">
          <FormField label="Duração (meses)" required error={errors.months}>
            <input className="input" inputMode="numeric" value={form.months} onChange={(e) => set({ months: digits(e.target.value) })} />
          </FormField>
          <FormField label="Vagas de professor" error={errors.teachers}>
            <input className="input" inputMode="numeric" value={form.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />
          </FormField>
          <FormField label="Créditos de IA por professor (mês)" error={errors.credits_per_teacher}>
            <input className="input" inputMode="numeric" value={form.credits_per_teacher} onChange={(e) => set({ credits_per_teacher: digits(e.target.value) })} />
          </FormField>
          <FormField label="Dia do vencimento" error={errors.billing_day}>
            <input className="input" inputMode="numeric" value={form.billing_day} onChange={(e) => set({ billing_day: digits(e.target.value) })} />
          </FormField>
          {fixedMonthly(c) && (
            <FormField label="Valor por mês (R$)" error={errors.value}>
              <input className="input" inputMode="decimal" value={form.value} onChange={(e) => set({ value: e.target.value })} />
            </FormField>
          )}
        </div>
        <FormField label="Condições comerciais">
          <textarea className="input" rows={3} value={form.notes} onChange={(e) => set({ notes: e.target.value })} />
        </FormField>
        <div className="form-actions">
          <Button variant="ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" busy={busy}>
            Renovar
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={!!pending}
        title="Renovar o contrato?"
        message={`Será criado um contrato de ${pending?.months ?? ''} meses, com as mensalidades da nova vigência.`}
        confirmLabel="Renovar contrato"
        busy={busy}
        onConfirm={confirm}
        onCancel={() => setPending(null)}
      />
    </Card>
  )
}
