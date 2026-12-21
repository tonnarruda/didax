import { useState } from 'react'
import { POLICY_SCOPE_LABELS, type AIPolicy, type PolicyScope } from '@/api/ai'
import { Button, Field, FormGrid, Modal, type Option } from '@/ui'
import { parseDecimal } from './aiFormat'

export type PolicyInput = Omit<AIPolicy, 'id'>

interface Props {
  policy?: AIPolicy
  features: Option[]
  plans: Option[]
  organizations: Option[]
  onClose: () => void
  onSave: (p: PolicyInput) => Promise<unknown>
}

type Errors = Partial<Record<'name' | 'plan_id' | 'organization_id' | 'limits' | 'monthly_ops' | 'monthly_cents' | 'alert_percent' | 'notes', string>>

const centsToText = (c: number) => (c ? (c / 100).toFixed(2).replace('.', ',') : '')

/** Cadastro e edição de um limite de uso de IA (D-15). */
export function PolicyForm({ policy, features, plans, organizations, onClose, onSave }: Props) {
  const [name, setName] = useState(policy?.name ?? '')
  const [scope, setScope] = useState<PolicyScope>(policy?.scope ?? 'global')
  const [planId, setPlanId] = useState(policy?.plan_id ?? '')
  const [orgId, setOrgId] = useState(policy?.organization_id ?? '')
  const [feature, setFeature] = useState(policy?.feature ?? '')
  const [ops, setOps] = useState(policy?.monthly_ops ? String(policy.monthly_ops) : '')
  const [money, setMoney] = useState(centsToText(policy?.monthly_cents ?? 0))
  const [alert, setAlert] = useState(String(policy?.alert_percent ?? 80))
  const [active, setActive] = useState(policy?.active ?? true)
  const [notes, setNotes] = useState(policy?.notes ?? '')
  const [errors, setErrors] = useState<Errors>({})
  const [busy, setBusy] = useState(false)

  async function submit() {
    const e: Errors = {}
    if (!name.trim()) e.name = 'Dê um nome ao limite.'
    if (scope === 'plano' && !planId) e.plan_id = 'Escolha o plano.'
    if (scope === 'organizacao' && !orgId) e.organization_id = 'Escolha a organização.'
    let monthlyOps = 0
    if (ops.trim()) {
      if (!/^\d+$/.test(ops.trim())) e.monthly_ops = 'Número inteiro de operações.'
      else monthlyOps = Number(ops.trim())
    }
    let monthlyCents = 0
    if (money.trim()) {
      const v = parseDecimal(money)
      if (v === undefined) e.monthly_cents = 'Valor em reais (aceita vírgula).'
      else monthlyCents = Math.round(v * 100)
    }
    if (!e.monthly_ops && !e.monthly_cents && !monthlyOps && !monthlyCents) e.limits = 'Informe o limite de operações, o de custo ou os dois.'
    const pct = Number(alert)
    if (!/^\d+$/.test(alert.trim()) || pct < 1 || pct > 100) e.alert_percent = 'De 1 a 100.'
    if (notes.length > 500) e.notes = 'No máximo 500 caracteres.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    try {
      await onSave({
        name: name.trim(),
        scope,
        plan_id: scope === 'plano' ? planId : '',
        organization_id: scope === 'organizacao' ? orgId : '',
        feature,
        monthly_ops: monthlyOps,
        monthly_cents: monthlyCents,
        alert_percent: pct,
        active,
        notes: notes.trim(),
      })
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title={policy ? 'Editar limite' : 'Novo limite'}
      onClose={onClose}
      wide
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            {policy ? 'Salvar' : 'Criar limite'}
          </Button>
        </>
      }
    >
      <form
        noValidate
        onSubmit={(ev) => {
          ev.preventDefault()
          void submit()
        }}
      >
        <FormGrid>
          <Field label="Nome" required error={errors.name} wide>
            <input className="input" value={name} onChange={(ev) => setName(ev.target.value)} maxLength={120} />
          </Field>
          <Field label="Vale para" required hint="Global e plano contam cada escola; organização soma as escolas dela.">
            <select className="input" value={scope} onChange={(ev) => setScope(ev.target.value as PolicyScope)}>
              {(Object.keys(POLICY_SCOPE_LABELS) as PolicyScope[]).map((s) => (
                <option key={s} value={s}>
                  {POLICY_SCOPE_LABELS[s]}
                </option>
              ))}
            </select>
          </Field>
          {scope === 'plano' && (
            <Field label="Plano" required error={errors.plan_id}>
              <select className="input" value={planId} onChange={(ev) => setPlanId(ev.target.value)}>
                <option value="">Escolha o plano</option>
                {plans.map((p) => (
                  <option key={p.value} value={p.value}>
                    {p.label}
                  </option>
                ))}
              </select>
            </Field>
          )}
          {scope === 'organizacao' && (
            <Field label="Organização" required error={errors.organization_id}>
              <select className="input" value={orgId} onChange={(ev) => setOrgId(ev.target.value)}>
                <option value="">Escolha a organização</option>
                {organizations.map((o) => (
                  <option key={o.value} value={o.value}>
                    {o.label}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <Field label="Funcionalidade">
            <select className="input" value={feature} onChange={(ev) => setFeature(ev.target.value)}>
              <option value="">Todas as funcionalidades</option>
              {features.map((f) => (
                <option key={f.value} value={f.value}>
                  {f.label}
                </option>
              ))}
            </select>
          </Field>
          <span className="form-section">Limite mensal</span>
          <Field label="Operações por mês" error={errors.monthly_ops} hint="Vazio: sem limite de operações.">
            <input className="input" inputMode="numeric" value={ops} onChange={(ev) => setOps(ev.target.value)} />
          </Field>
          <Field label="Custo por mês (R$)" error={errors.monthly_cents} hint="Custo interno de IA. Vazio: sem limite de custo.">
            <input className="input" inputMode="decimal" value={money} onChange={(ev) => setMoney(ev.target.value)} />
          </Field>
          {errors.limits && (
            <p className="field__error field--wide" role="alert">
              {errors.limits}
            </p>
          )}
          <Field label="Alertar em (%)" required error={errors.alert_percent} hint="Quando o uso passa deste percentual do limite.">
            <input className="input" inputMode="numeric" value={alert} onChange={(ev) => setAlert(ev.target.value)} />
          </Field>
          <label className="check">
            <input type="checkbox" checked={active} onChange={(ev) => setActive(ev.target.checked)} />
            Ativo
          </label>
          <Field label="Observações" error={errors.notes} wide>
            <textarea className="input" rows={3} value={notes} onChange={(ev) => setNotes(ev.target.value)} maxLength={500} />
          </Field>
        </FormGrid>
      </form>
    </Modal>
  )
}
