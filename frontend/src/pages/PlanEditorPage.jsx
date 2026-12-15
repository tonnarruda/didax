import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom'

import * as ai from '../api/ai.js'
import * as schoolApi from '../api/school.js'
import { useSession } from '../app/session.jsx'
import { useResource } from '../app/useResource.js'
import { AnnualEditor, LessonEditor } from '../components/plans/PlanEditors.jsx'
import { Badge, Banner, Button, Confirm, Menu, PanelState, Spinner, Tabs } from '../components/ui'
import { describeError, reasonText } from '../lib/errors.js'
import { originLabel } from '../lib/format.js'
import {
  cleanAnnual,
  cleanContent,
  clearDraft,
  draftFrom,
  draftText,
  isDirty,
  LESSON_TABS,
  LIMITS,
  loadDraft,
  patchFor,
  planErrors,
  planRights,
  rebase,
  saveDraft,
  tabsWithErrors,
} from '../lib/plans.js'
import './PlansPage.css'

const storage = typeof window !== 'undefined' ? window.sessionStorage : undefined
const originTone = { AI: 'info', MANUAL: 'neutral', ADAPTATION: 'warning' }
const AUTOSAVE_MS = 1500
const TIME = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit', timeZone: 'America/Sao_Paulo' })
const noErrors = { fields: {}, skills: {} }
const cleaned = (d) => ({ ...d, content: cleanContent(d.content), annual: cleanAnnual(d.annual) })

/**
 * Plano (SPEC-005 FR-89), no modelo do editor da main: trilha, título
 * editável, abas do plano de aula e salvamento automático 1,5 s depois da
 * última mudança (um salvamento por vez, com a versão em que a edição
 * começou, SPEC-004 FR-76). Se o plano mudou em outra aba, o 409 pausa o
 * salvamento sem apagar o texto (BR-57, AC-86): copiar, juntar à versão nova
 * (por seção) ou ficar com a nova. Quem não é o autor só lê.
 */
