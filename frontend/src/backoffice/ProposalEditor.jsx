import { cloneElement, useCallback, useEffect, useId, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { IconChevronLeft, IconDownload } from '../components/icons/Icons.jsx'
import {
  createProposal,
  deleteProposal,
  downloadProposalPDF,
  duplicateProposal,
  getPriceTable,
  getProposal,
  getSchool,
  listSchools,
  setProposalStatus,
  updateProposal,
} from './api.js'
import ApplyProposal from './ApplyProposal.jsx'
import { useConfirm } from './Confirm.jsx'
import { FLUENCY_ADDON, MODULE_PACKAGES, UFS, formatCredits, formatDate, maskCNPJ, maskPhone } from './format.js'
import {
  PICK_SCHOOL,
  PROPOSAL_STATUS,
  aiShare,
  computeTotals,
  customerFromSchool,
  dateBR,
  draftFromProposal,
  emptyDraft,
  fieldOf,
  formatBRL,
  letramentoTeachers,
  levelLabel,
  previewTerms,
  proposalPayload,
  shownStatus,
  validateDraft,
} from './proposals.js'

/**
 * Montar uma proposta comercial (nova ou rascunho) e acompanhar a resposta.
 * Formulário à esquerda, conta ao vivo à direita. Só o rascunho muda: depois
 * de enviada, a proposta é o que a escola recebeu, e mudar é duplicar.
 */
export default function ProposalEditorRoute() {
  const { id } = useParams()
  // Uma instância por proposta: ao duplicar, o estado da anterior não vaza.
  return <ProposalEditor key={id ?? 'nova'} id={id} />
}

function ProposalEditor({ id }) {
  const creating = !id
  const navigate = useNavigate()
  const confirm = useConfirm()
  const uid = useId()

  const [table, setTable] = useState(null)
  const [saved, setSaved] = useState(null) // proposta como está no servidor
  const [draft, setDraft] = useState(null)
  const [schools, setSchools] = useState(null)
  const [errors, setErrors] = useState({})
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState('')

  const load = useCallback(async () => {
    setError('')
    try {
      const [t, p] = await Promise.all([getPriceTable(), creating ? Promise.resolve(null) : getProposal(id)])
      setTable(t)
      setSaved(p)
      setDraft(p ? draftFromProposal(p) : emptyDraft(t))
    } catch (err) {
      setError(err.message)
    }
  }, [creating, id])
  useEffect(() => {
    load()
  }, [load])

  const editable = creating || saved?.status === 'rascunho'
  const dirty = useMemo(() => {
    if (!draft) return false
    if (!saved) return true
    return JSON.stringify(proposalPayload(draft)) !== JSON.stringify(proposalPayload(draftFromProposal(saved)))
  }, [draft, saved])

  // Fechar a aba com alterações não salvas pede confirmação do navegador.
  useEffect(() => {
    if (!dirty || !editable) return undefined
    const warn = (e) => e.preventDefault()
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [dirty, editable])

  const linked = Boolean(draft?.customer.school_id)
  useEffect(() => {
    if (!linked || schools) return
    listSchools()
      .then((list) => setSchools([...list].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))))
      .catch(() => setSchools([]))
  }, [linked, schools])

  if (error && !draft)
    return (
      <section className="bo-page">
        <BackLink />
        <p className="bo__alert" role="alert">
          {error}
        </p>
      </section>
    )
  if (!draft) return <p className="bo__muted">Carregando…</p>

  const c = draft.customer
  const t = draft.terms
  const terms = previewTerms(draft, table, saved)
  const totals = computeTotals(terms)
  const share = aiShare(totals)
  const perTeacher = t.mode === 'por_professor'
  const annual = !perTeacher && t.fixed_period === 'ano'
  const unpriced = perTeacher && (!terms.level_price_cents || (t.fluency && !terms.letramento_price_cents))
  const status = saved ? shownStatus(saved) : null

  const setC = (patch) => setDraft((d) => ({ ...d, customer: { ...d.customer, ...patch } }))
  const setT = (patch) => setDraft((d) => ({ ...d, terms: { ...d.terms, ...patch } }))

  const fail = (err) => {
    const fe = {}
    for (const d of err.details ?? []) fe[fieldOf(d.field)] = 'Verifique este campo.'
    setErrors(fe)
    setError(
      err.status === 409 && /outra pessoa/.test(err.message)
        ? 'Outra pessoa salvou esta proposta antes de você. Recarregue a página para ver a versão atual.'
        : err.message,
    )
  }

  const run = async (what, fn) => {
    setBusy(what)
    setError('')
    setNotice('')
    try {
      await fn()
    } catch (err) {
      fail(err)
    } finally {
      setBusy('')
    }
  }

  const save = (e) => {
    e?.preventDefault()
    const found = validateDraft(draft)
    setErrors(found)
    if (Object.keys(found).length) {
      setError('Confira os campos destacados.')
      // No celular a ação fica na barra de baixo: leva o operador ao campo.
      setTimeout(() => document.querySelector('.bo-prop__form [aria-invalid="true"]')?.focus(), 0)
      return
    }
    run('save', async () => {
      const body = proposalPayload(draft)
      if (creating) {
        const p = await createProposal(body)
        navigate(`/propostas/${p.id}`, { replace: true })
        return
      }
      const p = await updateProposal(saved.id, saved.version, body)
      setSaved(p)
      setDraft(draftFromProposal(p))
      setNotice('Rascunho salvo.')
    })
  }

  const send = async () => {
    const ok = await confirm({
      title: 'Marcar como enviada?',
      message: 'Depois de enviada, a proposta fica como a escola recebeu: não pode mais ser editada nem excluída. Para mudar as condições, você duplica.',
      confirmLabel: 'Marcar como enviada',
    })
    if (ok) run('status', async () => setSaved(await setProposalStatus(saved.id, saved.version, 'enviada')))
  }
  const decide = async (to) => {
    const ok = await confirm({
      title: to === 'aceita' ? 'Marcar como aceita?' : 'Marcar como recusada?',
      message:
        to === 'aceita'
          ? 'A proposta sai da lista de abertas e fica registrada como aceita.'
          : 'A proposta fica registrada como recusada. Para oferecer outras condições, duplique.',
      confirmLabel: to === 'aceita' ? 'Marcar como aceita' : 'Marcar como recusada',
    })
    if (ok) run('status', async () => setSaved(await setProposalStatus(saved.id, saved.version, to)))
  }
  const duplicate = () =>
    run('duplicate', async () => {
      const p = await duplicateProposal(saved.id)
      navigate(`/propostas/${p.id}`)
    })
  const remove = async () => {
    const ok = await confirm({
      title: 'Excluir este rascunho?',
      message: `A proposta nº ${String(saved.number).padStart(4, '0')} para ${saved.customer.name} será apagada.`,
      confirmLabel: 'Excluir rascunho',
      tone: 'danger',
    })
    if (ok)
      run('delete', async () => {
        await deleteProposal(saved.id)
        navigate('/propostas', { replace: true })
      })
  }
  const pdf = () => run('pdf', () => downloadProposalPDF(saved.id))

  const pickSchool = (schoolId) => {
    if (!schoolId) return setC({ school_id: '' })
    run('school', async () => {
      const s = await getSchool(schoolId)
      setC(customerFromSchool(s))
    })
  }

  // Rótulo por htmlFor e mensagem por aria-describedby, como o cadastro da escola.
  const field = (key, label, input, { wide = false, hint } = {}) => {
    const fid = `${uid}-${key}`
    const note = errors[key] || hint
    return (
      <div className={`field${errors[key] ? ' field--error' : ''}${wide ? ' bo__wide' : ''}`}>
        <label className="field__label" htmlFor={fid}>
          {label}
        </label>
        {cloneElement(input, { id: fid, 'aria-invalid': errors[key] ? 'true' : undefined, 'aria-describedby': note ? `${fid}-note` : undefined })}
        {note && (
          <span id={`${fid}-note`} className={errors[key] ? 'field__error' : 'field__hint'}>
            {note}
          </span>
        )}
      </div>
    )
  }

  const title = creating ? 'Nova proposta' : saved.customer.name
  const primary = editable
    ? {
        label: busy === 'save' ? 'Salvando…' : creating ? 'Salvar rascunho' : dirty ? 'Salvar rascunho' : 'Rascunho salvo',
        onClick: save,
        disabled: Boolean(busy) || (!creating && !dirty),
      }
    : { label: busy === 'pdf' ? 'Gerando…' : 'Baixar PDF', onClick: pdf, disabled: Boolean(busy), icon: true }

  return (
    <section className="bo-page bo-prop">
      <div className="bo-head__text">
        <BackLink />
        <h1 className="bo-head__title">{title}</h1>
        {saved && (
          <p className="bo-head__sub bo-facts">
            <span className={`bo__pill bo__pill--${PROPOSAL_STATUS[status].tone}`}>{PROPOSAL_STATUS[status].label}</span>
            <span>
              Nº {String(saved.number).padStart(4, '0')} · criada por {saved.created_by || 'equipe Didax'} em {formatDate(saved.created_at)}
            </span>
          </p>
        )}
      </div>

      {saved?.status === 'enviada' && (
        <p className="bo__warn bo__warn--flush bo-prop__notice" role="status">
          {saved.expired
            ? `Venceu em ${dateBR(saved.terms.valid_until)} sem resposta.`
            : `Enviada em ${formatDate(saved.sent_at)}, válida até ${dateBR(saved.terms.valid_until)}.`}{' '}
          Esta é a versão que a escola recebeu: para mudar as condições, duplique.
        </p>
      )}
      {saved?.status === 'aceita' && (
        <p className="bo__ok" role="status">
          {saved.direct
            ? `Registrada direto na escola em ${formatDate(saved.decided_at)}: o cliente fechou fora do sistema e esta proposta não foi enviada. Ela guarda a origem do contrato.`
            : `Aceita em ${formatDate(saved.decided_at)}.`}
        </p>
      )}
      {saved?.status === 'aceita' && <ApplyProposal proposal={saved} />}
      {saved?.status === 'recusada' && (
        <p className="bo__muted bo-prop__notice" role="status">
          Recusada em {formatDate(saved.decided_at)}.
        </p>
      )}
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      {notice && (
        <p className="bo__ok" role="status">
          {notice}
        </p>
      )}

      <div className="bo-prop__layout">
        <form id={`${uid}-form`} className="bo__card bo__schoolform bo-prop__form" onSubmit={save} noValidate aria-label="Proposta">
          <fieldset disabled={!editable}>
            <legend>Escola</legend>
            <div className="bo-segmented bo-prop__seg" role="group" aria-label="Para quem é a proposta">
              <button type="button" className="bo-segmented__item" aria-pressed={!linked} onClick={() => linked && setC({ school_id: '' })}>
                Escola nova
              </button>
              <button type="button" className="bo-segmented__item" aria-pressed={linked} onClick={() => !linked && setC({ school_id: PICK_SCHOOL })}>
                Já cadastrada
              </button>
            </div>
            <div className="bo__grid">
              {linked &&
                field(
                  'school_id',
                  'Escola cadastrada',
                  <select className="select" value={c.school_id === PICK_SCHOOL ? '' : c.school_id} onChange={(e) => pickSchool(e.target.value)}>
                    <option value="" disabled>
                      {schools ? 'Escolha a escola' : 'Carregando escolas…'}
                    </option>
                    {(schools ?? []).map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name}
                        {s.address?.city ? ` · ${s.address.city}/${s.address.uf}` : ''}
                      </option>
                    ))}
                  </select>,
                  { wide: true, hint: 'Os dados vêm do cadastro; o que mudar aqui vale só para a proposta.' },
                )}
              {field('name', 'Nome da escola', <input className="input" value={c.name} maxLength={200} onChange={(e) => setC({ name: e.target.value })} />, {
                wide: true,
              })}
              {field(
                'legal_name',
                'Razão social (opcional)',
                <input className="input" value={c.legal_name} maxLength={200} onChange={(e) => setC({ legal_name: e.target.value })} />,
                { wide: true },
              )}
              {field(
                'cnpj',
                'CNPJ (opcional)',
                <input
                  className="input"
                  inputMode="numeric"
                  placeholder="00.000.000/0000-00"
                  value={c.cnpj}
                  onChange={(e) => setC({ cnpj: maskCNPJ(e.target.value) })}
                />,
              )}
              <div className="bo-prop__city">
                {field('city', 'Cidade', <input className="input" value={c.city} maxLength={200} onChange={(e) => setC({ city: e.target.value })} />)}
                {field(
                  'uf',
                  'UF',
                  <select className="select" value={c.uf} onChange={(e) => setC({ uf: e.target.value })}>
                    <option value="">—</option>
                    {UFS.map((uf) => (
                      <option key={uf} value={uf}>
                        {uf}
                      </option>
                    ))}
                  </select>,
                )}
              </div>
              {field(
                'contact_name',
                'A/C (quem recebe a proposta)',
                <input className="input" value={c.contact_name} maxLength={200} onChange={(e) => setC({ contact_name: e.target.value })} />,
                { wide: true },
              )}
              {field(
                'contact_email',
                'E-mail',
                <input className="input" type="email" value={c.contact_email} maxLength={200} onChange={(e) => setC({ contact_email: e.target.value })} />,
              )}
              {field(
                'contact_phone',
                'Telefone',
                <input
                  className="input"
                  inputMode="tel"
                  placeholder="(00) 00000-0000"
                  value={c.contact_phone}
                  onChange={(e) => setC({ contact_phone: maskPhone(e.target.value) })}
                />,
              )}
            </div>
          </fieldset>

          <fieldset disabled={!editable}>
            <legend>Condições</legend>
            <div className="bo-segmented bo-prop__seg" role="group" aria-label="Forma de cobrança">
              <button type="button" className="bo-segmented__item" aria-pressed={perTeacher} onClick={() => setT({ mode: 'por_professor' })}>
                Por professor
              </button>
              <button type="button" className="bo-segmented__item" aria-pressed={!perTeacher} onClick={() => setT({ mode: 'valor_fechado' })}>
                Valor fechado
              </button>
            </div>
            <div className="bo__grid">
              {field(
                'package',
                'Módulos',
                <select className="select" value={t.package} onChange={(e) => setT({ package: e.target.value })}>
                  {MODULE_PACKAGES.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.label}
                      {perTeacher ? ` · ${table?.levels?.[p.id] ? `${formatBRL(table.levels[p.id])} por professor` : 'sem preço'}` : ''}
                    </option>
                  ))}
                </select>,
                { hint: 'O Gestão inclui tudo do Core.' },
              )}
              {field(
                'teachers',
                'Professores',
                <input
                  className="input"
                  inputMode="numeric"
                  value={t.teachers}
                  onChange={(e) => setT({ teachers: e.target.value.replace(/\D/g, '').slice(0, 4) })}
                />,
              )}
              <div className="field bo__wide">
                <label className="bo__check">
                  <input type="checkbox" checked={t.fluency} onChange={(e) => setT({ fluency: e.target.checked })} aria-describedby={`${uid}-fluency-note`} />
                  {FLUENCY_ADDON.label}
                </label>
                <span id={`${uid}-fluency-note`} className="field__hint">
                  Módulo adicional
                  {perTeacher && table?.letramento ? `: + ${formatBRL(table.letramento)} por professor` : ''}. Hoje inclui a avaliação de fluência leitora.
                </span>
              </div>
              {t.fluency &&
                field(
                  'letramento_teachers',
                  'Professores com Letramento',
                  <input
                    className="input"
                    inputMode="numeric"
                    value={t.letramento_teachers}
                    onChange={(e) => setT({ letramento_teachers: e.target.value.replace(/\D/g, '').slice(0, 4) })}
                  />,
                  { hint: 'Em geral, os de Língua Portuguesa. Cobrado só por eles.' },
                )}
              {perTeacher ? (
                field(
                  'discount_pct',
                  'Desconto (%)',
                  <input
                    className="input"
                    inputMode="numeric"
                    placeholder="0"
                    value={t.discount_pct}
                    onChange={(e) => setT({ discount_pct: e.target.value.replace(/\D/g, '').slice(0, 3) })}
                  />,
                )
              ) : (
                <div className="bo-prop__pair">
                  {field(
                    'fixed_value',
                    'Valor fechado',
                    <input
                      className="input"
                      inputMode="decimal"
                      placeholder="0,00"
                      value={t.fixed_value}
                      onChange={(e) => setT({ fixed_value: e.target.value })}
                    />,
                    { hint: annual ? 'Em reais, por ano, para a escola toda.' : 'Em reais, por mês, para a escola toda.' },
                  )}
                  {field(
                    'fixed_period',
                    'Período',
                    <select className="select" value={t.fixed_period} onChange={(e) => setT({ fixed_period: e.target.value })}>
                      <option value="mes">Por mês</option>
                      <option value="ano">Por ano</option>
                    </select>,
                  )}
                </div>
              )}
              {field(
                'credits_per_teacher',
                'Franquia de IA por professor',
                <input
                  className="input"
                  inputMode="numeric"
                  value={t.credits_per_teacher}
                  onChange={(e) => setT({ credits_per_teacher: e.target.value.replace(/\D/g, '').slice(0, 5) })}
                />,
                { hint: 'Créditos por mês, somados num saldo da escola.' },
              )}
              {field(
                'months',
                'Duração do contrato (meses)',
                <input
                  className="input"
                  inputMode="numeric"
                  value={t.months}
                  onChange={(e) => setT({ months: e.target.value.replace(/\D/g, '').slice(0, 2) })}
                />,
              )}
              {field(
                'valid_until',
                'Proposta válida até',
                <input className="input" type="date" value={t.valid_until} onChange={(e) => setT({ valid_until: e.target.value })} />,
              )}
              {field(
                'notes',
                'Condições para a escola (opcional)',
                <textarea className="input bo-prop__notes" rows={4} maxLength={2000} value={t.notes} onChange={(e) => setT({ notes: e.target.value })} />,
                { wide: true, hint: 'Pagamento, reajuste, implantação, treinamento. Vai no PDF como está escrito.' },
              )}
            </div>
          </fieldset>
        </form>

        <aside className="bo__card bo-prop__summary" aria-labelledby={`${uid}-sum`}>
          <h2 id={`${uid}-sum`} className="bo-prop__sumtitle">
            Resumo
          </h2>
          <p className="bo-prop__label">{annual ? 'Valor anual' : 'Valor mensal'}</p>
          <p className="bo-prop__big">{formatBRL(annual ? totals.annual_cents : totals.monthly_cents)}</p>
          <dl className="bo-prop__lines">
            {perTeacher ? (
              <>
                <Line
                  term={`${levelLabel(t.package)} · ${Number(t.teachers) || 0} × ${formatBRL(terms.level_price_cents)}`}
                  value={formatBRL(terms.level_price_cents * (Number(t.teachers) || 0))}
                />
                {t.fluency && (
                  <Line
                    term={`${FLUENCY_ADDON.label} · ${letramentoTeachers(terms)} × ${formatBRL(terms.letramento_price_cents)}`}
                    value={formatBRL(totals.letramento_cents)}
                  />
                )}
                {totals.discount_cents > 0 && <Line term={`Desconto de ${Number(t.discount_pct)}%`} value={`− ${formatBRL(totals.discount_cents)}`} />}
              </>
            ) : (
              <>
                <Line
                  term={`${planLabelOf(t)} · valor fechado${annual ? ' por ano' : ''}`}
                  value={formatBRL(annual ? totals.annual_cents : totals.monthly_cents)}
                />
                {annual && <Line term="Equivale por mês" value={formatBRL(totals.monthly_cents)} />}
              </>
            )}
            <Line term={`Contrato de ${Number(t.months) || 0} ${Number(t.months) === 1 ? 'mês' : 'meses'}`} value={formatBRL(totals.total_cents)} strong />
            <Line term="Franquia de IA por mês" value={`${formatCredits(totals.monthly_credits)} créditos`} />
          </dl>
          {unpriced && (
            <p className="bo__warn bo-prop__sumwarn">
              {!terms.level_price_cents ? `${levelLabel(t.package)} está sem preço` : `${FLUENCY_ADDON.label} está sem preço`} na tabela. O rascunho salva, mas
              só pode ser enviado com o preço definido. <Link to="/propostas?aba=precos">Abrir a tabela de preços</Link>
            </p>
          )}
          <div className={`bo-prop__internal${share.over ? ' bo-prop__internal--over' : ''}`}>
            <p className="bo-prop__label">Só para a equipe Didax</p>
            <p>
              {share.text}
              {share.over ? '. Acima do limite de 15%: suba o preço ou reduza a franquia.' : totals.monthly_credits && totals.monthly_cents ? '.' : ''}
            </p>
          </div>

          <div className="bo-prop__actions">
            <button type="button" className="btn btn--primary" onClick={primary.onClick} disabled={primary.disabled}>
              {primary.icon && <IconDownload aria-hidden="true" />} {primary.label}
            </button>
            {saved?.status === 'rascunho' && (
              <>
                <button
                  type="button"
                  className="btn btn--ghost"
                  onClick={pdf}
                  disabled={Boolean(busy) || dirty}
                  aria-describedby={dirty ? `${uid}-dirty` : undefined}
                >
                  <IconDownload aria-hidden="true" /> {busy === 'pdf' ? 'Gerando…' : 'Baixar PDF'}
                </button>
                <button type="button" className="btn btn--ghost" onClick={send} disabled={Boolean(busy) || dirty || unpriced}>
                  Marcar como enviada
                </button>
                {dirty && (
                  <p id={`${uid}-dirty`} className="bo__muted bo-prop__hint">
                    Salve o rascunho para baixar o PDF ou marcar como enviada.
                  </p>
                )}
                <button type="button" className="btn btn--subtle bo-prop__danger" onClick={remove} disabled={Boolean(busy)}>
                  Excluir rascunho
                </button>
              </>
            )}
            {saved?.status === 'enviada' && (
              <>
                <button type="button" className="btn btn--ghost" onClick={() => decide('aceita')} disabled={Boolean(busy)}>
                  Marcar como aceita
                </button>
                <button type="button" className="btn btn--ghost" onClick={() => decide('recusada')} disabled={Boolean(busy)}>
                  Marcar como recusada
                </button>
              </>
            )}
            {saved && saved.status !== 'rascunho' && (
              <button type="button" className="btn btn--subtle" onClick={duplicate} disabled={Boolean(busy)}>
                Duplicar como novo rascunho
              </button>
            )}
          </div>
        </aside>
      </div>

      {/* Celular: o total e a ação principal ficam ao alcance do polegar. */}
      <div className="bo-prop__bar" aria-hidden="true">
        <span>
          <span className="bo-prop__label">{annual ? 'Por ano' : 'Por mês'}</span>
          <strong>{formatBRL(annual ? totals.annual_cents : totals.monthly_cents)}</strong>
        </span>
        <button type="button" className="btn btn--primary" tabIndex={-1} onClick={primary.onClick} disabled={primary.disabled}>
          {primary.label}
        </button>
      </div>
    </section>
  )
}

function planLabelOf(t) {
  return t.fluency ? `${levelLabel(t.package)} + ${FLUENCY_ADDON.label}` : levelLabel(t.package)
}

function Line({ term, value, strong = false }) {
  return (
    <div className={`bo-prop__line${strong ? ' bo-prop__line--strong' : ''}`}>
      <dt>{term}</dt>
      <dd>{value}</dd>
    </div>
  )
}

function BackLink() {
  return (
    <Link to="/propostas" className="bo-back">
      <IconChevronLeft aria-hidden="true" /> Propostas
    </Link>
  )
}
