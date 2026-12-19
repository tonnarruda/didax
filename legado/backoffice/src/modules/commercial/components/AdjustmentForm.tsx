import { useState } from 'react'
import { Button, Card, ConfirmDialog, FormField } from '@/components'
import { formatCents } from '@/utils/format'
import { commercialApi } from '../services/api'
import type { Charge } from '../types'
import { monthShort } from '../utils/labels'
import { validateAdjustment, type Errors } from '../validations/contract'
import type { ContractFormProps } from './types'

/** Desconto ou isenção numa mensalidade (POST /charges/{id}/adjustments). */
export function AdjustmentForm({ view, charge, run, busy, onSaved, onCancel }: ContractFormProps & { charge: Charge }) {
  const [form, setForm] = useState({ value: '', reason: '' })
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<{ amount_cents: number; reason: string } | null>(null)

  function submit(e: React.FormEvent) {
    e.preventDefault()
    const r = validateAdjustment(form, charge)
    if (r.errors) return setErrors(r.errors)
    setErrors({})
    setPending(r.body)
  }

  async function confirm() {
    if (!pending) return
    const body = { ...pending, ledger_version: view.ledger_version }
    const v = await run(() => commercialApi.addAdjustment(view.school_id, charge.id, body), 'Desconto registrado.')
    setPending(null)
    if (v) onSaved(v)
  }

  return (
    <Card title={`Desconto ou isenção · ${monthShort(charge.period)}`}>
      <form onSubmit={submit} noValidate aria-label="Desconto ou isenção">
        <p className="muted">Falta receber nesta mensalidade: {formatCents(charge.balance_cents)}. Descontar o valor inteiro deixa a mensalidade isenta.</p>
        <div className="form-grid">
          <FormField label="Valor do desconto (R$)" required error={errors.value}>
            <input className="input" inputMode="decimal" value={form.value} onChange={(e) => setForm((f) => ({ ...f, value: e.target.value }))} />
          </FormField>
          <FormField label="Motivo" required error={errors.reason}>
            <input className="input" value={form.reason} onChange={(e) => setForm((f) => ({ ...f, reason: e.target.value }))} />
          </FormField>
        </div>
        <div className="form-actions">
          <Button variant="ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="primary" type="submit" busy={busy}>
            Aplicar desconto
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={!!pending}
        title="Aplicar este desconto?"
        message={pending ? `${formatCents(pending.amount_cents)} de desconto em ${monthShort(charge.period)}. Motivo: ${pending.reason}.` : ''}
        confirmLabel="Aplicar desconto"
        busy={busy}
        onConfirm={confirm}
        onCancel={() => setPending(null)}
      />
    </Card>
  )
}
