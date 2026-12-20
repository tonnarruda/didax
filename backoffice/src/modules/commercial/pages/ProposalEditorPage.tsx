import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { Button, Card, ConfirmDialog, ErrorState, FormField, LoadingState, PageHeader, StatusBadge } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { ApiError } from '@/services/errors'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { ApplyProposalForm } from '../components/ApplyProposalForm'
import { STALE_MESSAGE, useVersionedAction } from '../hooks/useContractAction'
import { commercialApi } from '../services/api'
import type { Proposal, ProposalStatus } from '../types'
import { PACKAGES, PROPOSAL_STATUS, proposalNumber, shownProposalStatus } from '../utils/labels'
import type { Errors } from '../validations/contract'
import { draftFromProposal, emptyDraft, fieldOf, proposalPayload, validateDraft, type ProposalDraft } from '../validations/proposal'

type Pending = { kind: 'status'; to: ProposalStatus } | { kind: 'delete' } | null

const STATUS_CONFIRM: Partial<Record<ProposalStatus, { title: string; message: string; label: string }>> = {
  enviada: {
    title: 'Marcar como enviada?',
    message: 'Depois de enviada, a proposta fica como a escola recebeu: não pode mais ser editada nem excluída. Para mudar as condições, duplique.',
    label: 'Marcar como enviada',
  },
  aceita: { title: 'Marcar como aceita?', message: 'A proposta fica registrada como aceita e pode ser aplicada a uma escola.', label: 'Marcar como aceita' },
  recusada: { title: 'Marcar como recusada?', message: 'A proposta fica registrada como recusada. Para oferecer outras condições, duplique.', label: 'Marcar como recusada' },
}

