import { useState } from 'react'
import { Link } from 'react-router-dom'
import { contractOpsApi, type CommercialConditions } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Button, Card, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents, formatDateTime } from '@/utils/format'
import { centsToInput, parseMoney, toInt } from '../finance/money'

/**
 * Condições comerciais das propostas (DIDAX-COM-001 §5, revistas no
 * DIDAX-COM-005 §5.2 e §8): implantação, desconto à vista padrão e o
 * estratégico (só com justificativa), escola-piloto e comissão comercial. Preço por aluno e mínimo mensal ficam
 * nos planos. Mudar as condições não altera contratos nem propostas já
 * salvas: elas guardam os valores da época.
 */
export function CommercialConditionsCard() {
  const state = useAsync(() => contractOpsApi.conditions(), [])
  const canEdit = useCan('contratos.editar')
  const [editing, setEditing] = useState(false)
  return (
    <Card
      title="Condições comerciais"
      subtitle="Valem para propostas novas. O preço por aluno e o mínimo mensal ficam em Planos."
      actions={
        canEdit &&
        state.data && (
          <Button size="sm" onClick={() => setEditing(true)}>
            Editar condições
          </Button>
        )
      }
    >
      <Async state={state}>
        {(c) => (
          <>
            <dl className="dl">
              <dt>Implantação (uma vez, na 1ª mensalidade)</dt>
              <dd>{formatCents(c.setup_fee_cents)}</dd>
              <dt>Desconto do pagamento anual à vista</dt>
              <dd>
                {c.upfront_discount_pct}% padrão · até {c.strategic_discount_pct}% com justificativa e aprovação
              </dd>
              <dt>Escola-piloto</dt>
              <dd>
                Implantação isenta e {c.pilot_months} {c.pilot_months === 1 ? 'primeiro mês' : 'primeiros meses'} com {c.pilot_discount_pct}% de desconto
              </dd>
              <dt>Comissão comercial</dt>
              <dd>
                {c.commission_pct}% do recebido nos {c.commission_months} primeiros meses do contrato (sem implantação, impostos e renovação)
              </dd>
            </dl>
            <p className="muted small">
              Preço por aluno e mínimo mensal: <Link to="/contratos/planos">Planos</Link> (plano ativo e por aluno de cada nível).
              {c.updated_at && ` Atualizadas em ${formatDateTime(c.updated_at)} · versão ${c.version}.`}
            </p>
            {editing && (
              <ConditionsForm
                conditions={c}
                onClose={() => setEditing(false)}
                onSaved={(nc) => {
                  state.setData(nc)
                  setEditing(false)
                }}
              />
            )}
          </>
        )}
      </Async>
    </Card>
  )
}

type Errors = Partial<Record<'setup' | 'upfront' | 'strategic' | 'pilot_months' | 'pilot_pct' | 'commission_pct' | 'commission_months', string>>
type ConditionsFields = { setup: string; upfront: string; strategic: string; pilot_months: string; pilot_pct: string; commission_pct: string; commission_months: string }

/** Valida e monta o corpo do PUT /proposals/prices (limites de proposal.PriceTable.Validate). */
export function conditionsBody(f: ConditionsFields, version: number) {
  const e: Errors = {}
  const setup = f.setup.trim() ? parseMoney(f.setup) : 0
  if (!(setup >= 0)) e.setup = 'Use um valor como 1.500,00.'
  const upfront = toInt(f.upfront)
  if (!(upfront >= 0 && upfront <= 50)) e.upfront = 'De 0 a 50%.'
  const strategic = toInt(f.strategic)
  if (!(strategic >= upfront && strategic <= 50)) e.strategic = 'Do desconto padrão até 50%.'
  const commission = toInt(f.commission_pct)
  if (!(commission >= 0 && commission <= 50)) e.commission_pct = 'De 0 a 50%.'
  const commissionMonths = toInt(f.commission_months)
  if (!(commissionMonths >= 0 && commissionMonths <= 60)) e.commission_months = 'De 0 a 60 meses.'
  const months = toInt(f.pilot_months)
  if (!(months >= 0 && months <= 12)) e.pilot_months = 'De 0 a 12 meses.'
  const pct = toInt(f.pilot_pct)
  if (!(pct >= 0 && pct <= 100)) e.pilot_pct = 'De 0 a 100%.'
  if (Object.keys(e).length) return { errors: e }
  return {
    errors: e,
    body: {
      version, setup_fee_cents: setup, upfront_discount_pct: upfront, strategic_discount_pct: strategic, pilot_months: months, pilot_discount_pct: pct,
      commission_pct: commission, commission_months: commissionMonths,
    },
  }
}

