import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { commercialApi } from '@/api/commercial'
import { contractOpsApi, type ContractMode, type Proposal, type ProposalInput, type ProposalStatus, type ProposalTotals } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Button, Card, ConfirmDialog, ErrorState, Field, FormGrid, LoadingState, PageHeader, useToast } from '@/ui'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { centsToInput, isISODate, parseMoney } from '../finance/money'
import { ApplyProposalDialog } from './ApplyProposalDialog'
import { packageLabel, PROPOSAL_STATUS, ProposalStatusBadge, proposalNumber } from './labels'
import { useModuleCatalog } from '@/hooks/useModuleCatalog'
import { modulesSummary } from '@/utils/modules'
import { chosenPlans, computeTotals, currentPrices, type PriceInputs } from './pricing'
import { PlanChooser } from './PlanChooser'

interface Draft {
  school_id: string
  name: string
  legal_name: string
  cnpj: string
  city: string
  uf: string
  contact_name: string
  contact_email: string
  contact_phone: string
  mode: ContractMode
  package: string
  plan_ids: string[]
  /** Cobrar implantação (padrão sim). */
  setup_fee: boolean
  students: string
  upfront: boolean
  /** À vista com o desconto estratégico (DIDAX-COM-005 §5.2). */
  strategic: boolean
  justification: string
  /** Responsável comercial (recebe a comissão). */
  sales_rep: string
  pilot: boolean
  fixed_value: string
  fixed_period: 'mes' | 'ano'
  months: string
  valid_until: string
  notes: string
}

const num = (v: string) => (/^\d+$/.test(v.trim()) ? Number(v.trim()) : 0)

