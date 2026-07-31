import { useMemo, useState } from 'react'

import * as assessments from '../api/assessments.js'
import { listClasses } from '../api/classes.js'
import * as corrections from '../api/corrections.js'
import QuestionCard from '../components/QuestionCard.jsx'
import { IconAssessment, IconSearch, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'
import './CorrectionsPage.css'

function answerText(answer) {
  return (answer?.text ?? answer?.Text ?? '').trim()
}

function answerIndex(answer) {
  return answer?.item_index ?? answer?.ItemIndex ?? 0
}

function answersByIndex(answers = []) {
  const map = {}
  for (const answer of answers) {
    map[answerIndex(answer)] = answerText(answer)
  }
  return map
}

function indexById(items = []) {
  const map = {}
  for (const item of items) {
    map[item.id] = item
  }
  return map
}

export default function CorrectionsPage() {
  const { readOnly, isStudent } = useRole()
  const [filters, setFilters] = useState({ assessment_id: '', class_id: '', status: '' })
  const [selected, setSelected] = useState(null)
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => corrections.list(filters, signal),
    { deps: [filters.assessment_id, filters.class_id, filters.status] },
  )
  const { data: classesData } = useAsync((signal) => listClasses(signal))
  const { data: assessmentsData } = useAsync((signal) => assessments.list({}, signal))

  const classById = useMemo(() => indexById(classesData?.items), [classesData])
  const assessmentById = useMemo(() => indexById(assessmentsData?.items), [assessmentsData])

  const labelAssessment = (id) => assessmentById[id]?.title || id
  const labelClass = (id) => classById[id]?.name || id

  const openGrade = async (submission) => {
    setSelected({
      submission,
      assessment: null,
      assessmentLoading: true,
      assessmentError: null,
      score: submission.score ?? '',
      feedback: submission.feedback ?? '',
      busy: false,
      aiBusy: false,
      error: null,
    })
    try {
      const assessment = await assessments.get(submission.assessment_id)
      setSelected((value) => (value && value.submission.id === submission.id
        ? { ...value, assessment, assessmentLoading: false }
        : value))
    } catch (err) {
      setSelected((value) => (value && value.submission.id === submission.id
        ? {
          ...value,
          assessmentLoading: false,
          assessmentError: err.userMessage || err.message,
        }
        : value))
    }
  }

  const grade = async (event) => {
    event.preventDefault()
    if (readOnly) return
    setSelected((value) => ({ ...value, busy: true, error: null }))
    try {
      await corrections.grade(selected.submission.id, {
        score: Number(selected.score),
        feedback: selected.feedback,
      })
      setSelected(null)
      setFeedback({ tone: 'success', text: 'Correção salva.' })
      await reload()
    } catch (err) {
      setSelected((value) => ({ ...value, busy: false, error: err.userMessage || err.message }))
    }
  }

  const suggestFeedback = async () => {
    if (readOnly) return
    setSelected((value) => ({ ...value, aiBusy: true, error: null }))
    try {
      const result = await corrections.suggestFeedback(selected.submission.id)
      setSelected((value) => ({ ...value, feedback: result.feedback, aiBusy: false }))
    } catch (err) {
      setSelected((value) => ({ ...value, aiBusy: false, error: err.userMessage || err.message }))
    }
  }

  const autoGrade = async () => {
    if (readOnly) return
    setSelected((value) => ({ ...value, busy: true, error: null }))
    try {
      const graded = await corrections.autoGrade(selected.submission.id)
      setSelected((value) => ({
        ...value,
        busy: false,
        submission: graded,
        score: graded.score ?? '',
        feedback: graded.feedback ?? '',
      }))
      setFeedback({ tone: 'success', text: `Corrigido pelo gabarito: nota ${graded.score}/10.` })
      await reload()
    } catch (err) {
      setSelected((value) => ({ ...value, busy: false, error: err.userMessage || err.message }))
    }
  }

  const items = data?.items ?? []
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">{isStudent ? 'Minhas notas' : 'Correções'}</h1>
          <p className="page-head__subtitle">
            {isStudent
              ? 'Veja suas provas enviadas e as devolutivas do professor.'
              : readOnly
                ? 'Consulte as correções e devolutivas da escola.'
                : 'Revise submissões, atribua notas e envie devolutivas.'}
          </p>
        </div>
      </header>
      <div className="module-toolbar">
        <div className="plans__search"><IconSearch className="plans__search-icon" /><input className="plans__search-input" placeholder="ID da avaliação" value={filters.assessment_id} onChange={(e) => setFilters((value) => ({ ...value, assessment_id: e.target.value }))} /></div>
        <input className="module-input" placeholder="ID da turma" value={filters.class_id} onChange={(e) => setFilters((value) => ({ ...value, class_id: e.target.value }))} />
        <select className="module-select" value={filters.status} onChange={(e) => setFilters((value) => ({ ...value, status: e.target.value }))}><option value="">Todos os status</option><option value="pending">Pendente</option><option value="graded">Corrigida</option></select>
      </div>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {loading && <section className="card module-card"><PanelLoading rows={5} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && <section className="card module-card"><PanelEmpty message="Nenhuma submissão encontrada." /></section>}
      {!loading && !error && items.length > 0 && (
        <ul className="module-list">
          {items.map((item) => {
            const examTitle = labelAssessment(item.assessment_id)
            const className = labelClass(item.class_id)
            return (
              <li className="module-list__item" key={item.id}>
                <IconAssessment />
                <div className="module-list__body">
                  <button className="module-list__title" type="button" onClick={() => openGrade(item)}>
                    {isStudent ? examTitle : item.student_name}
                  </button>
                  <p className="module-list__meta">
                    {isStudent
                      ? `${className} • ${item.answers.length} ${item.answers.length === 1 ? 'resposta' : 'respostas'}`
                      : `${examTitle} • ${className} • ${item.answers.length} ${item.answers.length === 1 ? 'resposta' : 'respostas'}`}
                  </p>
                </div>
                <span className="event-kind">{item.status === 'graded' ? `Corrigida${item.score !== null ? ` • Nota ${item.score}` : ''}` : 'Pendente'}</span>
                <button className="btn btn--ghost" type="button" onClick={() => openGrade(item)}>
                  {readOnly || isStudent ? 'Ver prova' : item.status === 'graded' ? 'Revisar' : 'Corrigir'}
                </button>
              </li>
            )
          })}
        </ul>
      )}
      {selected && (
        <CorrectionModal
          selected={selected}
          readOnly={readOnly}
          isStudent={isStudent}
          onClose={() => !selected.busy && !selected.aiBusy && setSelected(null)}
          onChange={(patch) => setSelected((value) => ({ ...value, ...patch }))}
          onGrade={grade}
          onSuggest={suggestFeedback}
          onAutoGrade={autoGrade}
        />
      )}
    </div>
  )
}

