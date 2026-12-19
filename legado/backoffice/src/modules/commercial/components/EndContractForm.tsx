import { useState } from 'react'
import { Button, Card, ConfirmDialog, FormField } from '@/components'
import { formatDate } from '@/utils/format'
import { commercialApi } from '../services/api'
import type { Contract } from '../types'
import { validateEnd, type Errors } from '../validations/contract'
import { todayISO } from '../validations/money'
import type { ContractFormProps } from './types'

export const END_CONFIRM_TEXT = 'ENCERRAR'

/**
 * Encerramento antes do fim (POST /contract/end). Operação crítica: a
 * confirmação só libera com o texto digitado.
 */
export function EndContractForm({ contract: c, view, run, busy, onSaved, onCancel }: ContractFormProps & { contract: Contract }) {
  const today = view.today || todayISO()
  const [form, setForm] = useState({ ended_on: today, reason: '' })
  const [errors, setErrors] = useState<Errors>({})
  const [open, setOpen] = useState(false)

  function submit(e: React.FormEvent) {
    e.preventDefault()
    const errs = validateEnd(c, form, today)
    setErrors(errs)
    if (!Object.keys(errs).length) setOpen(true)
  }

  async function confirm() {
    const v = await run(
      () => commercialApi.endContract(c.school_id, { version: c.version, ended_on: form.ended_on, reason: form.reason.trim() }),
      `Contrato encerrado em ${formatDate(form.ended_on)}.`,
    )
    setOpen(false)
    if (v) onSaved(v)
  }

  return (
    <Card title="Encerrar contrato">
      <form onSubmit={submit} noValidate aria-label="Encerrar contrato">
        <p className="muted">
          As mensalidades depois do mês do encerramento são canceladas. Meses com pagamento ou desconto impedem o encerramento até serem estornados.
        </p>
        <div className="form-grid">
          <FormField label="Data do encerramento" required error={errors.ended_on}>
            <input className="input" type="date" value={form.ended_on} onChange={(e) => setForm((f) => ({ ...f, ended_on: e.target.value }))} />
          </FormField>
          <FormField label="Motivo" required error={errors.reason}>
            <input className="input" value={form.reason} onChange={(e) => setForm((f) => ({ ...f, reason: e.target.value }))} />
          </FormField>
        </div>
        <div className="form-actions">
          <Button variant="ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </Button>
          <Button variant="danger" type="submit" busy={busy}>
            Encerrar contrato
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={open}
        danger
        title="Encerrar o contrato?"
        message={`O contrato deixa de valer em ${formatDate(form.ended_on)}. As mensalidades seguintes são canceladas; vagas, créditos e módulos da escola ficam como estão. A ação fica registrada na auditoria.`}
        typeToConfirm={END_CONFIRM_TEXT}
        confirmLabel="Encerrar contrato"
        busy={busy}
        onConfirm={confirm}
        onCancel={() => setOpen(false)}
      />
    </Card>
  )
}
