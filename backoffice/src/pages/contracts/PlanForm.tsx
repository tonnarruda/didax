import { useState } from 'react'
import { literacyApi } from '@/api/literacy'
import { useAsync } from '@/hooks/useAsync'
import { formatNumber, formatPercent } from '@/utils/format'
import { formatPerCorrection } from './letramento'
import type { Periodicity, Plan, PlanInput, Pricing } from '@/api/commercial'
import type { CatalogItem } from '@/api/modules'
import { ModulePicker } from '@/components/ModulePicker'
import { ApiError } from '@/services/errors'
import { Button, Field, FormGrid, Modal } from '@/ui'
import { centsToInput, parseMoney } from '../finance/money'
import { PERIODICITY_LABELS } from './labels'

interface Draft {
  name: string
  description: string
  modules: string[]
  kind: 'principal' | 'adicional'
  features: string
  pricing: Pricing
  price: string
  minimum: string
  fixed: string
  perCorrection: string
  minCorrections: string
  periodicity: Periodicity
  limit: string
  status: 'active' | 'inactive'
}

function draftOf(p?: Plan): Draft {
  return {
    name: p?.name ?? '',
    description: p?.description ?? '',
    modules: p?.modules ?? [],
    kind: p?.kind ?? 'principal',
    features: (p?.features ?? []).join('\n'),
    pricing: p?.pricing ?? 'por_aluno',
    price: centsToInput(p?.price_per_student_cents),
    minimum: centsToInput(p?.minimum_cents),
    fixed: centsToInput(p?.fixed_cents),
    perCorrection: centsToInput(p?.price_per_correction_cents),
    minCorrections: String(p?.min_corrections || 1000),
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
  // A combinação é livre: recurso sem par só gera aviso no seletor.
  if (!d.modules.length) e.modules = 'Escolha ao menos um recurso.'
  if (!d.name.trim()) e.name = 'Informe o nome do plano.'
  const price = d.pricing === 'por_aluno' ? parseMoney(d.price) : 0
  const minimum = d.pricing === 'por_aluno' && d.minimum.trim() ? parseMoney(d.minimum) : 0
  const fixed = d.pricing === 'fixo' ? parseMoney(d.fixed) : 0
  if (d.pricing === 'por_aluno' && !(price > 0)) e.price_per_student_cents = 'Informe o preço por aluno, como 12,50.'
  if (!Number.isFinite(minimum) || minimum < 0) e.minimum_cents = 'Use um valor como 1.500,00.'
  if (d.pricing === 'fixo' && !(fixed > 0)) e.fixed_cents = 'Informe o valor fixo mensal, como 3.000,00.'
  const perCorrection = d.pricing === 'por_correcao' ? parseMoney(d.perCorrection) : 0
  const minCorrections = d.pricing === 'por_correcao' ? Number(d.minCorrections.replace(/\D/g, '')) : 0
  if (d.pricing === 'por_correcao') {
    if (!(perCorrection > 0)) e.price_per_correction_cents = 'Informe o preço por correção, como 0,50.'
    if (!(minCorrections >= 1)) e.min_corrections = 'Informe o mínimo de correções por mês.'
    if (!d.modules.some((m) => m === 'producao_textual' || m === 'redacao_enem')) e.pricing = 'Por correção só vale para plano com Produção textual ou Redação ENEM.'
  }
  // Plano por correção não tem limite de alunos.
  const limit = d.pricing !== 'por_correcao' && d.limit.trim() ? Number(d.limit.replace(/\D/g, '')) : 0
  const features = d.features.split('\n').map((f) => f.trim()).filter(Boolean)
  if (features.length > 30) e.features = 'No máximo 30 funcionalidades.'
  if (Object.keys(e).length) return { errors: e }
  return {
    errors: e,
    body: {
      name: d.name.trim(),
      description: d.description.trim(),
      modules: d.modules,
      kind: d.kind,
      // O plano montado por recurso não usa mais o nível nem os adicionais.
      package: '',
      addons: [],
      features,
      pricing: d.pricing,
      price_per_student_cents: price,
      minimum_cents: minimum,
      fixed_cents: fixed,
      price_per_correction_cents: perCorrection,
      min_corrections: minCorrections,
      periodicity: d.periodicity,
      student_limit: limit,
      status: d.status,
    },
  }
}

/** Criar ou editar plano (RF-005). Preço muda → versão nova; contratos não mudam. */
export function PlanForm({ initial, catalog, onSave, onClose }: { initial?: Plan; catalog: CatalogItem[]; onSave: (p: PlanInput) => Promise<unknown>; onClose: () => void }) {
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
            Mudar preço, periodicidade ou limite de alunos cria a versão {initial.version + 1} do plano. Mudar os recursos vale para propostas novas. Contratos já
            fechados continuam com o preço e os recursos que assinaram: nada muda retroativamente.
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
          <Field label="Tipo" error={errors.kind} hint="A proposta leva no máximo um plano principal e quantos adicionais quiser.">
            <select className="input" value={d.kind} onChange={(e) => set('kind', e.target.value as Draft['kind'])}>
              <option value="principal">Principal (ex.: Core, Gestão)</option>
              <option value="adicional">Adicional (soma a um principal)</option>
            </select>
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
          <p className="form-section">O que o plano libera</p>
          <div className="field field--wide">
            <ModulePicker catalog={catalog} value={d.modules} onChange={(m) => set('modules', m)} error={errors.modules} />
          </div>
          <p className="form-section">Preço</p>
          <Field label="Modelo de preço" error={errors.pricing}>
            <select className="input" value={d.pricing} onChange={(e) => set('pricing', e.target.value as Pricing)}>
              <option value="por_aluno">Por aluno licenciado</option>
              <option value="fixo">Valor fixo</option>
              <option value="por_correcao">Por correção (Letramento)</option>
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
          ) : d.pricing === 'por_correcao' ? (
            <>
              <Field label="Preço por correção (R$)" required error={errors.price_per_correction_cents} hint="1 correção = 1 texto de aluno corrigido pela IA.">
                <input className="input" inputMode="decimal" placeholder="0,00" value={d.perCorrection} onChange={(e) => set('perCorrection', e.target.value)} />
              </Field>
              <CorrectionCost priceText={d.perCorrection} />
              <Field label="Mínimo de correções por mês" required error={errors.min_corrections} hint="A proposta não aceita menos. O que sobra no mês acumula até o fim do contrato.">
                <input className="input" inputMode="numeric" value={d.minCorrections} onChange={(e) => set('minCorrections', e.target.value.replace(/\D/g, ''))} />
              </Field>
            </>
          ) : (
            <Field label="Valor fixo por mês (R$)" required error={errors.fixed_cents}>
              <input className="input" inputMode="decimal" placeholder="0,00" value={d.fixed} onChange={(e) => set('fixed', e.target.value)} />
            </Field>
          )}
          {d.pricing !== 'por_correcao' && (
            <Field label="Limite de alunos licenciados" error={errors.student_limit} hint="Vazio = sem limite.">
              <input className="input" inputMode="numeric" value={d.limit} onChange={(e) => set('limit', e.target.value.replace(/\D/g, ''))} />
            </Field>
          )}
          <Field label="Texto comercial (opcional)" error={errors.features} hint="Uma linha por item (até 30), para apresentar o plano. Quem libera acesso são os recursos acima." wide>
            <textarea className="input" rows={4} value={d.features} onChange={(e) => set('features', e.target.value)} />
          </Field>
        </FormGrid>
      </form>
    </Modal>
  )
}

/**
 * Custo medido de IA por correção (toda a IA do Letramento nos últimos 90
 * dias ÷ correções), ao lado do preço do plano por correção: a referência
 * para não vender abaixo do custo.
 */
function CorrectionCost({ priceText }: { priceText: string }) {
  const cost = useAsync(() => literacyApi.packCost(), [])
  const price = priceText.trim() ? parseMoney(priceText) : 0
  if (cost.loading) return <p className="muted small field--wide">Carregando o custo medido…</p>
  if (cost.error || !cost.data) return <p className="muted small field--wide">Custo medido indisponível: {cost.error}</p>
  const c = cost.data
  if (!c.corrections) return <p className="muted small field--wide">Ainda não há custo medido: nenhuma correção nos últimos 90 dias.</p>
  return (
    <p className="notice field--wide">
      Custo de IA medido: <span className="strong">{formatPerCorrection(c.per_correction_cents)} por correção</span> ({formatNumber(c.corrections)} correções nos
      últimos 90 dias, temas inclusos).
      {price > 0 && ` Com este preço, a IA fica em ${formatPercent(c.per_correction_cents / price)} do valor.`}
    </p>
  )
}
