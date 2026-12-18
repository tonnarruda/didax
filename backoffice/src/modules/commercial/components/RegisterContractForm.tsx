import { useState } from 'react'
import { Button, Card, ConfirmDialog, FormField } from '@/components'
import { formatDate } from '@/utils/format'
import { commercialApi } from '../services/api'
import type { RegisterContractBody } from '../types'
import { PACKAGES, planLabel, plural } from '../utils/labels'
import { emptyRegisterForm, validateRegister, type Errors, type RegisterForm } from '../validations/contract'
import { todayISO } from '../validations/money'
import type { ContractFormProps } from './types'

/**
 * Cadastro direto do contrato (cliente que fechou fora do sistema). O backend
 * gera a proposta aceita por trás e a aplica. No modo por professor o preço
 * sai da tabela de preços, no servidor.
 */
export function RegisterContractForm({ view, run, busy, onSaved, onCancel }: ContractFormProps) {
  const [form, setForm] = useState<RegisterForm>(() => emptyRegisterForm(view.today || todayISO()))
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<RegisterContractBody | null>(null)
  const set = (patch: Partial<RegisterForm>) => setForm((f) => ({ ...f, ...patch }))
  const digits = (v: string) => v.replace(/\D/g, '')
  const fixed = form.mode === 'valor_fechado'

  function submit(e: React.FormEvent) {
    e.preventDefault()
    const r = validateRegister(form)
    if (r.errors) return setErrors(r.errors)
    setErrors({})
    setPending(r.body)
  }

  async function confirm() {
    if (!pending) return
    const body = pending
    const v = await run(() => commercialApi.registerContract(view.school_id, body), 'Contrato cadastrado.')
    setPending(null)
    if (v) onSaved(v)
  }

  return (
    <Card title="Cadastrar contrato">
      <form onSubmit={submit} noValidate aria-label="Cadastrar contrato">
        <div className="form-grid">
          <FormField label="Forma de cobrança">
            <select className="input" value={form.mode} onChange={(e) => set({ mode: e.target.value as RegisterForm['mode'] })}>
              <option value="valor_fechado">Valor fechado</option>
              <option value="por_professor">Por professor (preço da tabela)</option>
            </select>
          </FormField>
          <FormField label="Plano">
            <select className="input" value={form.package} onChange={(e) => set({ package: e.target.value })}>
              {PACKAGES.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.label}
                </option>
              ))}
            </select>
          </FormField>
          <FormField label="Vagas de professor" required error={errors.teachers}>
            <input className="input" inputMode="numeric" value={form.teachers} onChange={(e) => set({ teachers: digits(e.target.value) })} />
          </FormField>
          <FormField label="Créditos de IA por professor (mês)" error={errors.credits_per_teacher}>
            <input className="input" inputMode="numeric" value={form.credits_per_teacher} onChange={(e) => set({ credits_per_teacher: digits(e.target.value) })} />
          </FormField>
          {fixed && (
            <>
              <FormField label="Valor combinado (R$)" required error={errors.value}>
                <input className="input" inputMode="decimal" value={form.value} onChange={(e) => set({ value: e.target.value })} />
              </FormField>
              <FormField label="Periodicidade">
                <select className="input" value={form.fixed_period} onChange={(e) => set({ fixed_period: e.target.value as 'mes' | 'ano' })}>
                  <option value="mes">Mensal</option>
                  <option value="ano">Anual</option>
                </select>
              </FormField>
            </>
          )}
          <FormField label="Início" required error={errors.starts_on}>
            <input className="input" type="date" value={form.starts_on} onChange={(e) => set({ starts_on: e.target.value })} />
          </FormField>
          <FormField label="Duração (meses)" required error={errors.months}>
            <input className="input" inputMode="numeric" value={form.months} onChange={(e) => set({ months: digits(e.target.value) })} />
          </FormField>
          <FormField label="Dia do vencimento" required error={errors.billing_day}>
            <input className="input" inputMode="numeric" value={form.billing_day} onChange={(e) => set({ billing_day: digits(e.target.value) })} />
          </FormField>
          <label className="field">
            <span className="field__label">Letramento (módulo adicional)</span>
            <span>
              <input type="checkbox" checked={form.fluency} onChange={(e) => set({ fluency: e.target.checked })} /> Incluir Letramento
            </span>
          </label>
          {form.fluency && (
            <FormField label="Professores com Letramento" error={errors.letramento_teachers} hint="Vazio = todas as vagas.">
              <input className="input" inputMode="numeric" value={form.letramento_teachers} onChange={(e) => set({ letramento_teachers: digits(e.target.value) })} />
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
            Cadastrar contrato
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={!!pending}
        title="Cadastrar o contrato desta escola?"
        message={
          pending
            ? `${planLabel(pending.terms)}, ${plural(pending.terms.teachers, 'vaga', 'vagas')} de professor, por ${plural(pending.terms.months, 'mês', 'meses')} a partir de ${formatDate(pending.starts_on)}, vencimento no dia ${pending.billing_day}. As mensalidades da vigência são criadas pelo sistema.`
            : ''
        }
        confirmLabel="Cadastrar contrato"
        busy={busy}
        onConfirm={confirm}
        onCancel={() => setPending(null)}
      />
    </Card>
  )
}
