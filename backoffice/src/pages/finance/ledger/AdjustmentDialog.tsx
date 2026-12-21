import { useState } from 'react'
import { contractOpsApi, type Charge, type ContractView } from '@/api/contractOps'
import { errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents } from '@/utils/format'
import { monthShort, parseMoney } from '../money'

/** Desconto ou isenção numa mensalidade (AJ-01). Descontar tudo deixa isenta. */
export function AdjustmentDialog({ view, charge, onClose, onSaved }: { view: ContractView; charge: Charge; onClose: () => void; onSaved: (v: ContractView) => void }) {
  const toast = useToast()
  const [value, setValue] = useState('')
  const [reason, setReason] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [confirming, setConfirming] = useState(false)
  const [busy, setBusy] = useState(false)
  const cents = parseMoney(value)

  function review() {
    const e: Record<string, string> = {}
    if (!Number.isFinite(cents) || cents <= 0) e.value = 'Informe o valor do desconto, como 150,00.'
    else if (cents > charge.balance_cents) e.value = `No máximo ${formatCents(charge.balance_cents)} (o que falta na mensalidade).`
    if (!reason.trim()) e.reason = 'Diga o motivo: vai para o histórico e a auditoria.'
    setErrors(e)
    if (!Object.keys(e).length) setConfirming(true)
  }

  async function save() {
    setBusy(true)
    try {
      const v = await contractOpsApi.addAdjustment(view.school_id, charge.id, { ledger_version: view.ledger_version, amount_cents: cents, reason: reason.trim() })
      toast.success(cents === charge.balance_cents ? 'Mensalidade isenta.' : 'Desconto registrado.')
      onSaved(v)
      onClose()
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title={`Desconto ou isenção · ${monthShort(charge.period)}`}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={confirming ? () => setConfirming(false) : onClose}>
            {confirming ? 'Voltar' : 'Cancelar'}
          </Button>
          {confirming ? (
            <Button variant="primary" busy={busy} onClick={() => void save()}>
              Confirmar desconto
            </Button>
          ) : (
            <Button variant="primary" onClick={review}>
              Revisar
            </Button>
          )}
        </>
      }
    >
      <div className="stack">
        <p className="muted">Falta receber nesta mensalidade: {formatCents(charge.balance_cents)}. Descontar o valor inteiro deixa a mensalidade isenta.</p>
        {confirming ? (
          <p className="notice notice--warn">
            Aplicar {formatCents(cents)} de desconto em {monthShort(charge.period)}? Motivo: {reason.trim()}. O desconto pode ser estornado depois.
          </p>
        ) : (
          <FormGrid>
            <Field label="Valor do desconto (R$)" required error={errors.value}>
              <input className="input" inputMode="decimal" placeholder="0,00" value={value} onChange={(e) => setValue(e.target.value)} />
            </Field>
            <Field label="Motivo" required error={errors.reason}>
              <input className="input" value={reason} maxLength={200} onChange={(e) => setReason(e.target.value)} />
            </Field>
          </FormGrid>
        )}
      </div>
    </Modal>
  )
}
