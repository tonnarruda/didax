import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { commercialApi } from '@/api/commercial'
import { contractOpsApi, type ContractMode, type PriceTable, type Proposal, type ProposalInput, type ProposalStatus } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { ApiError, errorMessage } from '@/services/errors'
import { Button, Card, ConfirmDialog, ErrorState, Field, FormGrid, LoadingState, PageHeader, useToast } from '@/ui'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { centsToInput, isISODate, parseMoney } from '../finance/money'
import { ApplyProposalDialog } from './ApplyProposalDialog'
import { LETRAMENTO_LABEL, PACKAGES, PROPOSAL_STATUS, ProposalStatusBadge, proposalNumber } from './labels'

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
  fluency: boolean
  teachers: string
  letramento_teachers: string
  discount_pct: string
  fixed_value: string
  fixed_period: 'mes' | 'ano'
  credits_per_teacher: string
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

function emptyDraft(t?: PriceTable | null): Draft {
  return {
    school_id: '', name: '', legal_name: '', cnpj: '', city: '', uf: '', contact_name: '', contact_email: '', contact_phone: '',
    mode: 'por_professor', package: 'core', fluency: false, teachers: '', letramento_teachers: '', discount_pct: '', fixed_value: '',
    fixed_period: 'mes', credits_per_teacher: String(t?.credits_per_teacher ?? 100), months: '12', valid_until: inDays(5), notes: '',
  }
}

function draftOf(p: Proposal): Draft {
  const c = p.customer
  const t = p.terms
  return {
    ...c,
    mode: t.mode, package: t.package, fluency: !!t.fluency, teachers: t.teachers ? String(t.teachers) : '',
    letramento_teachers: t.fluency ? String(t.letramento_teachers || t.teachers || '') : '', discount_pct: t.discount_pct ? String(t.discount_pct) : '',
    fixed_value: centsToInput(t.fixed_cents), fixed_period: t.fixed_period === 'ano' ? 'ano' : 'mes', credits_per_teacher: String(t.credits_per_teacher ?? 0),
    months: t.months ? String(t.months) : '', valid_until: t.valid_until ?? '', notes: t.notes ?? '',
  }
}

/** Valida o rascunho e monta o corpo que o backend exige (proposal.Validate). */
export function proposalBody(d: Draft): { body?: ProposalInput; errors: Record<string, string> } {
  const e: Record<string, string> = {}
  const fixed = d.mode === 'valor_fechado'
  if (!d.name.trim()) e.name = 'Informe o nome da escola.'
  const cnpj = d.cnpj.replace(/\D/g, '')
  if (cnpj && cnpj.length !== 14) e.cnpj = 'O CNPJ tem 14 dígitos.'
  if (d.contact_email.trim() && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(d.contact_email.trim())) e.contact_email = 'E-mail inválido.'
  const phone = d.contact_phone.replace(/\D/g, '')
  if (phone && (phone.length < 10 || phone.length > 11)) e.contact_phone = 'Use DDD e número.'
  const teachers = num(d.teachers)
  if (teachers < 1 || teachers > 5000) e.teachers = 'De 1 a 5.000 professores.'
  const lt = num(d.letramento_teachers)
  if (d.fluency && (lt < 1 || lt > teachers)) e.letramento_teachers = 'De 1 até o total de professores.'
  if (!fixed && num(d.discount_pct) > 100) e.discount_pct = 'De 0 a 100%.'
  const fixedCents = fixed && d.fixed_value.trim() ? parseMoney(d.fixed_value) : 0
  if (!Number.isFinite(fixedCents)) e.fixed_value = 'Use um valor como 65.000,00.'
  if (num(d.credits_per_teacher) > 10000) e.credits_per_teacher = 'Até 10.000 créditos.'
  const months = num(d.months)
  if (months < 1 || months > 60) e.months = 'De 1 a 60 meses.'
  if (!isISODate(d.valid_until)) e.valid_until = 'Escolha a data.'
  if (d.notes.length > 2000) e.notes = 'Até 2.000 caracteres.'
  if (Object.keys(e).length) return { errors: e }
  return {
    errors: e,
    body: {
      customer: {
        school_id: d.school_id, name: d.name.trim(), legal_name: d.legal_name.trim(), cnpj, city: d.city.trim(), uf: d.uf.trim().toUpperCase(),
        contact_name: d.contact_name.trim(), contact_email: d.contact_email.trim(), contact_phone: phone,
      },
      terms: {
        mode: d.mode, package: d.package, fluency: d.fluency, teachers, letramento_teachers: d.fluency ? lt : 0,
        discount_pct: fixed ? 0 : num(d.discount_pct), fixed_cents: fixed ? fixedCents : 0, fixed_period: fixed ? d.fixed_period : '',
        credits_per_teacher: num(d.credits_per_teacher), months, valid_until: d.valid_until, notes: d.notes,
      },
    },
  }
}