export default function PlanEditorPage() {
  const { id } = useParams()
  const s = useSession()
  const navigate = useNavigate()
  const location = useLocation()
  const load = useCallback((api, signal) => ai.getPlan(api, id, { signal }), [id])
  const plan = useResource(load)
  const p = plan.data
  const setPlanData = plan.setData
  const rights = planRights(p, { id: s.user?.id, role: s.role })
  const readOnly = !rights.edit

  const [base, setBase] = useState(null)
  const [draft, setDraft] = useState(null)
  const [version, setVersion] = useState(0)
  const [tab, setTab] = useState(LESSON_TABS[0].id)
  const [errors, setErrors] = useState(noErrors)
  const [notice, setNotice] = useState(null)
  const [conflict, setConflict] = useState(null) // {latest, mine0}
  const [restored, setRestored] = useState(false)
  const [saving, setSaving] = useState(false)
  const [savedAt, setSavedAt] = useState(null)
  const [failed, setFailed] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [busy, setBusy] = useState(false)
  const [group, setGroup] = useState(null)
  const authorName = location.state?.authorName
  const noticeRef = useRef(null)
  // failed: o rascunho que o servidor recusou; o automático só tenta de novo quando ele mudar.
  const refs = useRef({ draft: null, base: null, version: 0, inFlight: null, failed: null })
  refs.current.draft = draft
  refs.current.base = base
  refs.current.version = version

  // Plano chegou (só a primeira vez): monta o rascunho, recuperando o que ficou sem salvar nesta aba.
  const initFor = useRef(null)
  useEffect(() => {
    if (!p || initFor.current === p.id) return
    initFor.current = p.id
    const fresh = draftFrom(p)
    setBase(fresh)
    const kept = loadDraft(storage, p.id)
    if (kept && isDirty(kept.draft, fresh) && planRights(p, { id: s.user?.id, role: s.role }).edit) {
      setDraft(kept.draft)
      if (kept.version === p.version) {
        setVersion(p.version)
        setRestored(true)
      } else {
        setVersion(kept.version)
        setConflict({ latest: p, mine0: kept.base })
      }
    } else {
      setDraft(fresh)
      setVersion(p.version)
      if (kept) clearDraft(storage, p.id)
    }
  }, [p, s.user?.id, s.role])

  // Nome da turma e da disciplina; se a pessoa não vê a turma, fica sem.
  useEffect(() => {
    if (!p) return undefined
    const ctrl = new AbortController()
    schoolApi
      .getClassGroup(s.api, p.classGroupId, { signal: ctrl.signal })
      .then(setGroup)
      .catch(() => setGroup(null))
    return () => ctrl.abort()
  }, [p, s.api])

  // Há o que enviar? Linhas vazias não contam: o backend não as guarda.
  const pending = Boolean(draft && base && !readOnly && patchFor(cleaned(draft), base, version))

  // Rascunho guardado na aba a cada mudança, até o servidor confirmar.
  useEffect(() => {
    if (!p || !draft || readOnly) return
    if (pending || conflict) saveDraft(storage, p.id, version, draft, base)
    else clearDraft(storage, p.id)
  }, [p, draft, base, pending, conflict, version, readOnly])

  const save = useCallback(async () => {
    // Um salvamento por vez: o segundo espera o primeiro, para sair com a versão nova.
    while (refs.current.inFlight) await refs.current.inFlight
    const current = refs.current.draft
    const body = current && refs.current.base ? patchFor(cleaned(current), refs.current.base, refs.current.version) : null
    if (!body) return
    setSaving(true)
    const run = (async () => {
      try {
        const updated = await ai.updatePlan(s.api, id, body)
        refs.current.version = updated.version
        setVersion(updated.version)
        setBase(draftFrom(updated))
        setPlanData(updated)
        setSavedAt(new Date())
        setFailed(false)
        setRestored(false)
        setErrors(noErrors)
        setNotice((n) => (n?.kind === 'invalid' || n?.kind === 'save' ? null : n))
      } catch (err) {
        const d = describeError(err)
        setFailed(true)
        refs.current.failed = current
        if (d.kind === 'version') {
          try {
            setConflict({ latest: await ai.getPlan(s.api, id), mine0: refs.current.base })
          } catch {
            setNotice({ tone: d.tone, kind: 'save', title: d.title, message: d.message })
          }
        } else if (d.kind === 'invalid') {
          // Os caminhos do 422 contam as linhas enviadas: a tela fica com o corpo limpo.
          const next = cleaned(current)
          refs.current.failed = next
          setDraft((d) => (d === current ? next : d))
          const e = planErrors(err.details, reasonText)
          setErrors(e)
          setNotice({ tone: 'danger', kind: 'invalid', title: 'Não deu para salvar: confira os campos marcados.', tabs: tabsWithErrors(e.fields, e.skills) })
        } else {
          setNotice({ tone: d.tone, kind: 'save', title: `Não deu para salvar. ${d.title}`, message: d.message })
        }
      } finally {
        setSaving(false)
      }
    })()
    refs.current.inFlight = run
    try {
      await run
    } finally {
      refs.current.inFlight = null
    }
  }, [s.api, id, setPlanData])

  // Voltou a ficar igual ao que está salvo: o erro do último envio não vale mais.
  useEffect(() => {
    if (pending || saving || conflict) return
    setFailed(false)
    setErrors((e) => (Object.keys(e.fields).length || Object.keys(e.skills).length ? noErrors : e))
    setNotice((n) => (n?.kind === 'invalid' || n?.kind === 'save' ? null : n))
  }, [pending, saving, conflict])

  // Salvamento automático com debounce; pausa no conflito.
  useEffect(() => {
    if (!pending || conflict || draft === refs.current.failed) return undefined
    const t = setTimeout(() => void save(), AUTOSAVE_MS)
    return () => clearTimeout(t)
  }, [draft, pending, conflict, save])

  // Fechar a aba com mudança não salva pede confirmação do navegador.
  useEffect(() => {
    if (!pending && !saving) return undefined
    const warn = (e) => {
      e.preventDefault()
      e.returnValue = ''
    }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [pending, saving])

  // Conflito e erro que não é de campo levam o foco ao aviso (no topo).
  useEffect(() => {
    if (conflict || (notice && notice.tone !== 'success' && notice.kind !== 'invalid')) noticeRef.current?.focus()
  }, [notice, conflict])

  useEffect(() => {
    if (notice?.tone !== 'success') return undefined
    const t = setTimeout(() => setNotice((n) => (n === notice ? null : n)), 4000)
    return () => clearTimeout(t)
  }, [notice])

  if (plan.loading && !p) return <PanelState kind="loading" title="Carregando o plano" />
  if (plan.error) {
    const d = describeError(plan.error)
    return d.kind === 'notFound' ? (
      <PanelState kind="forbidden" title="Plano não encontrado" action={<Link to="/planos">Ver os planos</Link>}>
        Ele pode ter sido apagado ou não estar entre os que você vê.
      </PanelState>
    ) : (
      <PanelState kind="error" title="Não deu para abrir o plano." action={<Button onClick={plan.retry}>Tentar de novo</Button>}>
        {d.title}
      </PanelState>
    )
  }
  if (!draft) return <PanelState kind="loading" title="Carregando o plano" />

  const isAnnual = p.kind === 'ANNUAL'
  const subjectName = group?.subjects?.find((x) => x.subjectId === p.subjectId)?.name
  const changeContent = (fn) => setDraft((d) => ({ ...d, content: fn(d.content) }))
  const changeAnnual = (fn) => setDraft((d) => ({ ...d, annual: fn(d.annual) }))
  const errorTabs = tabsWithErrors(errors.fields, errors.skills)

  const copyMine = async () => {
    try {
      await navigator.clipboard.writeText(draftText(draft))
      setNotice({ tone: 'success', title: 'Texto do plano copiado.' })
    } catch {
      setNotice({ tone: 'warning', title: 'Não deu para copiar.', message: 'O texto continua na tela e guardado nesta aba.' })
    }
  }

  // Junta o meu texto à versão nova, por seção; o salvamento automático volta.
  const keepMine = () => {
    const latest = conflict.latest
    const theirs = draftFrom(latest)
    const merged = rebase(draft, conflict.mine0, theirs)
    plan.setData(latest)
    setVersion(latest.version)
    setBase(theirs)
    setDraft(merged.draft)
    setConflict(null)
    setFailed(false)
    setNotice({
      tone: merged.both.length ? 'warning' : 'info',
      title: 'Seu texto foi juntado à versão mais nova e vai ser salvo.',
      message: merged.both.length
        ? `As duas versões mexeram em: ${merged.both.join(', ')}. Ficou o seu texto nessas partes.`
        : 'As partes que você não mexeu ficaram como na versão nova.',
    })
  }

  // Fica com a versão nova e descarta o rascunho.
  const takeLatest = () => {
    const latest = conflict.latest
    const fresh = draftFrom(latest)
    clearDraft(storage, p.id)
    plan.setData(latest)
    setBase(fresh)
    setDraft(fresh)
    setVersion(latest.version)
    setConflict(null)
    setFailed(false)
    setErrors(noErrors)
    setNotice(null)
  }

  const remove = async () => {
    setBusy(true)
    try {
      await ai.deletePlan(s.api, p.id)
      clearDraft(storage, p.id)
      navigate('/planos', { state: { deleted: p.title } })
    } catch (err) {
      const d = describeError(err)
      setDeleting(false)
      setNotice({ tone: d.tone, title: d.title, message: d.message })
    } finally {
      setBusy(false)
    }
  }

  const menu = [{ label: 'Copiar o texto do plano', onSelect: copyMine }]
  if (!readOnly) menu.unshift({ label: 'Salvar agora', disabled: !pending || saving || Boolean(conflict), onSelect: () => void save() })
  if (rights.remove) menu.push({ label: 'Apagar plano', danger: true, onSelect: () => setDeleting(true) })

  const meta = [subjectName, group?.name, isAnnual ? 'Plano anual' : `${Number(draft.durationMinutes) || 0} min`].filter(Boolean).join(' · ')
  const saveText = saving
    ? 'Salvando…'
    : conflict
      ? 'Salvamento pausado'
      : failed
        ? 'Não salvo'
        : pending
          ? 'Alterações não salvas'
          : savedAt
            ? `Salvo às ${TIME.format(savedAt)}`
            : 'As mudanças são salvas automaticamente'
  const tabLabel = (t, i) => (
    <span className="plan-tab">
      {i + 1}. {t.label}
      {t.id === 'roteiro' && <Badge>{Number(draft.durationMinutes) || 0} min</Badge>}
      {errorTabs.includes(t.id) && (
        <span className="plan-tab__error" role="img" aria-label="tem campo com erro">
          !
        </span>
      )}
    </span>
  )

  return (
    <div className="plan">
      {/* Todos os avisos no topo da página, no fluxo (não cobrem o plano). */}
      <div className="plan__notices plan__notices--top" ref={noticeRef} tabIndex={-1}>
        {conflict && (
          <Banner tone="warning" title="Este plano mudou em outro lugar depois que você começou a editar.">
            O salvamento automático está pausado. Seu texto não foi perdido: está na tela e guardado nesta aba.
            <span className="plan__actions">
              <Button size="sm" onClick={copyMine}>
                Copiar meu texto
              </Button>
              <Button size="sm" variant="primary" onClick={keepMine}>
                Juntar meu texto à versão nova
              </Button>
              <Button size="sm" variant="ghost" onClick={takeLatest}>
                Ficar com a versão nova
              </Button>
            </span>
          </Banner>
        )}
        {notice && (
          <Banner
            tone={notice.tone}
            title={notice.title}
            action={
              <Button size="sm" variant="ghost" onClick={() => setNotice(null)}>
                Fechar
              </Button>
            }
          >
            {notice.message}
            {!isAnnual && notice.tabs?.length > 0 && (
              <span className="plan__actions">
                {notice.tabs.map((t) => (
                  <Button key={t} size="sm" onClick={() => setTab(t)}>
                    Ver {LESSON_TABS.find((x) => x.id === t)?.label}
                  </Button>
                ))}
              </span>
            )}
          </Banner>
        )}
        {restored && !conflict && <Banner tone="info" title="Recuperamos alterações desta aba que não tinham sido salvas. Elas vão ser salvas agora." />}
        {readOnly && (
          <Banner tone="info" title="Você está lendo este plano.">
            Só quem criou o plano pode alterá-lo.
          </Banner>
        )}
        {p.bnccRemoved?.length > 0 && (
          <Banner tone="warning" title="A IA tirou habilidades que não são desta série e disciplina.">
            {p.bnccRemoved.join(', ')}
          </Banner>
        )}
      </div>

      <nav aria-label="Caminho" className="plan__crumbs">
        <Link to="/planos">Planos de aula</Link> / <span className="plan__crumbs-here">{isAnnual ? 'Plano anual' : readOnly ? 'Ver plano' : 'Editar plano'}</span>
      </nav>

      <header className="plan__head">
        <div className="plan__head-main">
          {readOnly ? (
            <h1 className="plan__title">{draft.title}</h1>
          ) : (
            <>
              <label className="sr-only" htmlFor="plan-title">
                Título do plano
              </label>
              <input
                id="plan-title"
                className="plan__title-input"
                maxLength={LIMITS.title}
                value={draft.title}
                aria-invalid={errors.fields.title ? true : undefined}
                aria-describedby={errors.fields.title ? 'plan-title-error' : undefined}
                onChange={(e) => setDraft({ ...draft, title: e.target.value })}
              />
              {errors.fields.title && (
                <p className="field__error" id="plan-title-error">
                  {errors.fields.title}
                </p>
              )}
            </>
          )}
          <p className="plan__meta">
            {meta && <span>{meta}</span>}
            <Badge tone={originTone[p.origin]}>{originLabel[p.origin] ?? p.origin}</Badge>
            {readOnly && authorName && <span>por {authorName}</span>}
            {!readOnly && (
              <span role="status" className={conflict || failed ? 'plan__save plan__save--error' : 'plan__save'}>
                {saving && <Spinner size="sm" label="" />}
                {saveText}
              </span>
            )}
          </p>
        </div>
        <Menu label="Mais ações do plano" items={menu} />
      </header>

      <div className="plan__body">
        {isAnnual ? (
          <AnnualEditor
            annual={draft.annual}
            change={changeAnnual}
            readOnly={readOnly}
            fields={errors.fields}
            skillErrors={errors.skills}
            classGroupId={p.classGroupId}
            subjectId={p.subjectId}
          />
        ) : (
          <Tabs tabs={LESSON_TABS.map((t, i) => ({ id: t.id, label: tabLabel(t, i) }))} active={tab} onChange={setTab} label="Seções do plano">
            <div className="plan__panel">
              <LessonEditor
                tab={tab}
                draft={draft}
                change={changeContent}
                onDuration={(v) => setDraft((d) => ({ ...d, durationMinutes: v }))}
                durationError={errors.fields.durationMinutes}
                readOnly={readOnly}
                fields={errors.fields}
                skillErrors={errors.skills}
                classGroupId={p.classGroupId}
                subjectId={p.subjectId}
              />
            </div>
          </Tabs>
        )}
      </div>

      <Confirm
        open={deleting}
        title={`Apagar “${p.title}”?`}
        confirmLabel="Apagar plano"
        danger
        busy={busy}
        onCancel={() => setDeleting(false)}
        onConfirm={remove}
      >
        {rights.edit ? 'O plano some da lista e não volta.' : 'O plano é de outra pessoa da equipe. Ele some da lista dela e não volta.'}
        {p.origin !== 'MANUAL' && ' Os créditos gastos nele não voltam.'}
      </Confirm>
    </div>
  )
}
