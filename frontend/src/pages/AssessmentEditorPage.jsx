import { useEffect, useState } from 'react'
import { Link, Navigate, useNavigate, useParams, useSearchParams } from 'react-router-dom'

import * as assessments from '../api/assessments.js'
import { getHandoff } from '../api/lessonPlans.js'
import { listClasses } from '../api/classes.js'
import { getTerm } from '../api/terms.js'
import GenerateExamForm, {
  blankGenerateForm,
  canSubmitGenerate,
  GenerateSubmitLabel,
  toGeneratePayload,
} from '../components/GenerateExamForm.jsx'
import QuestionBankPicker, { bankQuestionToItem } from '../components/QuestionBankPicker.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import { IconChevronLeft, IconDownload, IconPlus, IconQuestionBank, IconSparkles, IconTrash } from '../components/icons/Icons.jsx'
import ExportExamModal from '../components/ExportExamModal.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner, StatusBadge } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { assessmentKinds, countsByDefault, countsForGrade } from '../lib/format.js'
import './ModulePages.css'
import { useAIBlocked } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'

// counts_override: null segue o padrão do tipo; true/false é a escolha do professor.
const blank = { title: '', subject: '', grade: '', class_ids: [], status: 'draft', items: [], rubric: '', kind: 'prova', counts_override: null, period_id: '' }

/** Resposta da API → estado do formulário. */
function fromApi(value) {
  return {
    ...value,
    kind: value.kind || 'prova',
    counts_override: value.counts_for_grade_default === false ? Boolean(value.counts_for_grade) : null,
  }
}
const blankItem = {
  prompt: '', type: 'open', choices: [], answer: '', points: 1, question_id: '',
  difficulty: 'medium', skill_codes: [],
}

