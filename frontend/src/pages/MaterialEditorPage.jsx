import { bySubject, uniqueById } from '../lib/classSubjects.js'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as materials from '../api/materials.js'
import { getHandoff, getPlan, listPlans } from '../api/lessonPlans.js'
import { listClasses } from '../api/classes.js'
import { GRADES, SUBJECTS } from '../components/GenerateExamForm.jsx'
import { IconChevronLeft, IconDownload, IconShare, IconPresent, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import SlidePresenter from '../components/SlidePresenter.jsx'
import SlidesEditor from '../components/SlidesEditor.jsx'
import { Banner, Field, Spinner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { THEMES, blankSlide, bodyToSlides, isEmptySlide } from '../lib/slides.js'
import { teacherOptions } from '../lib/teacherOptions.js'
import './ModulePages.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'
import TargetStudents from '../components/TargetStudents.jsx'

const blank = { title: '', type: 'slides', subject: '', grade: '', class_ids: [], student_ids: [], outline: [], body: '', slides: [], theme: 'classico', source_plan_id: '' }

// Rótulo do plano de aula no seletor: título e, se houver, disciplina e série.
const planLabel = (plan) => {
  const detail = [plan.info?.subject, plan.info?.grade].filter(Boolean).join(', ')
  return detail ? `${plan.info?.title || 'Sem título'} (${detail})` : plan.info?.title || 'Sem título'
}

// Material já salvo pode ter disciplina ou série fora das turmas atuais do
// professor: o valor gravado continua na lista para não ser trocado sem querer.
const withCurrent = (options, value) => (value && !options.includes(value) ? [value, ...options] : options)

const same = (a, b) => String(a ?? '').trim() === String(b ?? '').trim()

// A série do material é a da turma escolhida.
// Trocar a turma zera os alunos escolhidos (F2-06): eram da turma anterior.
const pickClass = (item) => ({ class_ids: item ? [item.id] : [], student_ids: [], grade: item ? String(item.grade ?? '').trim() : '' })

export default function MaterialEditorPage() {
  const aiBlocked = useAIBlocked()
  const checkCredits = useCreditCheck()
  const { id } = useParams()
  const isNew = id === 'novo'
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const { readOnly, href } = useRole()
  // "+ Novo material" no plano de aula abre /materiais/novo?plano=<id>.
  const [form, setForm] = useState(isNew ? { ...blank, source_plan_id: params.get('plano') ?? '' } : null)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const [presenting, setPresenting] = useState(false)
  const { data, error, loading, reload } = useAsync(
    (signal) => isNew ? Promise.resolve(null) : materials.get(id, signal),
    { deps: [id], immediate: !isNew },
  )
  const { data: classes, loading: classesLoading } = useAsync((signal) => listClasses(signal))
  // Uma linha por disciplina do usuário na turma: a disciplina escolhida
  // casa com a turma mesmo quando ela tem outros professores.
  const classList = useMemo(() => (classes?.items ? bySubject(classes.items) : undefined), [classes])
  // Planos de aula para associar o material (os 100 mais recentes; o plano já
  // associado entra mesmo fora dessa lista).
  const { data: plansPage, loading: plansLoading } = useAsync((signal) => listPlans({ kind: 'aula', limit: 100 }, signal))
  const linkedPlanID = form?.source_plan_id ?? ''
  const [linkedPlan, setLinkedPlan] = useState(null)
  useEffect(() => {
    setLinkedPlan(null)
    if (!linkedPlanID || plansLoading || (plansPage?.items ?? []).some((p) => p.id === linkedPlanID)) return
    const ctrl = new AbortController()
    getPlan(linkedPlanID, ctrl.signal)
      .then(setLinkedPlan)
      .catch(() => setLinkedPlan({ id: linkedPlanID, missing: true }))
    return () => ctrl.abort()
  }, [linkedPlanID, plansLoading, plansPage])

  useEffect(() => {
    if (data) setForm(data)
  }, [data])

  // "Apresentar" na lista de materiais abre o editor com ?apresentar=1. O
  // parâmetro sai da URL para o voltar do navegador não reabrir a apresentação.
  useEffect(() => {
    if (!data || params.get('apresentar') !== '1') return
    setParams((current) => {
      const next = new URLSearchParams(current)
      next.delete('apresentar')
      return next
    }, { replace: true })
    if (data.type === 'slides' && (data.slides ?? []).some((slide) => !isEmptySlide(slide))) setPresenting(true)
  }, [data]) // eslint-disable-line react-hooks/exhaustive-deps

  // Disciplinas das turmas do professor. Sem turmas, nada é restringido e a
  // série volta a ser escolhida direto.
  const subjectScope = useMemo(() => teacherOptions(classList, 'subject', SUBJECTS), [classList])
  const classesOf = (subject) => (classList ?? []).filter((c) => same(c.subject, subject))

  // Material novo começa numa disciplina e numa turma do professor. Material
  // salvo não é alterado só por ter sido aberto.
  useEffect(() => {
    if (!isNew || classesLoading || !subjectScope.restricted) return
    setForm((current) => {
      if (!current) return current
      const subject = subjectScope.options.includes(current.subject) ? current.subject : subjectScope.options[0]
      const options = classesOf(subject)
      const kept = options.find((c) => c.id === current.class_ids[0])
      if (subject === current.subject && kept) return current
      return { ...current, subject, ...pickClass(kept ?? options[0]) }
    })
  }, [subjectScope, classesLoading, isNew]) // eslint-disable-line react-hooks/exhaustive-deps

  const changeSubject = (subject) => setForm((current) => ({
    ...current,
    subject,
    ...(subjectScope.restricted ? pickClass(classesOf(subject)[0]) : {}),
  }))

  const changeClass = (classID) => setForm((current) => ({
    ...current,
    ...pickClass((classList ?? []).find((c) => c.id === classID)),
  }))

  // O handoff roda uma vez por montagem da página. Em dev o StrictMode repete
  // o efeito: sem a trava, a 1ª execução criava o material e era descartada, e
  // a 2ª, sem o rascunho, mostrava erro (e podia gerar com IA de novo).
  const handoffStarted = useRef(false)
  const mounted = useRef(true)
  useEffect(() => {
    mounted.current = true
    return () => {
      mounted.current = false
    }
  }, [])

  useEffect(() => {
    if (!isNew) {
      handoffStarted.current = false
      return
    }
    if (params.get('handoff') !== '1' || readOnly || handoffStarted.current) return
    handoffStarted.current = true
    const key = 'didax.material.handoff'
    const load = async () => {
      let seed
      const raw = sessionStorage.getItem(key)
      if (raw) {
        try {
          seed = JSON.parse(raw)
        } catch {
          setFeedback({ tone: 'error', text: 'Não foi possível ler o conteúdo do plano.' })
          return
        }
      } else {
        try {
          const handoff = await getHandoff('slides')
          seed = { ...handoff.seed, type: 'slides' }
        } catch {
          setFeedback({
            tone: 'error',
            text: 'Não foi possível recuperar o conteúdo do plano. Volte ao plano e tente gerar novamente.',
          })
          return
        }
      }
      if (!mounted.current || !seed) return
      if (!seed.idempotency_key) seed.idempotency_key = crypto.randomUUID()
      const claim = JSON.stringify(seed)
      sessionStorage.removeItem(key)
      const payload = {
        source_plan_id: seed.source_plan_id,
        title: seed.title,
        type: seed.type || 'slides',
        subject: seed.subject,
        grade: seed.grade,
        class_ids: seed.class_ids ?? [],
        outline: seed.outline ?? [],
        body: seed.body || seed.syllabus || '',
        idempotency_key: seed.idempotency_key,
      }
      setBusy(true)
      if (payload.type === 'slides') setFeedback({ tone: 'info', text: 'Gerando os slides com IA a partir do plano. Isso leva alguns segundos.' })
      materials.fromHandoff(payload)
        .then((created) => {
          if (!mounted.current) return
          setFeedback(null)
          navigate(href(`/materiais/${created.id}`), { replace: true })
        })
        .catch((err) => {
          sessionStorage.setItem(key, claim)
          if (mounted.current) setFeedback({ tone: 'error', text: err.userMessage || err.message })
        })
        .finally(() => {
          if (mounted.current) setBusy(false)
        })
    }
    load()
  }, [href, isNew, navigate, params, readOnly])

  const payload = () => ({
    title: form.title,
    type: form.type,
    subject: form.subject,
    grade: form.grade,
    class_ids: form.class_ids,
    student_ids: form.student_ids ?? [],
    outline: form.outline,
    body: form.body,
    // Só material de slides tem slides; trocar o tipo os descarta.
    slides: form.type === 'slides' ? form.slides ?? [] : [],
    theme: form.theme || 'classico',
    source_plan_id: form.source_plan_id ?? '',
  })

  const save = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setBusy(true)
    try {
      if (isNew) {
        const created = await materials.create(payload())
        navigate(href(`/materiais/${created.id}`), { replace: true })
      } else {
        setForm(await materials.update(id, payload()))
        setFeedback({ tone: 'success', text: 'Material salvo.' })
      }
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const generate = async () => {
    // Ocupado já na conferência: um segundo clique não dispara outra geração.
    setBusy(true)
    // Sem crédito para a ação, não chama a IA.
    const short = await checkCredits([{ feature: 'material' }])
    if (short) {
      setFeedback({ tone: 'error', text: short })
      setBusy(false)
      return
    }
    try {
      const created = await materials.generate(payload())
      navigate(href(`/materiais/${created.id}`), { replace: true })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  // Publica o que está na tela: salva antes, para não publicar uma versão
  // anterior às edições ainda não salvas.
  const publish = async () => {
    setBusy(true)
    try {
      await materials.update(id, payload())
      const published = await materials.publish(id)
      setForm(published)
      setFeedback({
        tone: 'success',
        text: published.class_ids?.length
          ? 'Material publicado. Os alunos da turma já veem o material na área deles.'
          : 'Material publicado, mas sem turma: nenhum aluno vai ver. Escolha uma turma e salve.',
      })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const runOutput = async (action, successMessage) => {
    setBusy(true)
    try {
      await action(id)
      if (successMessage) setFeedback({ tone: 'success', text: successMessage })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  if (readOnly && isNew) {
    return <Navigate to={href('/materiais')} replace />
  }

  if (!isNew && loading) return <section className="card module-card"><PanelLoading rows={6} /></section>
  if (!isNew && (error || !form)) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>

  const subjectOptions = withCurrent(subjectScope.options, form.subject)
  const gradeOptions = withCurrent(GRADES, form.grade)
  // Turmas da disciplina escolhida, mais a já gravada no material.
  const classOptions = uniqueById((classList ?? []).filter(
    (item) => same(item.subject, form.subject) || item.id === form.class_ids[0],
  ))
  const selectedClass = form.class_ids[0] ?? ''
  const planOptions = [
    ...(linkedPlan ? [linkedPlan] : []),
    ...(plansPage?.items ?? []),
  ]

  const isSlides = form.type === 'slides'
  const slides = form.slides ?? []
  const canPresent = isSlides && slides.some((slide) => !isEmptySlide(slide))
  // Material de slides antigo: só texto, sem a lista de slides (MAT-S7).
  const legacySlides = isSlides && slides.length === 0 && Boolean(form.body?.trim())
  const setSlides = (next) => setForm((value) => ({ ...value, slides: next }))
  const theme = form.theme || 'classico'

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/materiais')} aria-label="Voltar"><IconChevronLeft /></Link>
          <div><h1 className="page-head__title">{isNew ? 'Novo material' : form.title}</h1><p className="page-head__subtitle">{isNew ? 'Crie manualmente ou gere o conteúdo com IA.' : <StatusBadge status={form.status} />}</p></div>
        </div>
        <div className="module-actions">
          {!readOnly && isNew && <AICost feature="material" />}
          {!readOnly && isNew && <button className="btn btn--ghost" type="button" disabled={busy || aiBlocked || !form.title.trim()} onClick={generate}><IconSparkles /> Gerar com IA</button>}
          {canPresent && <button className="btn btn--ghost" type="button" onClick={() => setPresenting(true)}><IconPresent /> Apresentar</button>}
          {!isNew && <button className="btn btn--ghost" type="button" disabled={busy} onClick={() => runOutput(materials.downloadPDF, 'PDF baixado.')}><IconDownload /> Baixar PDF</button>}
          {!isNew && <button className="btn btn--ghost" type="button" disabled={busy} onClick={() => runOutput(materials.exportHTML, 'Material exportado.')}><IconDownload /> Exportar HTML</button>}
          {!readOnly && !isNew && form.status === 'draft' && <button className="btn btn--ghost" type="button" disabled={busy || !form.title.trim()} onClick={publish}><IconShare /> Publicar</button>}
          {!readOnly && <button className="btn btn--primary" type="submit" form="material-form" disabled={busy || !form.title.trim()}>{busy ? <Spinner /> : null} Salvar</button>}
        </div>
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      <form id="material-form" className="module-form" onSubmit={save}>
        <section className="card module-card module-form module-form--columns">
          <Field label="Título" htmlFor="material-title"><input id="material-title" className="module-input" value={form.title} onChange={(e) => setForm((value) => ({ ...value, title: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Tipo" htmlFor="material-type"><select id="material-type" className="module-select" value={form.type} onChange={(e) => setForm((value) => ({ ...value, type: e.target.value }))} disabled={readOnly}><option value="slides">Slides</option><option value="worksheet">Folha de atividades</option><option value="other">Outro</option></select></Field>
          <Field label="Disciplina" htmlFor="material-subject">
            <select id="material-subject" className="module-select" value={form.subject} onChange={(e) => changeSubject(e.target.value)} disabled={readOnly || classesLoading}>
              {(!subjectScope.restricted || !form.subject) && <option value="">Selecione</option>}
              {subjectOptions.map((subject) => <option key={subject} value={subject}>{subject}</option>)}
            </select>
          </Field>
          {subjectScope.restricted || classesLoading ? (
            <Field
              label="Turma"
              htmlFor="material-class"
              hint={form.class_ids.length > 1 ? `Este material está em ${form.class_ids.length} turmas. Escolher outra turma substitui todas.` : undefined}
            >
              <select id="material-class" className="module-select" value={selectedClass} onChange={(e) => changeClass(e.target.value)} disabled={readOnly || classesLoading}>
                {!selectedClass && <option value="">{classesLoading ? 'Carregando turmas…' : classOptions.length ? 'Selecione' : 'Nenhuma turma sua nesta disciplina'}</option>}
                {classOptions.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
              </select>
            </Field>
          ) : (
            <Field label="Série" htmlFor="material-grade" hint="Você ainda não tem turmas. Escolha a série.">
              <select id="material-grade" className="module-select" value={form.grade} onChange={(e) => setForm((value) => ({ ...value, grade: e.target.value }))} disabled={readOnly}>
                <option value="">Selecione</option>
                {gradeOptions.map((grade) => <option key={grade} value={grade}>{grade}</option>)}
              </select>
            </Field>
          )}
          {form.class_ids.length > 0 && (
            <div className="target-field">
              <Field label="Quem recebe">
                <TargetStudents label="o material" disabled={readOnly}
                  classes={uniqueById((classList ?? []).filter((item) => form.class_ids.includes(item.id)))}
                  value={form.student_ids ?? []}
                  onChange={(ids) => setForm((value) => ({ ...value, student_ids: ids }))} />
              </Field>
            </div>
          )}
          <Field label="Plano de aula" htmlFor="material-plan" hint="O material aparece no plano escolhido. Um plano pode ter vários materiais.">
            <select id="material-plan" className="module-select" value={form.source_plan_id ?? ''} onChange={(e) => setForm((value) => ({ ...value, source_plan_id: e.target.value }))} disabled={readOnly || plansLoading}>
              <option value="">{plansLoading ? 'Carregando planos…' : 'Nenhum'}</option>
              {planOptions.map((plan) => (
                <option key={plan.id} value={plan.id}>{plan.missing ? 'Plano removido ou sem acesso' : planLabel(plan)}</option>
              ))}
            </select>
          </Field>
        </section>
        <section className="card module-card module-form">
          <Field label="Roteiro" hint={isSlides ? 'Um tópico por linha. A IA monta os slides seguindo este roteiro.' : 'Um tópico por linha'} htmlFor="material-outline"><textarea id="material-outline" className="module-textarea" rows="7" value={form.outline.join('\n')} onChange={(e) => setForm((value) => ({ ...value, outline: e.target.value.split('\n') }))} readOnly={readOnly} disabled={readOnly} /></Field>
          {!isSlides && <Field label="Conteúdo" htmlFor="material-body"><textarea id="material-body" className="module-textarea" rows="18" value={form.body} onChange={(e) => setForm((value) => ({ ...value, body: e.target.value }))} readOnly={readOnly} disabled={readOnly} /></Field>}
        </section>
        {isSlides && (
          <section className="card module-card module-form" aria-labelledby="material-slides-title">
            <div className="slides-head">
              <h2 id="material-slides-title" className="module-section-title">Slides</h2>
              <div
                className="theme-picker"
                role="radiogroup"
                aria-label="Tema da apresentação"
                onKeyDown={(e) => {
                  const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key]
                  if (!step || readOnly) return
                  e.preventDefault()
                  const current = THEMES.findIndex((item) => item.value === theme)
                  const next = THEMES[(current + step + THEMES.length) % THEMES.length]
                  setForm((value) => ({ ...value, theme: next.value }))
                  e.currentTarget.querySelector(`[data-theme-value="${next.value}"]`)?.focus()
                }}
              >
                <span className="theme-picker__label" aria-hidden="true">Tema</span>
                {THEMES.map((item) => (
                  <button
                    key={item.value}
                    type="button"
                    role="radio"
                    aria-checked={theme === item.value}
                    tabIndex={theme === item.value ? 0 : -1}
                    data-theme-value={item.value}
                    className={`theme-picker__option slide-theme--${item.value}`}
                    onClick={() => setForm((value) => ({ ...value, theme: item.value }))}
                    disabled={readOnly}
                  >
                    <span className="theme-picker__swatch" aria-hidden="true"><span /></span>
                    {item.label}
                  </button>
                ))}
              </div>
            </div>
            {legacySlides ? (
              <>
                <Banner tone="info">Este material foi criado antes dos slides e está só em texto. Converta para editar e apresentar como slides: cada bloco separado por linha em branco vira um slide.</Banner>
                {!readOnly && <button className="btn btn--primary" type="button" style={{ justifySelf: 'start' }} onClick={() => setSlides(bodyToSlides(form.body))}>Converter em slides</button>}
                <Field label="Conteúdo atual" htmlFor="material-body"><textarea id="material-body" className="module-textarea" rows="14" value={form.body} onChange={(e) => setForm((value) => ({ ...value, body: e.target.value }))} readOnly={readOnly} disabled={readOnly} /></Field>
              </>
            ) : (
              <SlidesEditor slides={isNew && slides.length === 0 && !readOnly ? [blankSlide()] : slides} onChange={setSlides} deckTitle={form.title} theme={theme} readOnly={readOnly} />
            )}
          </section>
        )}
      </form>
      {presenting && <SlidePresenter title={form.title} slides={slides} theme={theme} onClose={() => setPresenting(false)} />}
    </div>
  )
}
