import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { request } from '../api/client.js'
import SlidePresenter from '../components/SlidePresenter.jsx'
import SlidesEditor from '../components/SlidesEditor.jsx'
import SlideView from '../components/SlideView.jsx'
import { IconChevronDown, IconChevronLeft, IconPresent, IconShare, IconSparkles } from '../components/icons/Icons.jsx'
import { Button, Field, SectionCard, Tag, TitleField, TucoBox } from '../components/planEditor/PlanEditorParts.jsx'
import { Banner, Empty, Menu, Spinner } from '../components/ui.jsx'
import { canManageMaterials, canOpenMaterials, materialStatusLabel, materialTypeLabel } from '../lib/materials.js'
import { THEMES, blankSlide, bodyToSlides, isEmptySlide } from '../lib/slides.js'

const TYPE_LABEL = { slides: 'Slides', worksheet: 'Folha de atividades', other: 'Outro' }

const blank = {
  title: '',
  type: 'slides',
  subject: 'Matemática',
  grade: '5º ano',
  class_ids: [],
  source_plan_id: '',
  outline: [],
  body: '',
  slides: [],
  theme: 'classico',
  status: 'draft',
}

export default function MaterialEditorPage({ role, support }) {
  const { id } = useParams()
  const isNew = !id || id === 'novo'
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const manage = canManageMaterials(role, support)
  const open = canOpenMaterials(role, support)
  const student = role === 'aluno' && !support
  const [form, setForm] = useState(isNew ? { ...blank, source_plan_id: params.get('plano') ?? '' } : null)
  const [classes, setClasses] = useState([])
  const [plans, setPlans] = useState([])
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [loading, setLoading] = useState(!isNew)
  const [busy, setBusy] = useState(false)
  const [presenting, setPresenting] = useState(false)

  useEffect(() => {
    if (!open) {
      setLoading(false)
      return undefined
    }
    let cancelled = false
    async function boot() {
      setLoading(!isNew)
      try {
        if (manage) {
          const [classData, planData] = await Promise.all([request('/v1/classes'), request('/v1/lesson-plans')])
          if (!cancelled) {
            setClasses(classData.items ?? [])
            setPlans(planData.items ?? [])
            if (isNew && (classData.items ?? [])[0]) {
              setForm((current) => ({
                ...current,
                class_ids: current.class_ids.length ? current.class_ids : [classData.items[0].id],
                grade: current.grade || classData.items[0].grade || current.grade,
              }))
            }
          }
        }
        if (!isNew) {
          const data = await request(`/v1/materials/${id}`)
          if (!cancelled) {
            setForm({
              ...blank,
              ...data,
              outline: data.outline ?? [],
              slides: (data.slides ?? []).length ? data.slides : (data.type === 'slides' ? [blankSlide()] : []),
              class_ids: data.class_ids ?? [],
              theme: data.theme || 'classico',
            })
            setError('')
          }
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    boot()
    return () => { cancelled = true }
  }, [id, isNew, manage, open])

  useEffect(() => {
    if (!form || params.get('apresentar') !== '1') return
    setParams((current) => {
      const next = new URLSearchParams(current)
      next.delete('apresentar')
      return next
    }, { replace: true })
    if (form.type === 'slides' && (form.slides ?? []).some((slide) => !isEmptySlide(slide))) {
      setPresenting(true)
    }
  }, [form, params, setParams])

  const set = (patch) => setForm((current) => ({ ...current, ...patch }))
  const payload = () => ({
    title: form.title,
    type: form.type,
    subject: form.subject,
    grade: form.grade,
    class_ids: form.class_ids,
    source_plan_id: form.source_plan_id,
    outline: (form.outline ?? []).map((line) => String(line).trim()).filter(Boolean),
    body: form.body,
    theme: form.theme || 'classico',
    slides: form.type === 'slides' ? (form.slides ?? []) : [],
  })

  async function save(event) {
    event?.preventDefault()
    if (!manage) return
    setBusy(true)
    try {
      if (isNew) {
        const created = await request('/v1/materials', { method: 'POST', body: payload() })
        navigate(`/materiais/${created.id}`, { replace: true })
      } else {
        const updated = await request(`/v1/materials/${id}`, { method: 'PATCH', body: payload() })
        setForm((current) => ({ ...current, ...updated, slides: updated.slides ?? current.slides, theme: updated.theme || current.theme }))
        setNotice('Material salvo.')
        setError('')
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function generate() {
    setBusy(true)
    try {
      const created = await request('/v1/materials/generate', { method: 'POST', body: payload() })
      navigate(`/materiais/${created.id}`, { replace: true })
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function fromPlan() {
    if (!form.source_plan_id) return
    setBusy(true)
    try {
      const created = await request('/v1/materials/from-plan', {
        method: 'POST',
        body: { plan_id: form.source_plan_id, class_ids: form.class_ids, type: form.type === 'other' ? 'slides' : form.type },
      })
      navigate(`/materiais/${created.id}`, { replace: true })
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function publish() {
    setBusy(true)
    try {
      await request(`/v1/materials/${id}`, { method: 'PATCH', body: payload() })
      const published = await request(`/v1/materials/${id}/publish`, { method: 'POST', body: {} })
      setForm((current) => ({ ...current, ...published }))
      setNotice(published.class_ids?.length
        ? 'Material publicado. Os alunos da turma já veem o material na área deles.'
        : 'Material publicado, mas sem turma: nenhum aluno vai ver. Escolha uma turma e salve.')
      setError('')
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function exportHTML() {
    try {
      const data = await request(`/v1/materials/${id}/export`)
      const blob = new Blob([data.html ?? ''], { type: 'text/html;charset=utf-8' })
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `${data.title || 'material'}.html`
      link.click()
      URL.revokeObjectURL(url)
      setNotice('Material exportado.')
    } catch (err) {
      setError(err.message)
    }
  }

  if (!open) return <Empty title="Sem permissão" text="Este material não está disponível para o seu papel." />
  if (isNew && !manage) return <Empty title="Sem permissão" text="Só professor e coordenação criam material." />
  if (loading) {
    return (
      <div className="pe ae">
        <p role="status" className="pe-loading"><Spinner /> Carregando o material…</p>
      </div>
    )
  }
  if (!form) {
    return (
      <div className="pe ae">
        <div className="pe-fail">
          <h1 className="pe-fail__title">Não foi possível abrir o material</h1>
          <p className="pe-fail__text">{error || 'Ele pode ter sido excluído ou o link está incompleto.'}</p>
          <div className="pe-head__actions">
            <Link className="pe-btn pe-btn--secondary" to="/materiais">Voltar aos materiais</Link>
          </div>
        </div>
      </div>
    )
  }

  const slides = form.slides ?? []
  const isSlides = form.type === 'slides'
  const canPresent = isSlides && slides.some((slide) => !isEmptySlide(slide))
  const classLabel = classes.find((item) => item.id === form.class_ids[0])?.name
  const metaLine = [materialTypeLabel(form.type), form.subject, classLabel ? `Turma ${classLabel}` : form.grade].filter(Boolean).join(' · ')
  const theme = form.theme || 'classico'
  const readOnly = !manage
  const legacySlides = isSlides && slides.length === 0 && Boolean(form.body?.trim())
  const select = (props, children) => (
    <div className="pe-select-wrap">
      <select className="pe-select" {...props}>{children}</select>
      <IconChevronDown className="pe-select-wrap__icon" aria-hidden="true" />
    </div>
  )

  if (student) {
    const visible = slides.filter((slide) => !isEmptySlide(slide))
    return (
      <div className="module-page">
        <header className="page-head">
          <div className="module-actions">
            <Link className="class-detail__back" to="/" aria-label="Voltar"><IconChevronLeft /></Link>
            <div>
              <h1 className="page-head__title">{form.title}</h1>
              <p className="page-head__subtitle">{[form.subject, form.grade].filter(Boolean).join(' · ')}</p>
            </div>
          </div>
          {visible.length > 0 ? (
            <button className="btn btn--primary" type="button" onClick={() => setPresenting(true)}>
              <IconPresent /> Ver em tela cheia
            </button>
          ) : null}
        </header>
        {visible.length > 0 ? (
          <ol className={`student-deck slide-theme--${theme}`} aria-label="Slides">
            {visible.map((slide, index) => (
              <li key={`${slide.title}-${index}`} className="student-deck__item">
                <SlideView slide={slide} deckTitle={form.title} index={index} total={visible.length} />
              </li>
            ))}
          </ol>
        ) : (
          <section className="card module-card">
            <div className="student-material__body">{form.body || 'Este material ainda não tem conteúdo.'}</div>
          </section>
        )}
        {presenting ? <SlidePresenter title={form.title} slides={visible} theme={theme} onClose={() => setPresenting(false)} /> : null}
      </div>
    )
  }

  return (
    <div className="pe ae">
      <nav aria-label="Caminho" className="pe-crumbs">
        <Link to="/materiais">Materiais</Link> /{' '}
        <span className="pe-crumbs__here">{isNew ? 'Novo material' : manage ? 'Editar material' : 'Ver material'}</span>
      </nav>
      <header className="pe-head">
        <div className="pe-head__main">
          <TitleField id="material-title" label="Título do material" value={form.title} readOnly={readOnly} onChange={(title) => set({ title })} />
          <div className="pe-head__meta">
            {metaLine ? <span>{metaLine}</span> : null}
            {!isNew ? <Tag tone={form.status === 'published' ? 'positive' : 'warning'}>{materialStatusLabel(form.status)}</Tag> : null}
          </div>
        </div>
        <div className="pe-head__actions">
          {canPresent ? (
            <Button variant="secondary" onClick={() => setPresenting(true)}>
              <IconPresent /> Apresentar
            </Button>
          ) : null}
          {manage ? (
            <Button type="submit" form="material-form" variant={!isNew && form.status === 'draft' ? 'secondary' : 'primary'} disabled={busy || !form.title.trim()}>
              {busy ? <Spinner /> : null} {isNew ? 'Criar material' : 'Salvar'}
            </Button>
          ) : null}
          {manage && !isNew && form.status === 'draft' ? (
            <Button disabled={busy || !form.title.trim()} onClick={publish}>
              <IconShare /> Publicar
            </Button>
          ) : null}
          {!isNew ? (
            <Menu label="Mais ações do material" items={[{ label: 'Exportar HTML', onSelect: exportHTML }]} />
          ) : null}
        </div>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner>{notice}</Banner> : null}

      <form id="material-form" className={`ae-workspace${isNew ? ' ae-workspace--new' : ''}`} onSubmit={save}>
        <aside className="ae-aside" aria-label="Dados do material">
          <SectionCard title="Dados do material">
            <div className="ae-fields">
              <Field label="Tipo" htmlFor="material-type">
                {select({ id: 'material-type', value: form.type, disabled: readOnly, onChange: (e) => set({ type: e.target.value }) },
                  Object.entries(TYPE_LABEL).map(([value, label]) => <option key={value} value={value}>{label}</option>))}
              </Field>
              <Field label="Disciplina" htmlFor="material-subject">
                {select({ id: 'material-subject', value: form.subject, disabled: readOnly, onChange: (e) => set({ subject: e.target.value }) }, (
                  <>
                    <option value="">Selecione</option>
                    {['Matemática', 'Português', 'História', 'Ciências', 'Geografia', 'Inglês', 'Arte'].map((subject) => (
                      <option key={subject} value={subject}>{subject}</option>
                    ))}
                    {form.subject && !['Matemática', 'Português', 'História', 'Ciências', 'Geografia', 'Inglês', 'Arte'].includes(form.subject) ? (
                      <option value={form.subject}>{form.subject}</option>
                    ) : null}
                  </>
                ))}
              </Field>
              <Field label="Turma" htmlFor="material-class">
                {select({
                  id: 'material-class',
                  value: form.class_ids[0] ?? '',
                  disabled: readOnly,
                  onChange: (e) => {
                    const chosen = classes.find((item) => item.id === e.target.value)
                    set({ class_ids: e.target.value ? [e.target.value] : [], grade: chosen?.grade || form.grade })
                  },
                }, (
                  <>
                    <option value="">Sem turma</option>
                    {classes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                  </>
                ))}
              </Field>
              <Field label="Plano de aula" htmlFor="material-plan" hint="O material aparece no plano escolhido. Um plano pode ter vários materiais.">
                {select({ id: 'material-plan', value: form.source_plan_id ?? '', disabled: readOnly, onChange: (e) => set({ source_plan_id: e.target.value }) }, (
                  <>
                    <option value="">Nenhum</option>
                    {plans.map((item) => <option key={item.id} value={item.id}>{item.title ?? item.id}</option>)}
                  </>
                ))}
              </Field>
              {manage && isNew && form.source_plan_id ? (
                <Button variant="secondary" disabled={busy} onClick={fromPlan}>Criar a partir do plano</Button>
              ) : null}
            </div>
          </SectionCard>
        </aside>

        <div className="pe-canvas ae-canvas">
          {manage && isNew ? (
            <TucoBox title="Gerar com o Tuco">
              <p className="pe-tuco__text">
                Dê um título e escreva o roteiro abaixo. Eu monto {isSlides ? 'os slides' : 'o material'} seguindo o roteiro, e você edita tudo depois.
              </p>
              <div className="ml-generate">
                <Button disabled={busy || !form.title.trim()} onClick={generate} title={!form.title.trim() ? 'Dê um título ao material primeiro.' : undefined}>
                  <IconSparkles /> Gerar com IA
                </Button>
              </div>
            </TucoBox>
          ) : null}

          <SectionCard title="Roteiro">
            <Field label="Tópicos" htmlFor="material-outline" optional={!readOnly} hint={isSlides ? 'Um tópico por linha. A IA monta os slides seguindo este roteiro.' : 'Um tópico por linha.'}>
              <textarea
                id="material-outline"
                className="pe-textarea"
                rows="7"
                value={(form.outline ?? []).join('\n')}
                readOnly={readOnly}
                disabled={readOnly}
                onChange={(e) => set({ outline: e.target.value.split('\n') })}
              />
            </Field>
          </SectionCard>

          {!isSlides ? (
            <SectionCard title="Conteúdo">
              <textarea id="material-body" aria-label="Conteúdo do material" className="pe-textarea" rows="18" value={form.body} readOnly={readOnly} disabled={readOnly} onChange={(e) => set({ body: e.target.value })} />
            </SectionCard>
          ) : (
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
                    {!readOnly ? <Button variant="secondary" onClick={() => set({ slides: bodyToSlides(form.body) })}>Converter em slides</Button> : null}
                  </div>
                  <Field label="Conteúdo atual" htmlFor="material-body">
                    <textarea id="material-body" className="pe-textarea" rows="14" value={form.body} onChange={(e) => set({ body: e.target.value })} readOnly={readOnly} disabled={readOnly} />
                  </Field>
                </>
              ) : (
                <SlidesEditor
                  slides={isNew && slides.length === 0 && !readOnly ? [blankSlide()] : slides}
                  onChange={(next) => set({ slides: next })}
                  deckTitle={form.title}
                  theme={theme}
                  readOnly={readOnly}
                />
              )}
            </SectionCard>
          )}
        </div>
      </form>
      {presenting ? <SlidePresenter title={form.title} slides={slides} theme={theme} onClose={() => setPresenting(false)} /> : null}
    </div>
  )
}