export default function AssessmentEditorPage() {
  const { id } = useParams()
  const isNew = id === 'novo'
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const { readOnly, href } = useRole()
  const [form, setForm] = useState(isNew ? blank : null)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  // ?gerar=1: a entrada foi "Gerar com IA" (lista ou Home), então o gerador já abre.
  const [generating, setGenerating] = useState(() => isNew && params.get('gerar') === '1')
  const [generateForm, setGenerateForm] = useState(() => blankGenerateForm())
  const [editingIndex, setEditingIndex] = useState(null)
  const [exportOpen, setExportOpen] = useState(false)
  const [pickingFromBank, setPickingFromBank] = useState(false)
  const { data, error, loading, reload } = useAsync(
    (signal) => isNew ? Promise.resolve(null) : assessments.get(id, signal),
    { deps: [id], immediate: !isNew },
  )
  const { data: classes, loading: classesLoading } = useAsync((signal) => listClasses(signal))
  const { data: term } = useAsync((signal) => getTerm(undefined, signal))

  useEffect(() => {
    if (data) setForm(fromApi(data))
  }, [data])

  useEffect(() => {
    if (!isNew || params.get('handoff') !== '1' || readOnly) return
    const key = 'didax.assessment.handoff'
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
          const handoff = await getHandoff('avaliacoes')
          seed = { ...handoff.seed }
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
        subject: seed.subject,
        grade: seed.grade,
        objectives: seed.objectives ?? [],
        skills: (seed.skills ?? []).map((item) => (typeof item === 'string' ? item : item.code)).filter(Boolean),
        outline: seed.outline ?? [],
        idempotency_key: seed.idempotency_key,
      }
      setBusy(true)
      assessments.fromHandoff(payload)
        .then((created) => {
          if (!cancelled) navigate(href(`/avaliacoes/${created.id}`), { replace: true })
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

  const save = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setBusy(true)
    try {
      const payload = {
        title: form.title, subject: form.subject, grade: form.grade,
        class_ids: form.class_ids, rubric: form.rubric,
        kind: form.kind, counts_for_grade: form.counts_override,
        // Vazio na criação: o servidor usa o período de hoje.
        ...(form.period_id ? { period_id: form.period_id } : {}),
        items: form.items.map((item) => ({ ...item, points: Number(item.points) })),
      }
      if (isNew) {
        const created = await assessments.create(payload)
        navigate(href(`/avaliacoes/${created.id}`), { replace: true })
      } else {
        setForm(fromApi(await assessments.update(id, payload)))
        setFeedback({ tone: 'success', text: 'Avaliação salva.' })
      }
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const publish = async () => {
    setBusy(true)
    try {
      setForm(fromApi(await assessments.publish(id)))
      setFeedback({ tone: 'success', text: 'Avaliação publicada.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const runGenerate = async (event) => {
    event.preventDefault()
    setBusy(true)
    try {
      const created = await assessments.generate(toGeneratePayload(generateForm))
      navigate(href(`/avaliacoes/${created.id}`), { replace: true })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const runExportDocx = async (options) => {
    setBusy(true)
    try {
      await assessments.exportAssessment(id, 'docx', options)
      setFeedback({ tone: 'success', text: 'Prova baixada em DOCX.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const runExportPdf = async (options) => {
    setBusy(true)
    try {
      await assessments.printAssessmentPDF(id, options)
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const updateItem = (index, patch) => setForm((current) => ({
    ...current,
    items: current.items.map((item, itemIndex) => itemIndex === index ? { ...item, ...patch } : item),
  }))
  const removeItem = (index) => setForm((current) => ({ ...current, items: current.items.filter((_, itemIndex) => itemIndex !== index) }))
  const toggleClass = (classID) => setForm((current) => ({
    ...current,
    class_ids: current.class_ids.includes(classID)
      ? current.class_ids.filter((value) => value !== classID)
      : [...current.class_ids, classID],
  }))

  if (readOnly && isNew) {
    return <Navigate to={href('/avaliacoes')} replace />
  }

  if (!isNew && loading) return <section className="card module-card"><PanelLoading rows={6} /></section>
  if (!isNew && (error || !form)) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>

  return (
    <div className="module-page">
      <header className="page-head">
        <div className="module-actions">
          <Link className="class-detail__back" to={href('/avaliacoes')} aria-label="Voltar"><IconChevronLeft /></Link>
          <div>
            <h1 className="page-head__title">{isNew ? 'Nova avaliação' : form.title}</h1>
            <p className="page-head__subtitle">{isNew ? 'Monte uma avaliação manualmente ou gere com IA.' : <StatusBadge status={form.status} />}</p>
          </div>
        </div>
        {!readOnly && (
          <div className="module-actions">
            {isNew && <button className="btn btn--ghost" type="button" onClick={() => setGenerating(true)}><IconSparkles /> Gerar com IA</button>}
            {!isNew && form.items.length > 0 && (
              <button className="btn btn--ghost" type="button" onClick={() => setExportOpen(true)}>
                <IconDownload /> Baixar
              </button>
            )}
            {!isNew && form.status === 'draft' && <button className="btn btn--ghost" type="button" disabled={busy || form.items.length === 0} onClick={publish}>Publicar</button>}
            <button className="btn btn--primary" type="submit" form="assessment-form" disabled={busy || !form.title.trim()}>{busy ? <Spinner /> : null} Salvar</button>
          </div>
        )}
        {readOnly && !isNew && form.items.length > 0 && (
          <div className="module-actions">
            <button className="btn btn--primary" type="button" onClick={() => setExportOpen(true)}>
              <IconDownload /> Baixar
            </button>
          </div>
        )}
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      <form id="assessment-form" className="module-form" onSubmit={readOnly ? (e) => e.preventDefault() : save}>
        <section className="card module-card module-form module-form--columns">
          <Field label="Título" htmlFor="assessment-title"><input id="assessment-title" className="module-input" value={form.title} onChange={(e) => setForm((value) => ({ ...value, title: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Disciplina" htmlFor="assessment-subject"><input id="assessment-subject" className="module-input" value={form.subject} onChange={(e) => setForm((value) => ({ ...value, subject: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Série" htmlFor="assessment-grade"><input id="assessment-grade" className="module-input" value={form.grade} onChange={(e) => setForm((value) => ({ ...value, grade: e.target.value }))} required readOnly={readOnly} disabled={readOnly} /></Field>
          <Field label="Turmas"><div className="module-actions">{(classes?.items ?? []).map((item) => <label className="module-check" key={item.id}><input type="checkbox" checked={form.class_ids.includes(item.id)} onChange={() => toggleClass(item.id)} disabled={readOnly} />{item.name}</label>)}</div></Field>
          <Field label="Tipo" htmlFor="assessment-kind">
            <select id="assessment-kind" className="module-select" value={form.kind} disabled={readOnly}
              onChange={(e) => setForm((value) => ({ ...value, kind: e.target.value, counts_override: null }))}>
              {assessmentKinds.map((k) => <option key={k.value} value={k.value}>{k.label}</option>)}
            </select>
          </Field>
          <Field label="Período" htmlFor="assessment-period" hint="Bimestre em que a nota entra no boletim.">
            <select id="assessment-period" className="module-select" disabled={readOnly || !term?.periods}
              value={form.period_id || term?.current_period_id || ''}
              onChange={(e) => setForm((value) => ({ ...value, period_id: e.target.value }))}>
              {form.period_id && term?.periods && !term.periods.some((p) => p.id === form.period_id) && (
                <option value={form.period_id}>{form.period_id}</option>
              )}
              {(term?.periods ?? []).map((p) => (
                <option key={p.id} value={p.id}>{p.name}{p.id === term.current_period_id ? ' (atual)' : ''}</option>
              ))}
            </select>
          </Field>
          <Field label="Nota" hint={countsByDefault(form.kind) ? 'A nota entra na média do aluno.' : 'Simulado é treino: por padrão a nota não entra na média.'}>
            <label className="module-check">
              <input type="checkbox" checked={countsForGrade(form.kind, form.counts_override)} disabled={readOnly}
                onChange={(e) => setForm((value) => ({
                  ...value,
                  // Igual ao padrão do tipo volta a "sem escolha", para seguir o tipo se ele mudar.
                  counts_override: e.target.checked === countsByDefault(value.kind) ? null : e.target.checked,
                }))} />
              Conta para a média
            </label>
          </Field>
          <Field label="Rubrica" htmlFor="assessment-rubric" className="module-form__wide" hint="Critérios que você vai usar para corrigir, com o que vale cada nível. Fica salva com a avaliação para consulta."><textarea id="assessment-rubric" className="module-textarea" rows="3" placeholder="Ex.: Argumentação: insuficiente (0), parcial (1), completa (2)" value={form.rubric} onChange={(e) => setForm((value) => ({ ...value, rubric: e.target.value }))} readOnly={readOnly} disabled={readOnly} /></Field>
        </section>
        <section className="card module-card">
          <div className="class-panel__head">
            <h2 className="module-section-title">Questões</h2>
            {!readOnly && (
              <div className="module-actions">
                <button className="btn btn--ghost" type="button" onClick={() => setPickingFromBank(true)}>
                  <IconQuestionBank /> Adicionar do banco
                </button>
                <button
                  className="btn btn--ghost"
                  type="button"
                  onClick={() => {
                    setForm((value) => ({ ...value, items: [...value.items, { ...blankItem }] }))
                    setEditingIndex(form.items.length)
                  }}
                >
                  <IconPlus /> Escrever questão
                </button>
              </div>
            )}
          </div>
          {form.items.length > 0 && (
            <p className="module-list__meta" style={{ marginBottom: 12 }}>
              Soma dos pesos: {form.items.reduce((sum, item) => sum + (Number(item.points) || 0), 0)}
              {' '}• A nota do aluno será convertida para escala 0–10
            </p>
          )}
          <div className="qcard-list">
            {form.items.length === 0 && <p className="module-list__meta">{readOnly ? 'Nenhuma questão nesta avaliação.' : 'Adicione ao menos uma questão para publicar.'}</p>}
            {form.items.map((item, index) => (
              !readOnly && (editingIndex === index || !item.prompt.trim()) ? (
                <div className="assessment-item" key={index}>
                  <div className="assessment-item__fields">
                    <textarea className="module-textarea" rows="3" aria-label={`Enunciado da questão ${index + 1}`} placeholder="Enunciado" value={item.prompt} onChange={(e) => updateItem(index, { prompt: e.target.value })} required />
                    <select className="module-select" aria-label={`Tipo da questão ${index + 1}`} value={item.type} onChange={(e) => updateItem(index, { type: e.target.value })}><option value="open">Aberta</option><option value="mcq">Múltipla escolha</option><option value="true_false">Verdadeiro ou falso</option></select>
                    <select className="module-select" aria-label={`Dificuldade da questão ${index + 1}`} value={item.difficulty || 'medium'} onChange={(e) => updateItem(index, { difficulty: e.target.value })}><option value="easy">Fácil</option><option value="medium">Médio</option><option value="hard">Difícil</option></select>
                    <label className="module-list__meta">
                      Peso
                      <input className="module-input" aria-label={`Peso da questão ${index + 1}`} type="number" min="0.1" step="0.1" value={item.points} onChange={(e) => updateItem(index, { points: e.target.value })} required />
                    </label>
                    {item.type === 'mcq' && <textarea className="module-textarea assessment-item__choices" rows="3" placeholder="Alternativas, uma por linha" value={(item.choices ?? []).join('\n')} onChange={(e) => updateItem(index, { choices: e.target.value.split('\n') })} />}
                    <textarea className="module-textarea" rows="2" placeholder="Resposta esperada (gabarito)" value={item.answer} onChange={(e) => updateItem(index, { answer: e.target.value })} required />
                    <input className="module-input" aria-label={`BNCC da questão ${index + 1}`} placeholder="Códigos BNCC, separados por vírgula" value={(item.skill_codes ?? []).join(', ')} onChange={(e) => updateItem(index, { skill_codes: e.target.value.split(',').map((value) => value.trim()).filter(Boolean) })} />
                    <button className="btn btn--ghost" type="button" onClick={() => setEditingIndex(null)}>Concluir</button>
                  </div>
                  <button className="module-icon-button" type="button" aria-label={`Remover questão ${index + 1}`} onClick={() => { removeItem(index); setEditingIndex(null) }}><IconTrash /></button>
                </div>
              ) : (
                <QuestionCard
                  key={index}
                  question={item}
                  index={index}
                  showPoints
                  onEdit={readOnly ? undefined : () => setEditingIndex(index)}
                  onRemove={readOnly ? undefined : () => removeItem(index)}
                />
              )
            ))}
          </div>
        </section>
      </form>
      {generating && <GenerateAssessmentModal form={generateForm} setForm={setGenerateForm} classes={classes?.items ?? []} classesLoading={classesLoading} busy={busy} onClose={() => !busy && setGenerating(false)} onSubmit={runGenerate} />}
      {pickingFromBank && (
        <QuestionBankPicker
          subject={form.subject}
          grade={form.grade}
          usedIds={form.items.map((item) => item.question_id)}
          onClose={() => setPickingFromBank(false)}
          onAdd={(picked) => {
            setForm((value) => ({ ...value, items: [...value.items, ...picked.map(bankQuestionToItem)] }))
            setPickingFromBank(false)
            const n = picked.length
            setFeedback({ tone: 'success', text: `${n} ${n === 1 ? 'questão adicionada' : 'questões adicionadas'} do banco. Salve para manter.` })
          }}
        />
      )}
      {exportOpen && !isNew && (
        <ExportExamModal
          assessment={form}
          busy={busy}
          onClose={() => !busy && setExportOpen(false)}
          onDownloadDocx={runExportDocx}
          onDownloadPdf={runExportPdf}
        />
      )}
    </div>
  )
}

function GenerateAssessmentModal({ form, setForm, classes, classesLoading, busy, onClose, onSubmit }) {
  const aiBlocked = useAIBlocked()
  return (
    <Modal
      wide
      title="Gerar avaliação com IA"
      onClose={onClose}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" onClick={onClose}>Cancelar</button>
          <AICost feature="prova" />
          <button
            className="btn btn--primary"
            type="submit"
            form="generate-assessment"
            disabled={busy || aiBlocked || !canSubmitGenerate(form)}
          >
            <GenerateSubmitLabel busy={busy} label="Gerar" />
          </button>
        </>
      )}
    >
      <GenerateExamForm
        id="generate-assessment"
        form={form}
        setForm={setForm}
        classes={classes}
        classesLoading={classesLoading}
        showClasses
        showRubric
        onSubmit={onSubmit}
      />
    </Modal>
  )
}
