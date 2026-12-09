import { bySubject, uniqueById } from '../lib/classSubjects.js'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Link, Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as materials from '../api/materials.js'
import { getHandoff, getPlan, listPlans } from '../api/lessonPlans.js'
import { listClasses } from '../api/classes.js'
import { GRADES, SUBJECTS } from '../components/GenerateExamForm.jsx'
import { IconChevronDown, IconDownload, IconShare, IconPresent, IconSparkles } from '../components/icons/Icons.jsx'
import SlidePresenter from '../components/SlidePresenter.jsx'
import SlidesEditor from '../components/SlidesEditor.jsx'
import { Banner, Menu, Spinner } from '../components/ui.jsx'
import { Button, Field, SectionCard, Tag, TitleField, TucoBox } from '../components/planEditor/PlanEditorParts.jsx'
import { planStatus } from '../lib/planStatus.js'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { THEMES, blankSlide, bodyToSlides, isEmptySlide } from '../lib/slides.js'
import { teacherOptions } from '../lib/teacherOptions.js'
import './ModulePages.css'
import './PlanEditorPage.css'
import './AssessmentEditorPage.css'
import './MaterialEditorPage.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'
import TargetStudents from '../components/TargetStudents.jsx'

const TYPE_LABEL = { slides: 'Slides', worksheet: 'Folha de atividades', other: 'Outro' }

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

  if (!isNew && loading) {
    return (
      <div className="pe ae">
        <p role="status" className="pe-loading">
          <Spinner /> Carregando o material…
        </p>
      </div>
    )
  }
  if (!isNew && (error || !form)) {
    return (
      <div className="pe ae">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir o material</h1>
          <p className="pe-fail__text">{error?.userMessage || 'Ele pode ter sido excluído ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to={href('/materiais')}>Voltar aos materiais</Link>
            <Button onClick={reload}>Tentar de novo</Button>
          </div>
        </div>
      </div>
    )
  }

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
  const set = (patch) => setForm((value) => ({ ...value, ...patch }))
  const className = (classList ?? []).find((c) => c.id === selectedClass)?.name
  const metaLine = [TYPE_LABEL[form.type], form.subject, className ? `Turma ${className}` : form.grade].filter(Boolean).join(' · ')
  const status = planStatus(form)
  const select = (props, children) => (
    <div className="pe-select-wrap">
      <select className="pe-select" {...props}>{children}</select>
      <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
    </div>
  )
  const downloads = [
    { label: 'Baixar PDF', onSelect: () => runOutput(materials.downloadPDF, 'PDF baixado.') },
    { label: 'Exportar HTML', onSelect: () => runOutput(materials.exportHTML, 'Material exportado.') },
  ]

  return (
    <div className="pe ae">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to={href('/materiais')}>Materiais</Link> /{' '}
        <span className="pe-crumbs__here">{isNew ? 'Novo material' : readOnly ? 'Ver material' : 'Editar material'}</span>
      </nav>

      <header className="pe-head">
        <div className="pe-head__main">
          <TitleField id="material-title" label="Título do material" value={form.title} readOnly={readOnly} onChange={(title) => set({ title })} />
          <div className="pe-head__meta">
            {metaLine && <span>{metaLine}</span>}
            {!isNew && <Tag tone={status.tone}>{status.label}</Tag>}
          </div>
        </div>
        <div className="pe-head__actions">
          {canPresent && (
            <Button variant="secondary" onClick={() => setPresenting(true)}>
              <IconPresent /> Apresentar
            </Button>
          )}
          {!readOnly && (
            <Button type="submit" form="material-form" variant={!isNew && form.status === 'draft' ? 'secondary' : 'primary'} disabled={busy || !form.title.trim()}>
              {busy ? <Spinner /> : null} {isNew ? 'Criar material' : 'Salvar'}
            </Button>
          )}
          {!readOnly && !isNew && form.status === 'draft' && (
            <Button disabled={busy || !form.title.trim()} onClick={publish}>
              <IconShare /> Publicar
            </Button>
          )}
          {readOnly && !isNew && (
            <Button disabled={busy} onClick={downloads[0].onSelect}>
              <IconDownload /> Baixar PDF
            </Button>
          )}
          {!isNew && <Menu label="Mais ações do material" items={readOnly ? downloads.slice(1) : downloads} />}
        </div>
      </header>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      <form id="material-form" className={`ae-workspace${isNew ? ' ae-workspace--new' : ''}`} onSubmit={save}>
        <aside className="ae-aside" aria-label="Dados do material">
          <SectionCard title="Dados do material">
            <div className="ae-fields">
              <Field label="Tipo" htmlFor="material-type">
                {select({ id: 'material-type', value: form.type, disabled: readOnly, onChange: (e) => set({ type: e.target.value }) },
                  Object.entries(TYPE_LABEL).map(([value, label]) => <option key={value} value={value}>{label}</option>))}
              </Field>
              <Field label="Disciplina" htmlFor="material-subject">
                {select({ id: 'material-subject', value: form.subject, disabled: readOnly || classesLoading, onChange: (e) => changeSubject(e.target.value) }, (
                  <>
                    {(!subjectScope.restricted || !form.subject) && <option value="">Selecione</option>}
                    {subjectOptions.map((subject) => <option key={subject} value={subject}>{subject}</option>)}
                  </>
                ))}
              </Field>
              {subjectScope.restricted || classesLoading ? (
                <Field
                  label="Turma"
                  htmlFor="material-class"
                  hint={form.class_ids.length > 1 ? `Este material está em ${form.class_ids.length} turmas. Escolher outra turma substitui todas.` : undefined}
                >
                  {select({ id: 'material-class', value: selectedClass, disabled: readOnly || classesLoading, onChange: (e) => changeClass(e.target.value) }, (
                    <>
                      {!selectedClass && <option value="">{classesLoading ? 'Carregando turmas…' : classOptions.length ? 'Selecione' : 'Nenhuma turma sua nesta disciplina'}</option>}
                      {classOptions.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                    </>
                  ))}
                </Field>
              ) : (
                <Field label="Série" htmlFor="material-grade" hint="Você ainda não tem turmas. Escolha a série.">
                  {select({ id: 'material-grade', value: form.grade, disabled: readOnly, onChange: (e) => set({ grade: e.target.value }) }, (
                    <>
                      <option value="">Selecione</option>
                      {gradeOptions.map((grade) => <option key={grade} value={grade}>{grade}</option>)}
                    </>
                  ))}
                </Field>
              )}
              {form.class_ids.length > 0 && (
                <div className="target-field">
                  <Field label="Quem recebe">
                    <TargetStudents label="o material" disabled={readOnly}
                      classes={uniqueById((classList ?? []).filter((item) => form.class_ids.includes(item.id)))}
                      value={form.student_ids ?? []}
                      onChange={(ids) => set({ student_ids: ids })} />
                  </Field>
                </div>
              )}
              <Field label="Plano de aula" htmlFor="material-plan" hint="O material aparece no plano escolhido. Um plano pode ter vários materiais.">
                {select({ id: 'material-plan', value: form.source_plan_id ?? '', disabled: readOnly || plansLoading, onChange: (e) => set({ source_plan_id: e.target.value }) }, (
                  <>
                    <option value="">{plansLoading ? 'Carregando planos…' : 'Nenhum'}</option>
                    {planOptions.map((plan) => (
                      <option key={plan.id} value={plan.id}>{plan.missing ? 'Plano removido ou sem acesso' : planLabel(plan)}</option>
                    ))}
                  </>
                ))}
              </Field>
            </div>
          </SectionCard>
        </aside>

        <div className="pe-canvas ae-canvas">
          {!readOnly && isNew && (
            <TucoBox title="Gerar com o Tuco">
              <p className="pe-tuco__text">
                Dê um título e escreva o roteiro abaixo. Eu monto {isSlides ? 'os slides' : 'o material'} seguindo o roteiro, e
                você edita tudo depois.
              </p>
              <div className="ml-generate">
                <AICost feature="material" />
                <Button disabled={busy || aiBlocked || !form.title.trim()} onClick={generate} title={!form.title.trim() ? 'Dê um título ao material primeiro.' : undefined}>
                  <IconSparkles /> Gerar com IA
                </Button>
              </div>
            </TucoBox>
          )}

          <SectionCard title="Roteiro">
            <Field label="Tópicos" htmlFor="material-outline" optional={!readOnly} hint={isSlides ? 'Um tópico por linha. A IA monta os slides seguindo este roteiro.' : 'Um tópico por linha.'}>
              <textarea id="material-outline" className="pe-textarea" rows="7" value={form.outline.join('\n')} onChange={(e) => set({ outline: e.target.value.split('\n') })} readOnly={readOnly} disabled={readOnly} />
            </Field>
          </SectionCard>

          {!isSlides && (
            <SectionCard title="Conteúdo">
              <textarea id="material-body" aria-label="Conteúdo do material" className="pe-textarea" rows="18" value={form.body} onChange={(e) => set({ body: e.target.value })} readOnly={readOnly} disabled={readOnly} />
            </SectionCard>
          )}

          {isSlides && (
            <SectionCard
              title="Slides"
              action={(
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
                    set({ theme: next.value })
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
                      onClick={() => set({ theme: item.value })}
                      disabled={readOnly}
                    >
                      <span className="theme-picker__swatch" aria-hidden="true"><span /></span>
                      {item.label}
                    </button>
                  ))}
                </div>
              )}
            >
              {legacySlides ? (
                <>
                  <div className="pe-notice">
                    <span className="pe-notice__text">
                      Este material foi criado antes dos slides e está só em texto. Converta para editar e apresentar como slides: cada bloco separado por linha em branco vira um slide.
                    </span>
                    {!readOnly && <Button variant="secondary" onClick={() => setSlides(bodyToSlides(form.body))}>Converter em slides</Button>}
                  </div>
                  <Field label="Conteúdo atual" htmlFor="material-body">
                    <textarea id="material-body" className="pe-textarea" rows="14" value={form.body} onChange={(e) => set({ body: e.target.value })} readOnly={readOnly} disabled={readOnly} />
                  </Field>
                </>
              ) : (
                <SlidesEditor slides={isNew && slides.length === 0 && !readOnly ? [blankSlide()] : slides} onChange={setSlides} deckTitle={form.title} theme={theme} readOnly={readOnly} />
              )}
            </SectionCard>
          )}
        </div>
      </form>
      {presenting && <SlidePresenter title={form.title} slides={slides} theme={theme} onClose={() => setPresenting(false)} />}
    </div>
  )
}
