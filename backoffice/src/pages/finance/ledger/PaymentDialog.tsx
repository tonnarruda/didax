import { useState } from 'react'
import { contractOpsApi, type ContractView, type PaymentBody, type PaymentPreviewItem } from '@/api/contractOps'
import { errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents, formatDate } from '@/utils/format'
import { PAYMENT_METHODS } from '../labels'
import { isISODate, monthShort, parseMoney, todayISO } from '../money'

const MAX_NOTE = 200

/**
 * Monta a observação do pagamento com a origem obrigatória (RF-006 regra 2:
 * não há recebimento sem identificação da origem). O backend guarda tudo em
 * `note` (até 200 caracteres).
 */
export function paymentNote(method: string, origin: string, extra: string): string {
  return [method.trim(), origin.trim(), extra.trim()].filter(Boolean).join(' · ')
}

type Errors = Record<string, string>

/**
 * Registrar pagamento recebido. A distribuição entre as mensalidades vem da
 * prévia do backend (POST /payments/preview); só depois de ver a prévia o
 * operador confirma.
 */
export function PaymentDialog({ view, focusChargeId, onClose, onSaved }: {
  view: ContractView
  focusChargeId?: string
  onClose: () => void
  onSaved: (v: ContractView) => void
}) {
  const toast = useToast()
  const today = view.today || todayISO()
  const payable = view.charges.filter((c) => c.status !== 'cancelada' && c.balance_cents > 0).sort((a, b) => a.period.localeCompare(b.period))
  const first = payable.find((c) => c.id === focusChargeId) ?? payable[0]
  const [chargeIds, setChargeIds] = useState<string[]>(first ? [first.id] : [])
  const [paidOn, setPaidOn] = useState(today)
  const [value, setValue] = useState(first ? (first.balance_cents / 100).toLocaleString('pt-BR', { minimumFractionDigits: 2 }) : '')
  const [method, setMethod] = useState('')
  const [origin, setOrigin] = useState('')
  const [extra, setExtra] = useState('')
  const [errors, setErrors] = useState<Errors>({})
  const [preview, setPreview] = useState<{ body: PaymentBody; items: PaymentPreviewItem[] } | null>(null)
  const [busy, setBusy] = useState(false)

  const toggle = (id: string) => {
    setPreview(null)
    setChargeIds((l) => (l.includes(id) ? l.filter((x) => x !== id) : [...l, id]))
  }

  function validate(): PaymentBody | null {
    const e: Errors = {}
    if (!chargeIds.length) e.charge_ids = 'Escolha ao menos uma mensalidade.'
    if (!isISODate(paidOn)) e.paid_on = 'Informe a data do pagamento.'
    else if (paidOn > today) e.paid_on = 'A data do pagamento não pode ser depois de hoje.'
    const cents = parseMoney(value)
    if (!Number.isFinite(cents) || cents <= 0) e.value = 'Informe o valor recebido, como 1.234,56.'
    if (!method) e.method = 'Escolha o meio de pagamento.'
    if (!origin.trim()) e.origin = 'Identifique a origem: ID da transação, nº do boleto ou pagador.'
    const note = paymentNote(method, origin, extra)
    if (note.length > MAX_NOTE) e.extra = `Origem e observação juntas passam de ${MAX_NOTE} caracteres.`
    setErrors(e)
    if (Object.keys(e).length) return null
    return { ledger_version: view.ledger_version, paid_on: paidOn, amount_cents: cents, note, charge_ids: chargeIds }
  }

  async function showPreview() {
    const body = validate()
    if (!body) return
    setBusy(true)
    try {
      const r = await contractOpsApi.previewPayment(view.school_id, body)
      setPreview({ body, items: r.items ?? [] })
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  async function confirm() {
    if (!preview) return
    setBusy(true)
    try {
      const v = await contractOpsApi.registerPayment(view.school_id, preview.body)
      toast.success(`Pagamento de ${formatCents(preview.body.amount_cents)} registrado.`)
      onSaved(v)
      onClose()
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const change = (fn: () => void) => {
    setPreview(null)
    fn()
  }

  return (
    <Modal
      title="Registrar pagamento recebido"
      onClose={onClose}
      wide
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          {preview ? (
            <Button variant="primary" busy={busy} onClick={() => void confirm()}>
              Registrar pagamento
            </Button>
          ) : (
            <Button variant="primary" busy={busy} disabled={!payable.length} onClick={() => void showPreview()}>
              Ver prévia
            </Button>
          )}
        </>
      }
    >
      {payable.length === 0 ? (
        <p className="muted">Nenhuma mensalidade com saldo em aberto.</p>
      ) : (
        <form
          className="stack"
          noValidate
          aria-label="Registrar pagamento"
          onSubmit={(e) => {
            e.preventDefault()
            void (preview ? confirm() : showPreview())
          }}
        >
          <fieldset className="ledger-fieldset" aria-invalid={errors.charge_ids ? true : undefined}>
            <legend className="field__label">Mensalidades pagas</legend>
            {payable.map((c) => (
              <label key={c.id} className="check">
                <input type="checkbox" checked={chargeIds.includes(c.id)} onChange={() => toggle(c.id)} />
                <span>
                  {monthShort(c.period)} · vence {formatDate(c.due_on)} · falta {formatCents(c.balance_cents)}
                </span>
              </label>
            ))}
            {errors.charge_ids && (
              <span className="field__error" role="alert">
                {errors.charge_ids}
              </span>
            )}
          </fieldset>
          <FormGrid>
            <Field label="Data do pagamento" required error={errors.paid_on}>
              <input className="input" type="date" max={today} value={paidOn} onChange={(e) => change(() => setPaidOn(e.target.value))} />
            </Field>
            <Field label="Valor recebido (R$)" required error={errors.value}>
              <input className="input" inputMode="decimal" placeholder="0,00" value={value} onChange={(e) => change(() => setValue(e.target.value))} />
            </Field>
            <Field label="Meio de pagamento" required error={errors.method}>
              <select className="input" value={method} onChange={(e) => change(() => setMethod(e.target.value))}>
                <option value="">Escolha…</option>
                {PAYMENT_METHODS.map((m) => (
                  <option key={m} value={m}>
                    {m}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Identificação da origem" required error={errors.origin} hint="ID da transação, nº do boleto ou nome do pagador.">
              <input className="input" value={origin} maxLength={120} onChange={(e) => change(() => setOrigin(e.target.value))} />
            </Field>
            <Field label="Observação" error={errors.extra} wide>
              <input className="input" value={extra} maxLength={MAX_NOTE} onChange={(e) => change(() => setExtra(e.target.value))} />
            </Field>
          </FormGrid>
          {preview && (
            <div className="notice" role="status">
              <p>
                {formatCents(preview.body.amount_cents)} recebidos em {formatDate(preview.body.paid_on)}, distribuídos assim:
              </p>
              <ul className="ledger-preview">
                {preview.items.map((i) => (
                  <li key={i.charge_id}>
                    {monthShort(i.period)}: {formatCents(i.cents)} · depois falta {formatCents(i.balance_after_cents)}
                  </li>
                ))}
              </ul>
              <p className="small">Origem: {preview.body.note}</p>
            </div>
          )}
        </form>
      )}
    </Modal>
  )
}
