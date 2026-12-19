import { useState } from 'react'
import { Button, Card, ConfirmDialog, FormField } from '@/components'
import { formatCents, formatDate } from '@/utils/format'
import { commercialApi } from '../services/api'
import type { PaymentBody, PaymentPreviewItem } from '../types'
import { monthShort } from '../utils/labels'
import { validatePayment, type Errors, type PaymentForm as Form } from '../validations/contract'
import { todayISO } from '../validations/money'
import type { ContractFormProps } from './types'

/**
 * Registro de pagamento (recebimento). A distribuição entre as mensalidades
 * vem da prévia do backend (POST /payments/preview); a tela só mostra.
 */
export function PaymentForm({ view, run, busy, onSaved, onCancel }: ContractFormProps) {
  const today = view.today || todayISO()
  const payable = view.charges
    .filter((c) => c.status !== 'cancelada' && c.balance_cents > 0)
    .sort((a, b) => a.period.localeCompare(b.period))
  const [form, setForm] = useState<Form>({ paid_on: today, value: '', note: '', charge_ids: payable[0] ? [payable[0].id] : [] })
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<{ body: PaymentBody; items: PaymentPreviewItem[] } | null>(null)

  function toggle(id: string) {
    setForm((f) => ({ ...f, charge_ids: f.charge_ids.includes(id) ? f.charge_ids.filter((x) => x !== id) : [...f.charge_ids, id] }))
  }

  async function preview(e: React.FormEvent) {
    e.preventDefault()
    const r = validatePayment(form, today)
    if (r.errors) return setErrors(r.errors)
    setErrors({})
    const body: PaymentBody = { ...r.body, ledger_version: view.ledger_version }
    const res = await run(() => commercialApi.previewPayment(view.school_id, body))
    if (res) setPending({ body, items: res.items ?? [] })
  }

  async function confirm() {
    if (!pending) return
    const body = pending.body
    const v = await run(() => commercialApi.registerPayment(view.school_id, body), `Pagamento de ${formatCents(body.amount_cents)} registrado.`)
    setPending(null)
    if (v) onSaved(v)
  }

  return (
    <Card title="Registrar pagamento recebido">
      {payable.length === 0 ? (
        <p className="muted">Nenhuma mensalidade com saldo em aberto.</p>
      ) : (
        <form onSubmit={preview} noValidate aria-label="Registrar pagamento">
          <fieldset className="field" aria-invalid={errors.charge_ids ? true : undefined}>
            <legend className="field__label">Mensalidades pagas</legend>
            {payable.map((c) => (
              <label key={c.id} style={{ display: 'block' }}>
                <input type="checkbox" checked={form.charge_ids.includes(c.id)} onChange={() => toggle(c.id)} /> {monthShort(c.period)} · vence{' '}
                {formatDate(c.due_on)} · falta {formatCents(c.balance_cents)}
              </label>
            ))}
            {errors.charge_ids && (
              <span className="field__error" role="alert">
                {errors.charge_ids}
              </span>
            )}
          </fieldset>
          <div className="form-grid">
            <FormField label="Data do pagamento" required error={errors.paid_on}>
              <input className="input" type="date" max={today} value={form.paid_on} onChange={(e) => setForm((f) => ({ ...f, paid_on: e.target.value }))} />
            </FormField>
            <FormField label="Valor recebido (R$)" required error={errors.value}>
              <input className="input" inputMode="decimal" placeholder="0,00" value={form.value} onChange={(e) => setForm((f) => ({ ...f, value: e.target.value }))} />
            </FormField>
            <FormField label="Observação" error={errors.note}>
              <input className="input" value={form.note} onChange={(e) => setForm((f) => ({ ...f, note: e.target.value }))} />
            </FormField>
          </div>
          <div className="form-actions">
            <Button variant="ghost" onClick={onCancel} disabled={busy}>
              Cancelar
            </Button>
            <Button variant="primary" type="submit" busy={busy}>
              Ver prévia
            </Button>
          </div>
        </form>
      )}
      <ConfirmDialog
        open={!!pending}
        title="Registrar este pagamento?"
        message={
          pending && (
            <>
              <p>
                {formatCents(pending.body.amount_cents)} recebidos em {formatDate(pending.body.paid_on)}, distribuídos assim:
              </p>
              <ul>
                {pending.items.map((i) => (
                  <li key={i.charge_id}>
                    {monthShort(i.period)}: {formatCents(i.cents)} · depois falta {formatCents(i.balance_after_cents)}
                  </li>
                ))}
              </ul>
            </>
          )
        }
        confirmLabel="Registrar pagamento"
        busy={busy}
        onConfirm={confirm}
        onCancel={() => setPending(null)}
      />
    </Card>
  )
}