function inDays(n: number): string {
  const d = new Date()
  d.setDate(d.getDate() + n)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export function emptyDraft(): Draft {
  return {
    school_id: '', name: '', legal_name: '', cnpj: '', city: '', uf: '', contact_name: '', contact_email: '', contact_phone: '',
    mode: 'por_aluno', package: '', plan_ids: [], setup_fee: true, students: '', upfront: false, pilot: false, fixed_value: '', fixed_period: 'mes',
    months: '12', valid_until: inDays(5), notes: '', strategic: false, justification: '', sales_rep: '',
  }
}

function draftOf(p: Proposal): Draft {
  const c = p.customer
  const t = p.terms
  return {
    ...c,
    mode: t.mode === 'valor_fechado' ? 'valor_fechado' : 'por_aluno', package: t.package, plan_ids: t.plan_ids?.length ? t.plan_ids : t.plan_id ? [t.plan_id] : [], setup_fee: !t.no_setup_fee, students: t.students ? String(t.students) : '',
    upfront: !!t.upfront, pilot: !!t.pilot, fixed_value: centsToInput(t.fixed_cents), fixed_period: t.fixed_period === 'ano' ? 'ano' : 'mes',
    months: t.months ? String(t.months) : '', valid_until: t.valid_until ?? '', notes: t.notes ?? '',
    strategic: !!t.strategic_discount, justification: t.discount_justification ?? '', sales_rep: t.sales_rep ?? '',
  }
}

/** Valida o rascunho e monta o corpo que o backend exige (proposal.Validate). */
export function proposalBody(d: Draft): { body?: ProposalInput; errors: Record<string, string> } {
  const e: Record<string, string> = {}
  const fixed = d.mode === 'valor_fechado'
  if (!d.name.trim()) e.name = 'Informe o nome da escola.'
  if (!d.plan_ids.length && !d.package) e.plan_ids = 'Escolha ao menos um plano.'
  const cnpj = d.cnpj.replace(/\D/g, '')
  if (cnpj && cnpj.length !== 14) e.cnpj = 'O CNPJ tem 14 dígitos.'
  if (d.contact_email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(d.contact_email.trim())) e.contact_email = 'E-mail inválido.'
  const phone = d.contact_phone.replace(/\D/g, '')
  if (phone && (phone.length < 10 || phone.length > 11)) e.contact_phone = 'Use DDD e número.'
  const students = fixed ? 0 : num(d.students)
  if (!fixed && (students < 1 || students > 1_000_000)) e.students = 'De 1 a 1.000.000 alunos.'
  const fixedCents = fixed && d.fixed_value.trim() ? parseMoney(d.fixed_value) : 0
  if (!Number.isFinite(fixedCents)) e.fixed_value = 'Use um valor como 65.000,00.'
  const months = num(d.months)
  if (months < 1 || months > 60) e.months = 'De 1 a 60 meses.'
  const upfront = !fixed && d.upfront
  if (upfront && months % 12 !== 0) e.upfront = 'À vista só com duração em anos completos (12, 24, 36… meses).'
  if (d.pilot && upfront) e.pilot = 'Escola-piloto não combina com pagamento anual à vista.'
  else if (d.pilot && fixed && d.fixed_period === 'ano') e.pilot = 'Escola-piloto não combina com valor fechado por ano.'
  if (!isISODate(d.valid_until)) e.valid_until = 'Escolha a data.'
  if (d.notes.length > 2000) e.notes = 'Até 2.000 caracteres.'
  const strategic = upfront && d.strategic
  if (strategic && d.justification.trim().length < 10) e.justification = 'Explique por que esta escola recebe o desconto estratégico (mínimo de 10 caracteres).'
  if (d.sales_rep.trim().length > 200) e.sales_rep = 'Até 200 caracteres.'
  if (Object.keys(e).length) return { errors: e }
  return {
    errors: e,
    body: {
      customer: {
        school_id: d.school_id, name: d.name.trim(), legal_name: d.legal_name.trim(), cnpj, city: d.city.trim(), uf: d.uf.trim().toUpperCase(),
        contact_name: d.contact_name.trim(), contact_email: d.contact_email.trim(), contact_phone: phone,
      },
      terms: {
        mode: d.mode, package: d.package, plan_ids: d.plan_ids, no_setup_fee: !d.setup_fee, students, upfront, pilot: d.pilot, fixed_cents: fixed ? fixedCents : 0,
        fixed_period: fixed ? d.fixed_period : '', months, valid_until: d.valid_until, notes: d.notes,
        strategic_discount: strategic, discount_justification: strategic ? d.justification.trim() : '', sales_rep: d.sales_rep.trim(),
      },
    },
  }
}

const fieldOf = (f = '') => f.replace(/^(customer|terms)\./, '')

/** Prévia a partir do rascunho (números inválidos contam como 0). */
export function draftPriceInputs(d: Draft, prices: ReturnType<typeof currentPrices>): PriceInputs {
  const fixed = d.mode === 'valor_fechado'
  const fixedCents = fixed && d.fixed_value.trim() ? parseMoney(d.fixed_value) : 0
  return {
    mode: d.mode, students: fixed ? 0 : num(d.students), upfront: !fixed && d.upfront, pilot: d.pilot,
    fixed_cents: Number.isFinite(fixedCents) ? fixedCents : 0, fixed_period: fixed ? d.fixed_period : '', months: num(d.months), ...prices,
    // No valor fechado os planos só definem os recursos: o valor é o combinado.
    addon_fixed_cents: fixed ? 0 : prices.addon_fixed_cents,
    no_setup_fee: !d.setup_fee,
    upfront_discount_pct: !fixed && d.upfront && d.strategic ? prices.strategic_discount_pct : prices.upfront_discount_pct,
  }
}

const STATUS_CONFIRM: Partial<Record<ProposalStatus, { title: string; message: string; label: string }>> = {
  enviada: { title: 'Marcar como enviada?', message: 'Depois de enviada, a proposta não pode mais ser editada nem excluída. Para mudar as condições, duplique.', label: 'Marcar como enviada' },
  aceita: { title: 'Marcar como aceita?', message: 'A proposta fica registrada como aceita e pode ser aplicada a uma escola.', label: 'Marcar como aceita' },
  recusada: { title: 'Marcar como recusada?', message: 'A proposta fica registrada como recusada. Para oferecer outras condições, duplique.', label: 'Marcar como recusada' },
}

type Pending = { kind: 'status'; to: ProposalStatus } | { kind: 'delete' } | null

/** Criar e editar proposta (RF-005). Os totais são calculados pelo backend ao salvar. */
export function ProposalEditorPage() {
  const { id } = useParams()
  const creating = !id
  const navigate = useNavigate()
  const toast = useToast()
  const canEdit = useCan('contratos.editar')
  const loaded = useAsync(() => (id ? contractOpsApi.proposal(id) : Promise.resolve(null)), [id])
  const conditions = useAsync(() => contractOpsApi.conditions(), [])
  const plans = useAsync(() => commercialApi.plans().then((r) => r.items), [])
  const catalog = useModuleCatalog().data?.catalog ?? []
  const schools = useAsync(() => commercialApi.contracts().then((r) => r.items), [])
  const [saved, setSaved] = useState<Proposal | null>(null)
  const [d, setD] = useState<Draft | null>(null)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [pending, setPending] = useState<Pending>(null)
  const [applying, setApplying] = useState(false)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (loaded.data) {
      setSaved(loaded.data)
      setD(draftOf(loaded.data))
    }
  }, [loaded.data])
  useEffect(() => {
    if (creating) setD((x) => x ?? emptyDraft())
  }, [creating])

  if (!creating && loaded.error && !saved) return <ErrorState message={loaded.error} onRetry={loaded.reload} />
  if (!d) return <LoadingState />

  const editable = canEdit && (creating || saved?.status === 'rascunho')
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setD((x) => (x ? { ...x, [k]: v } : x))
  const fixed = d.mode === 'valor_fechado'

  async function act<T>(fn: () => Promise<T>, success: string): Promise<T | undefined> {
    setBusy(true)
    try {
      const r = await fn()
      toast.success(success)
      return r
    } catch (err) {
      if (err instanceof ApiError && err.details.length) setErrors(Object.fromEntries(err.details.map((x) => [fieldOf(x.field), err.message])))
      toast.error(errorMessage(err))
      return undefined
    } finally {
      setBusy(false)
    }
  }

  async function save() {
    if (!d) return
    const r = proposalBody(d)
    setErrors(r.errors)
    if (!r.body) return
    const body = r.body
    const p = await act(() => (saved ? contractOpsApi.updateProposal(saved.id, saved.version, body) : contractOpsApi.createProposal(body)), 'Rascunho salvo.')
    if (!p) return
    setSaved(p)
    setD(draftOf(p))
    if (creating) navigate(`/contratos/propostas/${encodeURIComponent(p.id)}`, { replace: true })
  }

  async function confirmPending() {
    if (!saved || !pending) return
    if (pending.kind === 'delete') {
      const ok = await act(() => contractOpsApi.deleteProposal(saved.id).then(() => true), 'Rascunho excluído.')
      setPending(null)
      if (ok) navigate('/contratos/propostas', { replace: true })
      return
    }
    const to = pending.to
    const p = await act(() => contractOpsApi.setProposalStatus(saved.id, saved.version, to), `Proposta marcada como ${PROPOSAL_STATUS[to].label.toLowerCase()}.`)
    setPending(null)
    if (p) setSaved(p)
  }

  async function duplicate() {
    if (!saved) return
    const p = await act(() => contractOpsApi.duplicateProposal(saved.id), 'Proposta duplicada como rascunho.')
    if (p) navigate(`/contratos/propostas/${encodeURIComponent(p.id)}`)
  }

  async function pdf() {
    if (!saved) return
    setBusy(true)
    try {
      await contractOpsApi.downloadProposalPDF(saved.id, saved.number)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const confirmCfg = pending?.kind === 'status' ? STATUS_CONFIRM[pending.to] : null
  const st = saved?.status
  const chosen = chosenPlans(plans.data, d.plan_ids, d.package)
  const priced = chosen.some((p) => (p.pricing === 'por_aluno' ? p.price_per_student_cents > 0 : p.fixed_cents > 0))
  // Editando: prévia com o plano e as condições de hoje. Só leitura: o que o servidor gravou.
  const preview: { totals: ProposalTotals; inputs: PriceInputs } | null = editable
    ? (() => {
        const inputs = draftPriceInputs(d, currentPrices(chosen, conditions.data))
        return { inputs, totals: computeTotals(inputs) }
      })()
    : saved
      ? { inputs: saved.terms, totals: saved.totals }
      : null
  // Sem plano escolhido ainda, a dica do campo Plano já orienta: o aviso só vem depois da escolha.
  const unpriced = !fixed && (editable ? !plans.loading && chosen.length > 0 && !priced : !!saved && saved.terms.student_price_cents <= 0 && !saved.terms.addon_fixed_cents)
  const savedUnpriced = !!saved && saved.terms.mode === 'por_aluno' && saved.terms.student_price_cents <= 0

  return (
    <>
      <PageHeader
        back={{ to: '/contratos/propostas', label: 'Propostas' }}
        title={saved ? `Proposta nº ${proposalNumber(saved.number)}` : 'Nova proposta'}
        subtitle={
          saved ? (
            <span className="row">
              <ProposalStatusBadge p={saved} /> {saved.customer.name}
            </span>
          ) : (
            'Rascunho: a prévia usa o plano e as condições comerciais de hoje.'
          )
        }
        actions={
          saved && (
            <>
              <Button onClick={() => void pdf()} busy={busy}>
                Baixar PDF
              </Button>
              {canEdit && st === 'rascunho' && (
                <Button variant="primary" disabled={savedUnpriced} onClick={() => setPending({ kind: 'status', to: 'enviada' })}>
                  Marcar como enviada
                </Button>
              )}
              {canEdit && st === 'enviada' && (
                <>
                  <Button variant="primary" onClick={() => setPending({ kind: 'status', to: 'aceita' })}>
                    Aceita
                  </Button>
                  <Button onClick={() => setPending({ kind: 'status', to: 'recusada' })}>Recusada</Button>
                </>
              )}
              {canEdit && (
                <Button variant="ghost" onClick={() => void duplicate()}>
                  Duplicar
                </Button>
              )}
              {canEdit && st === 'rascunho' && (
                <Button variant="ghost" onClick={() => setPending({ kind: 'delete' })}>
                  Excluir rascunho
                </Button>
              )}
            </>
          )
        }
      />
      {saved?.contract_id && (
        <p className="notice notice--ok">
          Contrato gerado
          {saved.customer.school_id && (
            <>
              {': '}
              <Link to={`/contratos/escola/${encodeURIComponent(saved.customer.school_id)}`}>ver contrato e mensalidades</Link>
            </>
          )}
          .
        </p>
      )}
      {canEdit && st === 'aceita' && saved && !saved.contract_id && (
        <div className="notice notice--warn row row--between">
          <span>
            Proposta aceita. Próximo passo: gerar o contrato
            {saved.customer.school_id ? '.' : ' — a escola ainda não está no Didax e é cadastrada no mesmo passo.'}
          </span>
          <Button variant="primary" size="sm" onClick={() => setApplying(true)}>
            Gerar contrato
          </Button>
        </div>
      )}
      {!editable && saved ? (
        <ProposalSummary p={saved} />
      ) : (
      <div className="proposal-layout">
        <form
          className="stack"
          noValidate
          aria-label="Proposta"
          onSubmit={(e) => {
            e.preventDefault()
            void save()
          }}
        >
          <fieldset className="proposal-fieldset" disabled={!editable}>
            <Card title="Cliente">
              <FormGrid>
                <Field label="Escola já cadastrada" hint="Opcional: liga a proposta à escola.">
                  <select
                    className="input"
                    value={d.school_id}
                    onChange={(e) => {
                      const s = schools.data?.find((r) => r.school_id === e.target.value)
                      setD((x) => (x ? { ...x, school_id: e.target.value, name: s && !x.name ? s.school_name : x.name } : x))
                    }}
                  >
                    <option value="">Nenhuma (lead)</option>
                    {(schools.data ?? []).map((s) => (
                      <option key={s.school_id} value={s.school_id}>
                        {s.school_name}
                        {s.organization_name ? ` · ${s.organization_name}` : ''}
                      </option>
                    ))}
                  </select>
                </Field>
                <Field label="Nome da escola" required error={errors.name}>
                  <input className="input" value={d.name} maxLength={160} onChange={(e) => set('name', e.target.value)} />
                </Field>
                <Field label="Razão social" error={errors.legal_name}>
                  <input className="input" value={d.legal_name} onChange={(e) => set('legal_name', e.target.value)} />
                </Field>
                <Field label="CNPJ" error={errors.cnpj}>
                  <input className="input" inputMode="numeric" value={d.cnpj} onChange={(e) => set('cnpj', e.target.value)} />
                </Field>
                <Field label="Cidade" error={errors.city}>
                  <input className="input" value={d.city} onChange={(e) => set('city', e.target.value)} />
                </Field>
                <Field label="UF" error={errors.uf}>
                  <input className="input" value={d.uf} maxLength={2} onChange={(e) => set('uf', e.target.value)} />
                </Field>
                <Field label="Contato" error={errors.contact_name}>
                  <input className="input" value={d.contact_name} onChange={(e) => set('contact_name', e.target.value)} />
                </Field>
                <Field label="E-mail do contato" error={errors.contact_email}>
                  <input className="input" type="email" value={d.contact_email} onChange={(e) => set('contact_email', e.target.value)} />
                </Field>
                <Field label="Telefone do contato" error={errors.contact_phone}>
                  <input className="input" inputMode="tel" value={d.contact_phone} onChange={(e) => set('contact_phone', e.target.value)} />
                </Field>
              </FormGrid>
            </Card>
            <Card title="Condições">
              <FormGrid>
                <Field label="Forma de cobrança" error={errors.mode}>
                  <select className="input" value={d.mode} onChange={(e) => set('mode', e.target.value as ContractMode)}>
                    <option value="por_aluno">Por aluno (preço do plano)</option>
                    <option value="valor_fechado">Valor fechado</option>
                  </select>
                </Field>
                <div className="field field--wide">
                  <span className="field__label">Planos *</span>
                  <span className="field__hint">
                    {chosen.length
                      ? `Libera: ${modulesSummary(catalog, [...new Set(chosen.flatMap((p) => p.modules))])}.`
                      : d.package
                        ? `Proposta antiga no nível ${packageLabel(d.package)}: escolha os planos para atualizar.`
                        : 'Um plano principal e quantos adicionais quiser. Os preços somam.'}
                  </span>
                  <PlanChooser plans={plans.data ?? []} catalog={catalog} value={d.plan_ids} onChange={(ids) => set('plan_ids', ids)} error={errors.plan_ids ?? errors.package ?? errors.modules} />
                </div>
                {fixed ? (
                  <>
                    <Field label="Valor fechado (R$)" error={errors.fixed_value} hint="Obrigatório para enviar.">
                      <input className="input" inputMode="decimal" placeholder="0,00" value={d.fixed_value} onChange={(e) => set('fixed_value', e.target.value)} />
                    </Field>
                    <Field label="O valor é por" error={errors.fixed_period}>
                      <select className="input" value={d.fixed_period} onChange={(e) => set('fixed_period', e.target.value as 'mes' | 'ano')}>
                        <option value="mes">Mês</option>
                        <option value="ano">Ano</option>
                      </select>
                    </Field>
                  </>
                ) : (
                  <Field label="Alunos" required error={errors.students} hint="Alunos ativos no cadastro da escola. Professores são ilimitados.">
                    <input className="input" inputMode="numeric" value={d.students} onChange={(e) => set('students', e.target.value.replace(/\D/g, ''))} />
                  </Field>
                )}
                <Field label="Duração (meses)" required error={errors.months}>
                  <input className="input" inputMode="numeric" value={d.months} onChange={(e) => set('months', e.target.value.replace(/\D/g, ''))} />
                </Field>
                <Field label="Validade da proposta" required error={errors.valid_until}>
                  <input className="input" type="date" value={d.valid_until} onChange={(e) => set('valid_until', e.target.value)} />
                </Field>
                {!fixed && (
                  <div className="field">
                    <label className="check">
                      <input type="checkbox" checked={d.upfront} onChange={(e) => set('upfront', e.target.checked)} />
                      <span>
                        Pagamento anual à vista
                        {conditions.data
                          ? ` (${d.strategic ? `${conditions.data.strategic_discount_pct}% de desconto, estratégico` : `${conditions.data.upfront_discount_pct}% de desconto`})`
                          : ''}
                      </span>
                    </label>
                    {errors.upfront && (
                      <span className="field__error" role="alert">
                        {errors.upfront}
                      </span>
                    )}
                  </div>
                )}
                {!fixed && d.upfront && (
                  <div className="field">
                    <label className="check">
                      <input type="checkbox" checked={d.strategic} onChange={(e) => set('strategic', e.target.checked)} />
                      <span>Desconto estratégico{conditions.data ? ` (${conditions.data.strategic_discount_pct}% no lugar de ${conditions.data.upfront_discount_pct}%)` : ''}</span>
                    </label>
                    <span className="field__hint">Exige justificativa. Quem salvar a proposta fica registrado como quem aprovou.</span>
                  </div>
                )}
                {!fixed && d.upfront && d.strategic && (
                  <Field label="Justificativa do desconto estratégico" required error={errors.justification} wide>
                    <textarea className="input" rows={2} maxLength={2000} value={d.justification} onChange={(e) => set('justification', e.target.value)} />
                  </Field>
                )}
                <Field label="Responsável comercial" error={errors.sales_rep} hint="Recebe a comissão do contrato que nascer desta proposta.">
                  <input className="input" maxLength={200} value={d.sales_rep} onChange={(e) => set('sales_rep', e.target.value)} />
                </Field>
                <div className="field">
                  <label className="check">
                    <input type="checkbox" checked={d.setup_fee} disabled={d.pilot} onChange={(e) => set('setup_fee', e.target.checked)} />
                    <span>Cobrar implantação{conditions.data ? ` (${formatCents(conditions.data.setup_fee_cents)}, na 1ª mensalidade)` : ''}</span>
                  </label>
                  {d.pilot && <span className="field__hint">Escola-piloto já tem a implantação isenta.</span>}
                </div>
                <div className="field">
                  <label className="check">
                    <input type="checkbox" checked={d.pilot} onChange={(e) => set('pilot', e.target.checked)} />
                    <span>Escola-piloto</span>
                  </label>
                  {conditions.data && (
                    <span className="field__hint">
                      Implantação isenta e {conditions.data.pilot_months} primeiros meses com {conditions.data.pilot_discount_pct}% de desconto.
                    </span>
                  )}
                  {errors.pilot && (
                    <span className="field__error" role="alert">
                      {errors.pilot}
                    </span>
                  )}
                </div>
                <Field label="Observações" error={errors.notes} wide>
                  <textarea className="input" rows={3} maxLength={2000} value={d.notes} onChange={(e) => set('notes', e.target.value)} />
                </Field>
              </FormGrid>
            </Card>
          </fieldset>
          {editable && (
            <div className="row">
              <Button variant="primary" type="submit" busy={busy}>
                {saved ? 'Salvar rascunho' : 'Criar rascunho'}
              </Button>
            </div>
          )}
        </form>
        <Card title="Valores" subtitle={editable ? 'Prévia com o plano e as condições de hoje. O servidor recalcula ao salvar.' : 'Gravados na proposta.'}>
          <div className="stack">
            {unpriced && (
              <p className="notice notice--warn" role="alert">
                Os planos escolhidos estão sem preço: a proposta pode ser salva como rascunho, mas não pode ser enviada. Confira os preços em{' '}
                <Link to="/contratos/planos">Planos</Link> ou use valor fechado.
              </p>
            )}
            {preview ? <TotalsList totals={preview.totals} inputs={preview.inputs} /> : <p className="muted">Sem valores ainda.</p>}
            {saved && (
              <p className="muted small">Validade da proposta: {formatDate(saved.terms.valid_until)}</p>
            )}
          </div>
        </Card>
      </div>
      )}
      {pending && (
        <ConfirmDialog
          danger={pending.kind === 'delete'}
          title={pending.kind === 'delete' ? 'Excluir rascunho?' : confirmCfg?.title ?? 'Confirmar'}
          message={pending.kind === 'delete' ? 'O rascunho é apagado. Propostas enviadas não podem ser excluídas.' : confirmCfg?.message}
          confirmLabel={pending.kind === 'delete' ? 'Excluir' : confirmCfg?.label}
          busy={busy}
          onClose={() => setPending(null)}
          onConfirm={() => void confirmPending()}
        />
      )}
      {applying && saved && (
        <ApplyProposalDialog
          proposal={saved}
          schools={schools.data ?? []}
          onClose={() => setApplying(false)}
          onApplied={(schoolId) => navigate(`/contratos/escola/${encodeURIComponent(schoolId)}`)}
        />
      )}
    </>
  )
}

/** Prévia da conta: bruto, mínimo, mensal, à vista, piloto, implantação e total da vigência. */
export function TotalsList({ totals: x, inputs: t }: { totals: ProposalTotals; inputs: PriceInputs }) {
  const fixed = t.mode === 'valor_fechado'
  return (
    <dl className="dl" aria-label="Prévia dos valores">
      {fixed ? (
        <>
          <dt>Valor fechado</dt>
          <dd>
            {formatCents(t.fixed_cents)} por {t.fixed_period === 'ano' ? 'ano' : 'mês'}
          </dd>
        </>
      ) : (
        <>
          <dt>Alunos × preço por aluno</dt>
          <dd>
            {formatNumber(t.students)} × {t.student_price_cents > 0 ? formatCents(t.student_price_cents) : 'sem preço'} = {formatCents(x.gross_cents)}
          </dd>
          {(t.addon_fixed_cents ?? 0) > 0 && (
            <>
              <dt>Planos de valor fixo</dt>
              <dd>+ {formatCents(t.addon_fixed_cents ?? 0)}/mês</dd>
            </>
          )}
          {x.minimum_applied && (
            <>
              <dt>Mínimo do plano aplicado</dt>
              <dd>{formatCents(t.minimum_cents)}/mês (o bruto fica abaixo do mínimo)</dd>
            </>
          )}
        </>
      )}
      <dt>Mensal</dt>
      <dd className="strong">{formatCents(x.monthly_cents)}</dd>
      {x.upfront_discount_cents > 0 && (
        <>
          <dt>Desconto à vista ({t.upfront_discount_pct}%)</dt>
          <dd>− {formatCents(x.upfront_discount_cents)} por ano</dd>
        </>
      )}
      {x.annual_cents > 0 && (
        <>
          <dt>{fixed ? 'Por ano' : 'Anual à vista'}</dt>
          <dd>{formatCents(x.annual_cents)}</dd>
        </>
      )}
      {t.pilot && (
        <>
          <dt>Desconto de piloto</dt>
          <dd>
            {x.pilot_months > 0 ? `− ${formatCents(x.pilot_discount_cents)} (${x.pilot_months} ${x.pilot_months === 1 ? 'mês' : 'meses'} com ${t.pilot_discount_pct}%)` : '—'}
          </dd>
        </>
      )}
      <dt>Implantação</dt>
      <dd>{t.pilot ? 'Isenta (escola-piloto)' : t.no_setup_fee ? 'Não cobrada' : formatCents(x.setup_fee_cents)}</dd>
      <dt>Total da vigência</dt>
      <dd className="strong">
        {formatCents(x.total_cents)}
        {t.months > 0 && <span className="cell-sub">{t.months} meses{x.setup_fee_cents > 0 ? ', implantação na 1ª mensalidade' : ''}</span>}
      </dd>
    </dl>
  )
}

/** Proposta fechada (enviada, aceita, recusada): resumo para leitura, sem formulário. */
function ProposalSummary({ p }: { p: Proposal }) {
  const c = p.customer
  const t = p.terms
  const place = [c.city, c.uf].filter(Boolean).join('/')
  const contact = [c.contact_name, c.contact_email, c.contact_phone].filter(Boolean).join(' · ')
  return (
    <div className="proposal-layout">
      <div className="stack">
        <Card title="Cliente">
          <dl className="dl">
            <dt>Escola</dt>
            <dd>
              {c.school_id ? <Link to={`/contratos/escola/${encodeURIComponent(c.school_id)}`}>{c.name}</Link> : c.name}
              {!c.school_id && <span className="cell-sub">Ainda não é escola no Didax</span>}
            </dd>
            {(c.legal_name || c.cnpj) && (
              <>
                <dt>Razão social</dt>
                <dd>{[c.legal_name, c.cnpj && `CNPJ ${c.cnpj}`].filter(Boolean).join(' · ')}</dd>
              </>
            )}
            {place && (
              <>
                <dt>Cidade</dt>
                <dd>{place}</dd>
              </>
            )}
            {contact && (
              <>
                <dt>Contato</dt>
                <dd>{contact}</dd>
              </>
            )}
          </dl>
        </Card>
        <Card title="Condições">
          <dl className="dl">
            <dt>Plano</dt>
            <dd>
              {t.level_label || packageLabel(t.package)} · {t.mode === 'valor_fechado' ? `valor fechado por ${t.fixed_period === 'ano' ? 'ano' : 'mês'}` : `${formatNumber(t.students)} alunos`}
            </dd>
            <dt>Vigência</dt>
            <dd>{t.months} meses</dd>
            <dt>Pagamento</dt>
            <dd>
              {t.upfront ? `Anual à vista (${t.upfront_discount_pct}% de desconto)` : t.mode === 'valor_fechado' && t.fixed_period === 'ano' ? 'Anual' : 'Mensal'}
              {t.strategic_discount && ` · desconto estratégico aprovado por ${t.discount_approved_by || '—'}: ${t.discount_justification}`}
            </dd>
            <dt>Responsável comercial</dt>
            <dd>{t.sales_rep || '—'}</dd>
            <dt>Escola-piloto</dt>
            <dd>{t.pilot ? `Sim: implantação isenta e ${t.pilot_months} meses com ${t.pilot_discount_pct}%` : 'Não'}</dd>
            <dt>Validade da proposta</dt>
            <dd>{formatDate(t.valid_until)}</dd>
            {t.notes && (
              <>
                <dt>Observações</dt>
                <dd className="pre">{t.notes}</dd>
              </>
            )}
          </dl>
          <p className="muted small">Proposta fechada: só leitura. Para mudar as condições, duplique.</p>
        </Card>
      </div>
      <Card title="Valores" subtitle="Gravados na proposta.">
        <TotalsList totals={p.totals} inputs={p.terms} />
      </Card>
    </div>
  )
}
