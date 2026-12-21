import { useState } from 'react'
import type { ContractRow } from '@/api/commercial'
import { contractOpsApi, type Proposal } from '@/api/contractOps'
import { errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal, useToast } from '@/ui'
import { isISODate, todayISO } from '../finance/money'
import { proposalNumber } from './labels'

/** Aplica a proposta aceita a uma escola: cria o contrato e as mensalidades (CT-02). */
export function ApplyProposalDialog({ proposal: p, schools, onClose, onApplied }: { proposal: Proposal; schools: ContractRow[]; onClose: () => void; onApplied: (schoolId: string) => void }) {
  const toast = useToast()
  const [schoolId, setSchoolId] = useState(p.customer.school_id || '')
  const [startsOn, setStartsOn] = useState(todayISO())
  const [day, setDay] = useState('10')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)

  async function apply() {
    const e: Record<string, string> = {}
    if (!schoolId) e.school = 'Escolha a escola.'
    if (!isISODate(startsOn)) e.starts = 'Informe o início.'
    const d = Number(day)
    if (!/^\d+$/.test(day) || d < 1 || d > 28) e.day = 'Use um dia de 1 a 28.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    try {
      await contractOpsApi.applyProposal(p.id, { version: p.version, school_id: schoolId, starts_on: startsOn, billing_day: d })
      toast.success('Proposta aplicada: contrato criado.')
      onApplied(schoolId)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const withContract = schools.find((s) => s.school_id === schoolId && s.status === 'active')
  return (
    <Modal
      title={`Aplicar proposta nº ${proposalNumber(p.number)}`}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void apply()}>
            Criar contrato
          </Button>
        </>
      }
    >
      <div className="stack">
        <p className="muted">O contrato é criado com as condições da proposta e as mensalidades da vigência são geradas pelo sistema.</p>
        <FormGrid>
          <Field label="Escola" required error={errors.school}>
            <select className="input" value={schoolId} onChange={(e) => setSchoolId(e.target.value)}>
              <option value="">Escolha…</option>
              {schools.map((s) => (
                <option key={s.school_id} value={s.school_id}>
                  {s.school_name}
                  {s.organization_name ? ` · ${s.organization_name}` : ''}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Início da vigência" required error={errors.starts}>
            <input className="input" type="date" value={startsOn} onChange={(e) => setStartsOn(e.target.value)} />
          </Field>
          <Field label="Dia do vencimento" required error={errors.day} hint="De 1 a 28.">
            <input className="input" inputMode="numeric" value={day} onChange={(e) => setDay(e.target.value.replace(/\D/g, ''))} />
          </Field>
        </FormGrid>
        {withContract && <p className="notice notice--warn">Esta escola já tem contrato ativo. O servidor recusa se houver conflito de vigência.</p>}
      </div>
    </Modal>
  )
}
