import { useState } from 'react'
import { commercialApi, type ContractTerms, type Plan } from '@/api/commercial'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Button, Card, EmptyState, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents, formatDateTime, formatNumber } from '@/utils/format'
import { centsToInput, parseMoney } from '../finance/money'
import { planTermsAt, priceLabel, referenceCents } from './labels'

/**
 * Termos 2.0 do contrato (D-27): plano e versão, alunos licenciados, desconto
 * e condições, com histórico. O valor cobrado continua sendo a mensalidade do
 * contrato; o do plano é referência.
 */
export function TermsCard({ schoolId, terms, plans, onChange }: { schoolId: string; terms: ContractTerms; plans: Plan[]; onChange: (t: ContractTerms) => void }) {
  const canEdit = useCan('contratos.editar')
  const [editing, setEditing] = useState(false)
  const plan = plans.find((p) => p.id === terms.plan_id)
  const pt = plan ? planTermsAt(plan, terms.plan_version) : undefined
  return (
    <Card
      title="Termos do contrato"
      subtitle="Plano, licença e condições (referência comercial)."
      actions={
        canEdit && (
          <Button size="sm" onClick={() => setEditing(true)}>
            Editar termos
          </Button>
        )
      }
    >
      <div className="stack">
        <dl className="dl">
          <dt>Plano</dt>
          <dd>{plan ? `${plan.name} · versão ${terms.plan_version}` : terms.plan_id ? terms.plan_id : 'Sem plano'}</dd>
          {pt && (
            <>
              <dt>Preço do plano</dt>
              <dd>{priceLabel(pt)}</dd>
            </>
          )}
          <dt>Alunos licenciados</dt>
          <dd>{terms.licensed_students ? formatNumber(terms.licensed_students) : 'Não definido'}</dd>
          <dt>Desconto mensal</dt>
          <dd>{terms.discount_cents ? formatCents(terms.discount_cents) : '—'}</dd>
          <dt>Valor de referência</dt>
          <dd className="strong">{pt ? `${formatCents(referenceCents(pt, terms.licensed_students, terms.discount_cents))}/mês` : '—'}</dd>
          <dt>Condições</dt>
          <dd className="pre">{terms.conditions || '—'}</dd>
          {terms.updated_at && (
            <>
              <dt>Atualizado</dt>
              <dd>
                {formatDateTime(terms.updated_at)} · {terms.updated_by || 'sistema'}
              </dd>
            </>
          )}
        </dl>
        <details className="terms-history">
          <summary>Histórico dos termos ({terms.history.length})</summary>
          {terms.history.length ? (
            <ol className="timeline">
              {[...terms.history].reverse().map((h, i) => (
                <li key={`${h.at}-${i}`}>
                  <span className="pre">{h.detail}</span>
                  <span className="muted small">
                    {formatDateTime(h.at)} · {h.by || 'sistema'}
                  </span>
                </li>
              ))}
            </ol>
          ) : (
            <EmptyState title="Sem alterações registradas" />
          )}
        </details>
      </div>
      {editing && (
        <TermsForm
          schoolId={schoolId}
          terms={terms}
          plans={plans}
          onClose={() => setEditing(false)}
          onSaved={(t) => {
            onChange(t)
            setEditing(false)
          }}
        />
      )}
    </Card>
  )
}

function TermsForm({ schoolId, terms, plans, onClose, onSaved }: { schoolId: string; terms: ContractTerms; plans: Plan[]; onClose: () => void; onSaved: (t: ContractTerms) => void }) {
  const toast = useToast()
  const [planId, setPlanId] = useState(terms.plan_id)
  const [licensed, setLicensed] = useState(terms.licensed_students ? String(terms.licensed_students) : '')
  const [discount, setDiscount] = useState(centsToInput(terms.discount_cents))
  const [conditions, setConditions] = useState(terms.conditions)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)

  const plan = plans.find((p) => p.id === planId)
  // Mesmo plano: mantém a versão do contrato; plano novo: entra na versão atual.
  const pt = plan ? (planId === terms.plan_id ? planTermsAt(plan, terms.plan_version) : plan) : undefined
  const students = /^\d+$/.test(licensed) ? Number(licensed) : 0
  const discountCents = discount.trim() ? parseMoney(discount) : 0
  const selectable = plans.filter((p) => p.status === 'active' || p.id === terms.plan_id)

  async function submit() {
    const e: Record<string, string> = {}
    if (licensed.trim() && !/^\d+$/.test(licensed)) e.licensed_students = 'Use um número inteiro.'
    if (plan?.student_limit && students > plan.student_limit) e.licensed_students = `O plano permite até ${formatNumber(plan.student_limit)} alunos.`
    if (!Number.isFinite(discountCents) || discountCents < 0) e.discount_cents = 'Use um valor como 150,00.'
    if (conditions.length > 2000) e.conditions = 'Até 2.000 caracteres.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    try {
      const t = await commercialApi.setTerms(schoolId, { plan_id: planId, licensed_students: students, discount_cents: discountCents, conditions: conditions.trim() })
      toast.success('Termos salvos.')
      onSaved(t)
    } catch (err) {
      if (err instanceof ApiError && err.details.length) {
        setErrors(Object.fromEntries(err.details.map((d) => [d.field, d.reason === 'above_plan_limit' ? 'Acima do limite de alunos do plano.' : err.message])))
      }
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      wide
      title="Editar termos do contrato"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            Salvar termos
          </Button>
        </>
      }
    >
      <div className="stack">
        <p className="muted">
          Os termos não mudam as mensalidades já geradas: o valor cobrado é o do contrato. Trocar de plano grava a versão atual dele; manter o plano conserva a versão contratada.
        </p>
        <FormGrid>
          <Field label="Plano" error={errors.plan_id}>
            <select className="input" value={planId} onChange={(e) => setPlanId(e.target.value)}>
              <option value="">Sem plano</option>
              {selectable.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name} (v{p.id === terms.plan_id ? terms.plan_version : p.version})
                </option>
              ))}
            </select>
          </Field>
          <Field label="Alunos licenciados" error={errors.licensed_students} hint={plan?.student_limit ? `Limite do plano: ${formatNumber(plan.student_limit)}.` : undefined}>
            <input className="input" inputMode="numeric" value={licensed} onChange={(e) => setLicensed(e.target.value.replace(/\D/g, ''))} />
          </Field>
          <Field label="Desconto mensal (R$)" error={errors.discount_cents}>
            <input className="input" inputMode="decimal" placeholder="0,00" value={discount} onChange={(e) => setDiscount(e.target.value)} />
          </Field>
          <Field label="Valor de referência" hint="Plano × licença − desconto.">
            <input className="input" readOnly aria-readonly value={pt && Number.isFinite(discountCents) ? `${formatCents(referenceCents(pt, students, discountCents))}/mês` : '—'} />
          </Field>
          <Field label="Condições comerciais" error={errors.conditions} wide>
            <textarea className="input" rows={4} maxLength={2000} value={conditions} onChange={(e) => setConditions(e.target.value)} />
          </Field>
        </FormGrid>
      </div>
    </Modal>
  )
}