function CorrectionModal({ selected, readOnly, isStudent, onClose, onChange, onGrade, onSuggest, onAutoGrade }) {
  const byIndex = answersByIndex(selected.submission.answers)
  const examItems = selected.assessment?.items ?? []
  const totalWeight = examItems.reduce((sum, item) => sum + (Number(item.points) || 0), 0)
  const title = selected.assessment?.title
    ? `${selected.assessment.title} — ${selected.submission.student_name}`
    : `Correção de ${selected.submission.student_name}`

  return (
    <Modal
      title={title}
      onClose={onClose}
      wide
      footer={(
        <>
          <button className="btn btn--ghost" type="button" disabled={selected.busy || selected.aiBusy} onClick={onClose}>
            {readOnly || isStudent ? 'Fechar' : 'Cancelar'}
          </button>
          {!readOnly && !isStudent && (
            <>
              <button className="btn btn--ghost" type="button" disabled={selected.busy || selected.aiBusy || selected.assessmentLoading} onClick={onAutoGrade}>
                {selected.busy ? <Spinner /> : null} Corrigir pelo gabarito
              </button>
              <button className="btn btn--primary" type="submit" form="grade-form" disabled={selected.busy || selected.aiBusy || selected.score === ''}>
                {selected.busy ? <Spinner /> : null} Salvar correção
              </button>
            </>
          )}
        </>
      )}
    >
      <div className="module-form">
        {selected.assessmentLoading && <PanelLoading rows={4} label="Carregando prova" />}
        {selected.assessmentError && (
          <Banner tone="error">{selected.assessmentError}</Banner>
        )}

        {!selected.assessmentLoading && examItems.length > 0 && (
          <section>
            <h3 className="module-section-title">Prova completa</h3>
            <p className="module-list__meta">
              Pesos das questões: {totalWeight} • Nota final na escala 0–10
            </p>
            <div className="qcard-list">
              {examItems.map((item, index) => (
                <div key={index} className="correction-question">
                  <QuestionCard
                    question={isStudent ? { ...item, answer: '' } : item}
                    index={index}
                    mode={isStudent ? 'take' : 'review'}
                    value={byIndex[index] ?? ''}
                    disabled
                    defaultGabaritoOpen={!isStudent}
                    showPoints
                  />
                  {!isStudent && (
                    <div className="correction-student-answer">
                      <strong>Resposta do aluno</strong>
                      <p>{byIndex[index] || 'Sem resposta'}</p>
                    </div>
                  )}
                </div>
              ))}
            </div>
          </section>
        )}

        {!selected.assessmentLoading && examItems.length === 0 && (
          <section>
            <h3 className="module-section-title">Respostas</h3>
            <ol className="module-form">
              {selected.submission.answers.map((answer, index) => (
                <li key={`${answerIndex(answer)}-${index}`}>
                  <strong>Questão {answerIndex(answer) + 1}</strong>
                  <p className="module-list__meta">{answerText(answer) || 'Sem resposta'}</p>
                </li>
              ))}
            </ol>
          </section>
        )}

        {selected.error && <Banner tone="error">{selected.error}</Banner>}

        {(selected.submission.status === 'graded' || (!readOnly && !isStudent)) && (
          <form id="grade-form" className="module-form" onSubmit={onGrade}>
            <Field label="Nota (0–10)" htmlFor="correction-score">
              <input
                id="correction-score"
                className="module-input"
                type="number"
                min="0"
                max="10"
                step="0.1"
                value={selected.score}
                onChange={(e) => onChange({ score: e.target.value })}
                required
                readOnly={readOnly || isStudent}
                disabled={readOnly || isStudent}
              />
            </Field>
            <Field label="Devolutiva" htmlFor="correction-feedback">
              <textarea
                id="correction-feedback"
                className="module-textarea"
                rows="7"
                value={selected.feedback}
                onChange={(e) => onChange({ feedback: e.target.value })}
                readOnly={readOnly || isStudent}
                disabled={readOnly || isStudent}
              />
            </Field>
            {!readOnly && !isStudent && (
              <button className="btn btn--ghost" type="button" disabled={selected.busy || selected.aiBusy} onClick={onSuggest}>
                {selected.aiBusy ? <Spinner /> : <IconSparkles />} Sugerir devolutiva com IA
              </button>
            )}
          </form>
        )}
      </div>
    </Modal>
  )
}