function ConditionsForm({ conditions: c, onClose, onSaved }: { conditions: CommercialConditions; onClose: () => void; onSaved: (c: CommercialConditions) => void }) {
  const toast = useToast()
  const [f, setF] = useState<ConditionsFields>({
    setup: centsToInput(c.setup_fee_cents), upfront: String(c.upfront_discount_pct), strategic: String(c.strategic_discount_pct),
    pilot_months: String(c.pilot_months), pilot_pct: String(c.pilot_discount_pct),
    commission_pct: String(c.commission_pct), commission_months: String(c.commission_months),
  })
  const [errors, setErrors] = useState<Errors>({})
  const [busy, setBusy] = useState(false)
  const set = (patch: Partial<typeof f>) => setF((x) => ({ ...x, ...patch }))
  const digits = (v: string) => v.replace(/\D/g, '')

  async function submit() {
    const r = conditionsBody(f, c.version)
    setErrors(r.errors)
    if (!r.body) return
    const body = r.body
    setBusy(true)
    try {
      const nc = await contractOpsApi.saveConditions(body)
      toast.success('Condições comerciais salvas.')
      onSaved(nc)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Editar condições comerciais"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            Salvar condições
          </Button>
        </>
      }
    >
      <div className="stack">
        <p className="notice">Vale para propostas novas. Contratos existentes e propostas já salvas continuam com as condições da época.</p>
        <FormGrid>
          <Field label="Implantação (R$)" error={errors.setup} hint="Cobrada uma vez, na 1ª mensalidade.">
            <input className="input" inputMode="decimal" placeholder="0,00" value={f.setup} onChange={(e) => set({ setup: e.target.value })} />
          </Field>
          <Field label="Desconto à vista padrão (%)" error={errors.upfront} hint="Pagamento anual à vista.">
            <input className="input" inputMode="numeric" value={f.upfront} onChange={(e) => set({ upfront: digits(e.target.value) })} />
          </Field>
          <Field label="Desconto à vista estratégico (%)" error={errors.strategic} hint="Só com justificativa na proposta; fica registrado quem aprovou.">
            <input className="input" inputMode="numeric" value={f.strategic} onChange={(e) => set({ strategic: digits(e.target.value) })} />
          </Field>
          <Field label="Piloto: meses com desconto" error={errors.pilot_months} hint="A implantação é isenta no piloto.">
            <input className="input" inputMode="numeric" value={f.pilot_months} onChange={(e) => set({ pilot_months: digits(e.target.value) })} />
          </Field>
          <Field label="Piloto: desconto (%)" error={errors.pilot_pct}>
            <input className="input" inputMode="numeric" value={f.pilot_pct} onChange={(e) => set({ pilot_pct: digits(e.target.value) })} />
          </Field>
          <Field label="Comissão (% do recebido)" error={errors.commission_pct} hint="Sem implantação e sem impostos.">
            <input className="input" inputMode="numeric" value={f.commission_pct} onChange={(e) => set({ commission_pct: digits(e.target.value) })} />
          </Field>
          <Field label="Comissão: meses do contrato" error={errors.commission_months} hint="Renovação não tem comissão.">
            <input className="input" inputMode="numeric" value={f.commission_months} onChange={(e) => set({ commission_months: digits(e.target.value) })} />
          </Field>
        </FormGrid>
      </div>
    </Modal>
  )
}
