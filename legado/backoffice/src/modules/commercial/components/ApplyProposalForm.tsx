import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { Button, Card, ConfirmDialog, FormField } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCents, formatDate } from '@/utils/format'
import { commercialApi } from '../services/api'
import type { Proposal } from '../types'
import { planLabel, plural } from '../utils/labels'
import { isISODate, todayISO, toInt } from '../validations/money'
import type { Errors } from '../validations/contract'
import type { RunAction } from './types'

/**
 * Aplica a proposta aceita a uma escola sem contrato (POST /proposals/{id}/apply).
 * A lista de escolas vem de GET /schools, que exige a permissão de Operação;
 * sem ela, o operador informa o código da escola.
 */
export function ApplyProposalForm({ proposal: p, run, busy }: { proposal: Proposal; run: RunAction; busy: boolean }) {
  const navigate = useNavigate()
  const schools = useAsync(() => commercialApi.schools(), [])
  const [schoolId, setSchoolId] = useState(p.customer.school_id ?? '')
  const [startsOn, setStartsOn] = useState(todayISO())
  const [billingDay, setBillingDay] = useState('10')
  const [errors, setErrors] = useState<Errors>({})
  const [open, setOpen] = useState(false)

  if (p.contract_id)
    return (
      <p className="notice" role="status">
        Contrato criado a partir desta proposta.{' '}
        {p.customer.school_id && <Link to={`/comercial/contratos/${encodeURIComponent(p.customer.school_id)}`}>Ver o contrato da escola</Link>}
      </p>
    )

  const options = (schools.data ?? []).filter((s) => !s.contract)
  const schoolName = schools.data?.find((s) => s.id === schoolId)?.name ?? schoolId

  function submit(e: React.FormEvent) {
    e.preventDefault()
    const errs: Errors = {}
    const day = toInt(billingDay)
    if (!schoolId.trim()) errs.school = 'Escolha a escola.'
    if (!isISODate(startsOn)) errs.starts_on = 'Informe a data de início.'
    if (!Number.isInteger(day) || day < 1 || day > 28) errs.billing_day = 'Use um dia de 1 a 28.'
    setErrors(errs)
    if (!Object.keys(errs).length) setOpen(true)
  }

  async function confirm() {
    const id = schoolId.trim()
    const v = await run(
      () => commercialApi.applyProposal(p.id, { version: p.version, school_id: id, starts_on: startsOn, billing_day: toInt(billingDay) }),
      'Contrato criado a partir da proposta.',
    )
    setOpen(false)
    if (v) navigate(`/comercial/contratos/${encodeURIComponent(id)}`, { state: { schoolName } })
  }

  return (
    <Card title="Aplicar a proposta a uma escola">
      <form onSubmit={submit} noValidate aria-label="Aplicar proposta">
        <p className="muted">O contrato grava na escola as vagas, os créditos de IA e os módulos, e cria as mensalidades da vigência inteira.</p>
        <div className="form-grid">
          {schools.error ? (
            <FormField label="Código da escola" required error={errors.school} hint="Sem acesso à lista de escolas: informe o código (ex.: sch_...).">
              <input className="input" value={schoolId} onChange={(e) => setSchoolId(e.target.value)} />
            </FormField>
          ) : (
            <FormField label="Escola" required error={errors.school}>
              <select className="input" value={schoolId} onChange={(e) => setSchoolId(e.target.value)} disabled={schools.loading}>
                <option value="">{schools.loading ? 'Carregando…' : 'Escolha uma escola sem contrato'}</option>
                {options.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </FormField>
          )}
          <FormField label="Início" required error={errors.starts_on}>
            <input className="input" type="date" value={startsOn} onChange={(e) => setStartsOn(e.target.value)} />
          </FormField>
          <FormField label="Dia do vencimento" required error={errors.billing_day}>
            <input className="input" inputMode="numeric" value={billingDay} onChange={(e) => setBillingDay(e.target.value.replace(/\D/g, ''))} />
          </FormField>
        </div>
        <div className="form-actions">
          <Button variant="primary" type="submit" busy={busy}>
            Criar contrato
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={open}
        title="Criar o contrato desta escola?"
        message={`${schoolName} passa a ter ${planLabel(p.terms)}, ${plural(p.terms.teachers, 'vaga', 'vagas')} de professor e ${p.terms.credits_per_teacher} créditos de IA por professor. Valor de ${
          p.totals.annual_cents ? `${formatCents(p.totals.annual_cents)} por ano` : `${formatCents(p.totals.monthly_cents)} por mês`
        } a partir de ${formatDate(startsOn)}.`}
        confirmLabel="Criar contrato"
        busy={busy}
        onConfirm={confirm}
        onCancel={() => setOpen(false)}
      />
    </Card>
  )
}
