import { useState } from 'react'
import type { Periodicity, Plan, PlanInput, Pricing } from '@/api/commercial'
import { ApiError } from '@/services/errors'
import { Button, Field, FormGrid, Modal } from '@/ui'
import { centsToInput, parseMoney } from '../finance/money'
import { ADDON_LETRAMENTO, PACKAGES, PERIODICITY_LABELS } from './labels'

interface Draft {
  name: string
  description: string
  package: 'core' | 'gestao'
  letramento: boolean
  features: string
  pricing: Pricing
  price: string
  minimum: string
  fixed: string
  periodicity: Periodicity
  limit: string
  status: 'active' | 'inactive'
}

function draftOf(p?: Plan): Draft {
  return {
    name: p?.name ?? '',
    description: p?.description ?? '',
    package: p?.package ?? 'core',
    letramento: !!p?.addons.includes(ADDON_LETRAMENTO),
    features: (p?.features ?? []).join('\n'),
    pricing: p?.pricing ?? 'por_aluno',
    price: centsToInput(p?.price_per_student_cents),
    minimum: centsToInput(p?.minimum_cents),
    fixed: centsToInput(p?.fixed_cents),
    periodicity: p?.periodicity ?? 'mensal',
    limit: p?.student_limit ? String(p.student_limit) : '',
    status: p?.status ?? 'active',
  }
}

const FIELD_ERRORS: Record<string, string> = {
  required: 'Obrigatório.',
  invalid: 'Valor inválido.',
  too_long: 'Texto longo demais.',
  too_many: 'No máximo 30 funcionalidades.',
  out_of_range: 'Valor fora do intervalo permitido.',
}

/** Monta o corpo do plano a partir do formulário; erros por campo. */
export function planPayload(d: Draft): { body?: PlanInput; errors: Record<string, string> } {
  const e: Record<string, string> = {}
  if (!d.name.trim()) e.name = 'Informe o nome do plano.'
  const price = d.pricing === 'por_aluno' ? parseMoney(d.price) : 0
  const minimum = d.pricing === 'por_aluno' && d.minimum.trim() ? parseMoney(d.minimum) : 0
  const fixed = d.pricing === 'fixo' ? parseMoney(d.fixed) : 0
  if (d.pricing === 'por_aluno' && !(price > 0)) e.price_per_student_cents = 'Informe o preço por aluno, como 12,50.'
  if (!Number.isFinite(minimum) || minimum < 0) e.minimum_cents = 'Use um valor como 1.500,00.'
  if (d.pricing === 'fixo' && !(fixed > 0)) e.fixed_cents = 'Informe o valor fixo mensal, como 3.000,00.'
  const limit = d.limit.trim() ? Number(d.limit.replace(/\D/g, '')) : 0
  const features = d.features.split('\n').map((f) => f.trim()).filter(Boolean)
  if (features.length > 30) e.features = 'No máximo 30 funcionalidades.'
  if (Object.keys(e).length) return { errors: e }
  return {
    errors: e,
    body: {
      name: d.name.trim(),
      description: d.description.trim(),
      package: d.package,
      addons: d.letramento ? [ADDON_LETRAMENTO] : [],
      features,
      pricing: d.pricing,
      price_per_student_cents: price,
      minimum_cents: minimum,
      fixed_cents: fixed,
      periodicity: d.periodicity,
      student_limit: limit,
      status: d.status,
    },
  }
}