const fieldOf = (f = '') => f.replace(/^(customer|terms)\./, '')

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
  const table = useAsync(() => (creating ? contractOpsApi.priceTable() : Promise.resolve(null)), [creating])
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
    if (creating && !table.loading) setD((x) => x ?? emptyDraft(table.data))
  }, [creating, table.loading, table.data])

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
  const x = saved?.totals
  const st = saved?.status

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
            'Rascunho: os valores são calculados ao salvar.'
          )
        }
        actions={
          saved && (
            <>
              <Button onClick={() => void pdf()} busy={busy}>
                Baixar PDF
              </Button>
              {canEdit && st === 'rascunho' && (
                <Button variant="primary" onClick={() => setPending({ kind: 'status', to: 'enviada' })}>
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
              {canEdit && st === 'aceita' && !saved.contract_id && (
                <Button variant="primary" onClick={() => setApplying(true)}>
                  Aplicar a uma escola
                </Button>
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
        <p className="notice">
          Proposta aplicada: o contrato já foi criado
          {saved.customer.school_id && (
            <>
              {' '}
              (<Link to={`/contratos/escola/${encodeURIComponent(saved.customer.school_id)}`}>ver contrato da escola</Link>)
            </>
          )}
          .
        </p>
      )}
      {!editable && saved && st !== 'rascunho' && <p className="muted small">Proposta {PROPOSAL_STATUS[st!].label.toLowerCase()}: só leitura. Para mudar as condições, duplique.</p>}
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
                    <option value="por_professor">Por professor (preço da tabela)</option>
                    <option value="valor_fechado">Valor fechado</option>
                  </select>
                </Field>
                <Field label="Nível" error={errors.package}>
                  <select className="input" value={d.package} onChange={(e) => set('package', e.target.value)}>
                    {PACKAGES.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.label}
                      </option>
                    ))}
                  </select>
                </Field>
                <Field label="Professores" required error={errors.teachers}>
                  <input className="input" inputMode="numeric" value={d.teachers} onChange={(e) => set('teachers', e.target.value.replace(/\D/g, ''))} />
                </Field>
                <Field label="Créditos de IA por professor/mês" error={errors.credits_per_teacher}>
                  <input className="input" inputMode="numeric" value={d.credits_per_teacher} onChange={(e) => set('credits_per_teacher', e.target.value.replace(/\D/g, ''))} />
                </Field>
                <label className="check">
                  <input type="checkbox" checked={d.fluency} onChange={(e) => set('fluency', e.target.checked)} />
                  <span>Incluir {LETRAMENTO_LABEL}</span>
                </label>
                {d.fluency && (
                  <Field label={`Professores com ${LETRAMENTO_LABEL}`} required error={errors.letramento_teachers}>
                    <input className="input" inputMode="numeric" value={d.letramento_teachers} onChange={(e) => set('letramento_teachers', e.target.value.replace(/\D/g, ''))} />
                  </Field>
                )}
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
                  <Field label="Desconto (%)" error={errors.discount_pct}>
                    <input className="input" inputMode="numeric" value={d.discount_pct} onChange={(e) => set('discount_pct', e.target.value.replace(/\D/g, ''))} />
                  </Field>
                )}
                <Field label="Duração (meses)" required error={errors.months}>
                  <input className="input" inputMode="numeric" value={d.months} onChange={(e) => set('months', e.target.value.replace(/\D/g, ''))} />
                </Field>
                <Field label="Validade da proposta" required error={errors.valid_until}>
                  <input className="input" type="date" value={d.valid_until} onChange={(e) => set('valid_until', e.target.value)} />
                </Field>
                <Field label="Condições comerciais" error={errors.notes} wide>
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
        <Card title="Valores" subtitle={saved ? 'Calculados pelo servidor com a tabela de preços.' : 'Salve o rascunho para calcular.'}>
          {x ? (
            <dl className="dl">
              {!fixed && (
                <>
                  <dt>Por professor</dt>
                  <dd>{formatCents(x.unit_cents)}</dd>
                  {x.letramento_cents > 0 && (
                    <>
                      <dt>{LETRAMENTO_LABEL}</dt>
                      <dd>{formatCents(x.letramento_cents)}</dd>
                    </>
                  )}
                  <dt>Bruto</dt>
                  <dd>{formatCents(x.gross_cents)}</dd>
                  <dt>Desconto</dt>
                  <dd>{formatCents(x.discount_cents)}</dd>
                </>
              )}
              <dt>Mensal</dt>
              <dd className="strong">{formatCents(x.monthly_cents)}</dd>
              <dt>Total da vigência</dt>
              <dd>{formatCents(x.total_cents)}</dd>
              <dt>Créditos de IA/mês</dt>
              <dd>{formatNumber(x.monthly_credits)}</dd>
              <dt>Custo de IA estimado</dt>
              <dd>
                {formatCents(x.ai_cost_cents)} ({x.ai_share_pct}% do mensal)
              </dd>
              {saved && (
                <>
                  <dt>Validade</dt>
                  <dd>{formatDate(saved.terms.valid_until)}</dd>
                </>
              )}
            </dl>
          ) : (
            <p className="muted">Sem valores ainda.</p>
          )}
        </Card>
      </div>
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
