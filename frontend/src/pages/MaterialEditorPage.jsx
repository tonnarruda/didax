import { useEffect, useState } from 'react'
import { Link, Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as materials from '../api/materials.js'
import { getHandoff } from '../api/lessonPlans.js'
import { listClasses } from '../api/classes.js'
import { IconChevronLeft, IconDownload, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Spinner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'

const blank = { title: '', type: 'slides', subject: '', grade: '', class_ids: [], outline: [], body: '' }

export default function MaterialEditorPage() {
  const { id } = useParams()
  const isNew = id === 'novo'
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const { readOnly, href } = useRole()
  const [form, setForm] = useState(isNew ? blank : null)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => isNew ? Promise.resolve(null) : materials.get(id, signal),
    { deps: [id], immediate: !isNew },
  )
  const { data: classes } = useAsync((signal) => listClasses(signal))

  useEffect(() => {
    if (data) setForm(data)
  }, [data])

  useEffect(() => {
    if (!isNew || params.get('handoff') !== '1' || readOnly) return
    const key = 'didax.material.handoff'
    let cancelled = false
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
      if (cancelled || !seed) return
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
      materials.fromHandoff(payload)
        .then((created) => {
          if (!cancelled) navigate(href(`/materiais/${created.id}`), { replace: true })
        })
        .catch((err) => {
          sessionStorage.setItem(key, claim)
          if (!cancelled) setFeedback({ tone: 'error', text: err.userMessage || err.message })
        })
        .finally(() => {
          if (!cancelled) setBusy(false)
        })
    }
    load()
    return () => {
      cancelled = true
    }
  }, [href, isNew, navigate, params, readOnly])

  const payload = () => ({
    title: form.title,
    type: form.type,
    subject: form.subject,
    grade: form.grade,
    class_ids: form.class_ids,
    outline: form.outline,
    body: form.body,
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
    setBusy(true)
    try {
      const created = await materials.generate(payload())
      navigate(href(`/materiais/${created.id}`), { replace: true })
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

  const toggleClass = (classID) => setForm((current) => ({
    ...current,
    class_ids: current.class_ids.includes(classID)
      ? current.class_ids.filter((value) => value !== classID)
      : [...current.class_ids, classID],
  }))

  if (readOnly && isNew) {
    return <Navigate to={href('/materiais')} replace />
  }

  if (!isNew && loading) return <section className="card module-card"><PanelLoading rows={6} /></section>
  if (!isNew && (error || !form)) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/materiais')} aria-label="Voltar"><IconChevronLeft /></Link>
          <div><h1 className="page-head__title">{isNew ? 'Novo material' : form.title}</h1><p className="page-head__subtitle">{isNew ? 'Crie manualmente ou gere o conteúdo com IA.' : <StatusBadge status={form.status} />}</p></div>
        </div>
        <div className="module-actions">
          {!readOnly && isNew && <button className="btn btn--ghost" type="button" disabled={busy || !form.title.trim()} onClick={generate}><IconSparkles /> Gerar com IA</button>}
          {!isNew && <button className="btn btn--ghost" type="button" disabled={busy} onClick={() => runOutput(materials.print)}><IconDownload /> Imprimir</button>}
          {!isNew && <button className="btn btn--ghost" type="button" disabled={busy} onClick={() => runOutput(materials.exportHTML, 'Material exportado.')}><IconDownload /> Exportar HTML</button>}
          {!readOnly && <button className="btn btn--primary" type="submit" form="material-form" disabled={busy || !form.title.trim()}>{busy ? <Spinner /> : null} Salvar</button>}
        </div>
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      <form id="material-form" className="module-form" onSubmit={save}>
        <section className="card module-card module-form module-form--columns">
          <Field label="Título" htmlFor="material-title"><input id="material-title" className="module-input" value={form.title} onChange={(e) => setForm((value) => ({ ...value, title: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Tipo" htmlFor="material-type"><select id="material-type" className="module-select" value={form.type} onChange={(e) => setForm((value) => ({ ...value, type: e.target.value }))} disabled={readOnly}><option value="slides">Slides</option><option value="worksheet">Folha de atividades</option><option value="other">Outro</option></select></Field>
          <Field label="Disciplina" htmlFor="material-subject"><input id="material-subject" className="module-input" value={form.subject} onChange={(e) => setForm((value) => ({ ...value, subject: e.target.value }))} readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Série" htmlFor="material-grade"><input id="material-grade" className="module-input" value={form.grade} onChange={(e) => setForm((value) => ({ ...value, grade: e.target.value }))} readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Turmas"><div className="module-actions">{(classes?.items ?? []).map((item) => <label className="module-check" key={item.id}><input type="checkbox" checked={form.class_ids.includes(item.id)} onChange={() => toggleClass(item.id)} disabled={readOnly} />{item.name}</label>)}</div></Field>
        </section>
        <section className="card module-card module-form">
          <Field label="Roteiro" hint="Um tópico por linha" htmlFor="material-outline"><textarea id="material-outline" className="module-textarea" rows="7" value={form.outline.join('\n')} onChange={(e) => setForm((value) => ({ ...value, outline: e.target.value.split('\n') }))} readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Conteúdo" htmlFor="material-body"><textarea id="material-body" className="module-textarea" rows="18" value={form.body} onChange={(e) => setForm((value) => ({ ...value, body: e.target.value }))} readOnly={readOnly} disabled={readOnly} /></Field>
        </section>
      </form>
    </div>
  )
}