/** Criar e editar proposta comercial. Os totais são calculados pelo backend ao salvar. */
export function ProposalEditorPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const creating = !id
  const loaded = useAsync(() => (id ? commercialApi.proposal(id) : Promise.resolve(null)), [id])
  const table = useAsync(() => (creating ? commercialApi.priceTable() : Promise.resolve(null)), [creating])
  const { run, busy, stale } = useVersionedAction(loaded.reload)
  const [saved, setSaved] = useState<Proposal | null>(null)
  const [draft, setDraft] = useState<ProposalDraft | null>(null)
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<Pending>(null)
  const pdf = useMutation(() => commercialApi.downloadProposalPDF(saved?.id ?? ''))

  useEffect(() => {
    if (loaded.data) {
      setSaved(loaded.data)
      setDraft(draftFromProposal(loaded.data))
    }
  }, [loaded.data])
  useEffect(() => {
    if (creating && !table.loading) setDraft((d) => d ?? emptyDraft(table.data))
  }, [creating, table.loading, table.data])

  const editable = creating || saved?.status === 'rascunho'
  const back = <Link to="/comercial/planos?aba=propostas">Propostas</Link>

  if (!creating && loaded.loading && !saved) return <LoadingState />
  if (!creating && loaded.error && !saved) return <ErrorState message={loaded.error} onRetry={loaded.reload} />
  if (!draft) return <LoadingState />

  const setC = (patch: Partial<ProposalDraft['customer']>) => setDraft((d) => (d ? { ...d, customer: { ...d.customer, ...patch } } : d))
  const setT = (patch: Partial<ProposalDraft['terms']>) => setDraft((d) => (d ? { ...d, terms: { ...d.terms, ...patch } } : d))

  async function save(e: React.FormEvent) {
    e.preventDefault()
    if (!draft) return
    const errs = validateDraft(draft)
    setErrors(errs)
    if (Object.keys(errs).length) return
    const body = proposalPayload(draft)
    const p = await run(
      () => (saved ? commercialApi.updateProposal(saved.id, saved.version, body) : commercialApi.createProposal(body)),
      'Rascunho salvo.',
      (err) => {
        // Erro de validação do servidor vira erro no campo.
        if (err instanceof ApiError && err.details.length) setErrors(Object.fromEntries(err.details.map((d) => [fieldOf(d.field), d.reason])))
      },
    )
    if (!p) return
    setSaved(p)
    setDraft(draftFromProposal(p))
    if (creating) navigate(`/comercial/planos/propostas/${encodeURIComponent(p.id)}`, { replace: true })
  }

  async function confirmPending() {
    if (!saved || !pending) return
    if (pending.kind === 'delete') {
      const ok = await run(() => commercialApi.deleteProposal(saved.id).then(() => true), 'Rascunho excluído.')
      setPending(null)
      if (ok) navigate('/comercial/planos?aba=propostas', { replace: true })
      return
    }
    const to = pending.to
    const p = await run(() => commercialApi.setProposalStatus(saved.id, saved.version, to), `Proposta marcada como ${PROPOSAL_STATUS[to].label.toLowerCase()}.`)
    setPending(null)
    if (p) setSaved(p)
  }

  async function duplicate() {
    if (!saved) return
    const p = await run(() => commercialApi.duplicateProposal(saved.id), 'Proposta duplicada como rascunho.')
    if (p) navigate(`/comercial/planos/propostas/${encodeURIComponent(p.id)}`)
  }

  const st = saved ? PROPOSAL_STATUS[shownProposalStatus(saved)] : null
  const c = draft.customer
  const t = draft.terms
  const fixed = t.mode === 'valor_fechado'
  const dis = !editable
  const confirmCfg = pending?.kind === 'status' ? STATUS_CONFIRM[pending.to] : null

  return (
    <>
      <PageHeader
        breadcrumb={back}
        title={saved ? `Proposta nº ${proposalNumber(saved.number)}` : 'Nova proposta'}
        subtitle={saved ? <>{st && <StatusBadge tone={st.tone}>{st.label}</StatusBadge>} {saved.customer.name}</> : 'Rascunho: os valores são calculados ao salvar.'}
        actions={
          saved && (
            <>
              <Button onClick={() => pdf.run()} busy={pdf.busy}>
                Baixar PDF
              </Button>
              {saved.status === 'rascunho' && (
                <Button variant="primary" onClick={() => setPending({ kind: 'status', to: 'enviada' })}>
                  Marcar como enviada
                </Button>
              )}
              {saved.status === 'enviada' && (
                <>
                  <Button variant="primary" onClick={() => setPending({ kind: 'status', to: 'aceita' })}>
                    Aceita
                  </Button>
                  <Button onClick={() => setPending({ kind: 'status', to: 'recusada' })}>Recusada</Button>
                </>
              )}
              <Button onClick={duplicate} disabled={busy}>
                Duplicar
              </Button>
              {saved.status === 'rascunho' && (
                <Button variant="danger" onClick={() => setPending({ kind: 'delete' })}>
                  Excluir
                </Button>
              )}
            </>
          )
        }
      />
      {stale && (
        <p className="notice" role="alert">
          {STALE_MESSAGE}
        </p>
      )}
      {saved && !editable && (
        <p className="notice" role="status">
          Proposta {PROPOSAL_STATUS[saved.status].label.toLowerCase()}: fica como a escola recebeu e não pode ser editada. Para mudar as condições, duplique.
        </p>
      )}
      {saved?.status === 'aceita' && <ApplyProposalForm proposal={saved} run={run} busy={busy} />}

      {saved && (
        <Card title="Valores (calculados pelo sistema)">
          <dl className="dl">
            <div>
              <dt>Valor mensal</dt>
              <dd>{formatCents(saved.totals.monthly_cents)}</dd>
            </div>
            {saved.totals.annual_cents > 0 && (
              <div>
                <dt>Valor anual</dt>
                <dd>{formatCents(saved.totals.annual_cents)}</dd>
              </div>
            )}
            {saved.totals.discount_cents > 0 && (
              <div>
                <dt>Desconto</dt>
                <dd>
                  {formatCents(saved.totals.discount_cents)}
                  <span className="cell-sub">sobre {formatCents(saved.totals.gross_cents)}</span>
                </dd>
              </div>
            )}
            <div>
              <dt>Total da vigência</dt>
              <dd>{formatCents(saved.totals.total_cents)}</dd>
            </div>
            <div>
              <dt>Franquia de IA</dt>
              <dd>{formatNumber(saved.totals.monthly_credits)} créditos por mês</dd>
            </div>
            <div>
              <dt>Custo máximo de IA</dt>
              <dd>
                {formatCents(saved.totals.ai_cost_cents)} por mês
                <span className="cell-sub">{saved.totals.ai_share_pct}% do valor mensal</span>
              </dd>
            </div>
            <div>
              <dt>Validade</dt>
              <dd>{formatDate(saved.terms.valid_until)}</dd>
            </div>
          </dl>
        </Card>
      )}

      <form onSubmit={save} noValidate aria-label="Proposta">
        <Card title="Escola">
          <div className="form-grid">
            <FormField label="Nome da escola" required error={errors.name}>
              <input className="input" disabled={dis} value={c.name} onChange={(e) => setC({ name: e.target.value })} />
            </FormField>
            <FormField label="Razão social" error={errors.legal_name}>
              <input className="input" disabled={dis} value={c.legal_name} onChange={(e) => setC({ legal_name: e.target.value })} />
            </FormField>
            <FormField label="CNPJ" error={errors.cnpj}>
              <input className="input" disabled={dis} value={c.cnpj} onChange={(e) => setC({ cnpj: e.target.value })} />
            </FormField>
            <FormField label="Cidade" error={errors.city}>
              <input className="input" disabled={dis} value={c.city} onChange={(e) => setC({ city: e.target.value })} />
            </FormField>
            <FormField label="UF" error={errors.uf}>
              <input className="input" disabled={dis} maxLength={2} value={c.uf} onChange={(e) => setC({ uf: e.target.value.toUpperCase() })} />
            </FormField>
            <FormField label="Contato" error={errors.contact_name}>
              <input className="input" disabled={dis} value={c.contact_name} onChange={(e) => setC({ contact_name: e.target.value })} />
            </FormField>
            <FormField label="E-mail do contato" error={errors.contact_email}>
              <input className="input" type="email" disabled={dis} value={c.contact_email} onChange={(e) => setC({ contact_email: e.target.value })} />
            </FormField>
            <FormField label="Telefone do contato" error={errors.contact_phone}>
              <input className="input" disabled={dis} value={c.contact_phone} onChange={(e) => setC({ contact_phone: e.target.value })} />
            </FormField>
          </div>
        </Card>
        <Card title="Condições">
          <div className="form-grid">
            <FormField label="Forma de cobrança">
              <select className="input" disabled={dis} value={t.mode} onChange={(e) => setT({ mode: e.target.value as ProposalDraft['terms']['mode'] })}>
                <option value="por_professor">Por professor (preço da tabela)</option>
                <option value="valor_fechado">Valor fechado</option>
              </select>
            </FormField>
            <FormField label="Plano">
              <select className="input" disabled={dis} value={t.package} onChange={(e) => setT({ package: e.target.value })}>
                {PACKAGES.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.label}
                  </option>
                ))}
              </select>
            </FormField>
            <FormField label="Professores" required error={errors.teachers}>
              <input className="input" inputMode="numeric" disabled={dis} value={t.teachers} onChange={(e) => setT({ teachers: e.target.value.replace(/\D/g, '') })} />
            </FormField>
            {fixed ? (
              <>
                <FormField label="Valor fechado (R$)" error={errors.fixed_value}>
                  <input className="input" inputMode="decimal" disabled={dis} value={t.fixed_value} onChange={(e) => setT({ fixed_value: e.target.value })} />
                </FormField>
                <FormField label="Periodicidade">
                  <select className="input" disabled={dis} value={t.fixed_period} onChange={(e) => setT({ fixed_period: e.target.value as 'mes' | 'ano' })}>
                    <option value="mes">Mensal</option>
                    <option value="ano">Anual</option>
                  </select>
                </FormField>
              </>
            ) : (
              <FormField label="Desconto (%)" error={errors.discount_pct}>
                <input className="input" inputMode="numeric" disabled={dis} value={t.discount_pct} onChange={(e) => setT({ discount_pct: e.target.value.replace(/\D/g, '') })} />
              </FormField>
            )}
            <FormField label="Créditos de IA por professor (mês)" error={errors.credits_per_teacher}>
              <input
                className="input"
                inputMode="numeric"
                disabled={dis}
                value={t.credits_per_teacher}
                onChange={(e) => setT({ credits_per_teacher: e.target.value.replace(/\D/g, '') })}
              />
            </FormField>
            <FormField label="Duração (meses)" required error={errors.months}>
              <input className="input" inputMode="numeric" disabled={dis} value={t.months} onChange={(e) => setT({ months: e.target.value.replace(/\D/g, '') })} />
            </FormField>
            <FormField label="Válida até" required error={errors.valid_until}>
              <input className="input" type="date" disabled={dis} value={t.valid_until} onChange={(e) => setT({ valid_until: e.target.value })} />
            </FormField>
            <label className="field">
              <span className="field__label">Letramento (módulo adicional)</span>
              <span>
                <input
                  type="checkbox"
                  disabled={dis}
                  checked={t.fluency}
                  onChange={(e) => setT({ fluency: e.target.checked, letramento_teachers: e.target.checked ? t.letramento_teachers || t.teachers : '' })}
                />{' '}
                Incluir Letramento
              </span>
            </label>
            {t.fluency && (
              <FormField label="Professores com Letramento" error={errors.letramento_teachers}>
                <input
                  className="input"
                  inputMode="numeric"
                  disabled={dis}
                  value={t.letramento_teachers}
                  onChange={(e) => setT({ letramento_teachers: e.target.value.replace(/\D/g, '') })}
                />
              </FormField>
            )}
          </div>
          <FormField label="Condições comerciais" error={errors.notes} hint="Pagamento, reajuste, implantação. Vai no PDF como está escrito.">
            <textarea className="input" rows={4} disabled={dis} value={t.notes} onChange={(e) => setT({ notes: e.target.value })} />
          </FormField>
          {editable && (
            <div className="form-actions">
              <Button variant="ghost" onClick={() => navigate('/comercial/planos?aba=propostas')}>
                Voltar
              </Button>
              <Button variant="primary" type="submit" busy={busy}>
                Salvar rascunho
              </Button>
            </div>
          )}
        </Card>
      </form>

      <ConfirmDialog
        open={!!pending}
        danger={pending?.kind === 'delete'}
        title={pending?.kind === 'delete' ? 'Excluir este rascunho?' : (confirmCfg?.title ?? '')}
        message={
          pending?.kind === 'delete'
            ? `A proposta nº ${saved ? proposalNumber(saved.number) : ''} para ${saved?.customer.name ?? ''} será apagada.`
            : (confirmCfg?.message ?? '')
        }
        confirmLabel={pending?.kind === 'delete' ? 'Excluir rascunho' : confirmCfg?.label}
        busy={busy}
        onConfirm={confirmPending}
        onCancel={() => setPending(null)}
      />
    </>
  )
}