/** Criar ou editar plano (RF-005). Preço muda → versão nova; contratos não mudam. */
export function PlanForm({ initial, onSave, onClose }: { initial?: Plan; onSave: (p: PlanInput) => Promise<unknown>; onClose: () => void }) {
  const [d, setD] = useState<Draft>(() => draftOf(initial))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setD((x) => ({ ...x, [k]: v }))

  async function submit() {
    const r = planPayload(d)
    setErrors(r.errors)
    if (!r.body) return
    setBusy(true)
    setFormError(undefined)
    try {
      await onSave(r.body)
      onClose()
    } catch (err) {
      if (err instanceof ApiError && err.details.length) setErrors(Object.fromEntries(err.details.map((x) => [x.field, FIELD_ERRORS[x.reason] ?? x.reason])))
      setFormError(err instanceof Error ? err.message : 'Erro ao salvar.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      wide
      title={initial ? `Editar plano · ${initial.name}` : 'Novo plano'}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            {initial ? 'Salvar' : 'Cadastrar plano'}
          </Button>
        </>
      }
    >
      <form
        className="stack"
        noValidate
        onSubmit={(e) => {
          e.preventDefault()
          void submit()
        }}
      >
        {initial && (
          <p className="notice notice--warn">
            Mudar preço, periodicidade ou limite de alunos cria a versão {initial.version + 1} do plano. Contratos já fechados continuam na versão que assinaram: nada muda
            retroativamente.
          </p>
        )}
        {formError && (
          <p className="notice notice--danger" role="alert">
            {formError}
          </p>
        )}
        <FormGrid>
          <Field label="Nome" required error={errors.name}>
            <input className="input" value={d.name} maxLength={80} onChange={(e) => set('name', e.target.value)} />
          </Field>
          <Field label="Status" error={errors.status}>
            <select className="input" value={d.status} onChange={(e) => set('status', e.target.value as Draft['status'])}>
              <option value="active">Ativo</option>
              <option value="inactive">Inativo (não aparece para novos contratos)</option>
            </select>
          </Field>
          <Field label="Descrição" error={errors.description} wide>
            <textarea className="input" rows={2} value={d.description} maxLength={1000} onChange={(e) => set('description', e.target.value)} />
          </Field>
          <p className="form-section">Preço</p>
          <Field label="Modelo de preço" error={errors.pricing}>
            <select className="input" value={d.pricing} onChange={(e) => set('pricing', e.target.value as Pricing)}>
              <option value="por_aluno">Por aluno licenciado</option>
              <option value="fixo">Valor fixo</option>
            </select>
          </Field>
          <Field label="Periodicidade da cobrança" error={errors.periodicity}>
            <select className="input" value={d.periodicity} onChange={(e) => set('periodicity', e.target.value as Periodicity)}>
              {(Object.keys(PERIODICITY_LABELS) as Periodicity[]).map((p) => (
                <option key={p} value={p}>
                  {PERIODICITY_LABELS[p]}
                </option>
              ))}
            </select>
          </Field>
          {d.pricing === 'por_aluno' ? (
            <>
              <Field label="Preço por aluno/mês (R$)" required error={errors.price_per_student_cents}>
                <input className="input" inputMode="decimal" placeholder="0,00" value={d.price} onChange={(e) => set('price', e.target.value)} />
              </Field>
              <Field label="Mínimo mensal (R$)" error={errors.minimum_cents} hint="Vazio = sem mínimo.">
                <input className="input" inputMode="decimal" placeholder="0,00" value={d.minimum} onChange={(e) => set('minimum', e.target.value)} />
              </Field>
            </>
          ) : (
            <Field label="Valor fixo por mês (R$)" required error={errors.fixed_cents}>
              <input className="input" inputMode="decimal" placeholder="0,00" value={d.fixed} onChange={(e) => set('fixed', e.target.value)} />
            </Field>
          )}
          <Field label="Limite de alunos licenciados" error={errors.student_limit} hint="Vazio = sem limite.">
            <input className="input" inputMode="numeric" value={d.limit} onChange={(e) => set('limit', e.target.value.replace(/\D/g, ''))} />
          </Field>
          <p className="form-section">Funcionalidades</p>
          <Field label="Nível" error={errors.package}>
            <select className="input" value={d.package} onChange={(e) => set('package', e.target.value as Draft['package'])}>
              {PACKAGES.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.label}: {p.description}
                </option>
              ))}
            </select>
          </Field>
          <label className="check">
            <input type="checkbox" checked={d.letramento} onChange={(e) => set('letramento', e.target.checked)} />
            <span>Inclui o adicional Letramento</span>
          </label>
          <Field label="Funcionalidades incluídas" error={errors.features} hint="Uma por linha (até 30). Aparecem na proposta e nesta tela." wide>
            <textarea className="input" rows={4} value={d.features} onChange={(e) => set('features', e.target.value)} />
          </Field>
        </FormGrid>
      </form>
    </Modal>
  )
}
