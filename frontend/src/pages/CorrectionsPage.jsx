import { useState } from 'react'

import * as corrections from '../api/corrections.js'
import { IconAssessment, IconSearch, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './ModulePages.css'

export default function CorrectionsPage() {
  const { readOnly } = useRole()
  const [filters, setFilters] = useState({ assessment_id: '', class_id: '', status: '' })
  const [selected, setSelected] = useState(null)
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => corrections.list(filters, signal),
    { deps: [filters.assessment_id, filters.class_id, filters.status] },
  )

  const openGrade = (submission) => {
    setSelected({
      submission,
      score: submission.score ?? '',
      feedback: submission.feedback ?? '',
      busy: false,
      aiBusy: false,
      error: null,
    })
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

  const items = data?.items ?? []
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Correções</h1>
          <p className="page-head__subtitle">
            {readOnly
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
          {items.map((item) => (
            <li className="module-list__item" key={item.id}>
              <IconAssessment />
              <div className="module-list__body">
                <button className="module-list__title" type="button" onClick={() => openGrade(item)}>{item.student_name}</button>
                <p className="module-list__meta">Avaliação {item.assessment_id} • Turma {item.class_id} • {item.answers.length} {item.answers.length === 1 ? 'resposta' : 'respostas'}</p>
              </div>
              <span className="event-kind">{item.status === 'graded' ? `Corrigida${item.score !== null ? ` • Nota ${item.score}` : ''}` : 'Pendente'}</span>
              <button className="btn btn--ghost" type="button" onClick={() => openGrade(item)}>
                {readOnly ? 'Ver' : item.status === 'graded' ? 'Revisar' : 'Corrigir'}
              </button>
            </li>
          ))}
        </ul>
      )}
      {selected && (
        <Modal
          title={`Correção de ${selected.submission.student_name}`}
          onClose={() => !selected.busy && !selected.aiBusy && setSelected(null)}
          wide
          footer={(
            <>
              <button className="btn btn--ghost" type="button" disabled={selected.busy || selected.aiBusy} onClick={() => setSelected(null)}>
                {readOnly ? 'Fechar' : 'Cancelar'}
              </button>
              {!readOnly && (
                <button className="btn btn--primary" type="submit" form="grade-form" disabled={selected.busy || selected.aiBusy || selected.score === ''}>
                  {selected.busy ? <Spinner /> : null} Salvar correção
                </button>
              )}
            </>
          )}
        >
          <div className="module-form">
            <section>
              <h3 className="module-section-title">Respostas</h3>
              <ol className="module-form">
                {selected.submission.answers.map((answer, index) => <li key={`${answer.item_index ?? answer.ItemIndex}-${index}`}><strong>Questão {(answer.item_index ?? answer.ItemIndex) + 1}</strong><p className="module-list__meta">{(answer.text ?? answer.Text) || 'Sem resposta'}</p></li>)}
              </ol>
            </section>
            {selected.error && <Banner tone="error">{selected.error}</Banner>}
            <form id="grade-form" className="module-form" onSubmit={grade}>
              <Field label="Nota" htmlFor="correction-score">
                <input
                  id="correction-score"
                  className="module-input"
                  type="number"
                  min="0"
                  max="10"
                  step="0.1"
                  value={selected.score}
                  onChange={(e) => setSelected((value) => ({ ...value, score: e.target.value }))}
                  required
                  readOnly={readOnly}
                  disabled={readOnly}
                />
              </Field>
              <Field label="Devolutiva" htmlFor="correction-feedback">
                <textarea
                  id="correction-feedback"
                  className="module-textarea"
                  rows="7"
                  value={selected.feedback}
                  onChange={(e) => setSelected((value) => ({ ...value, feedback: e.target.value }))}
                  readOnly={readOnly}
                  disabled={readOnly}
                />
              </Field>
              {!readOnly && (
                <button className="btn btn--ghost" type="button" disabled={selected.busy || selected.aiBusy} onClick={suggestFeedback}>
                  {selected.aiBusy ? <Spinner /> : <IconSparkles />} Sugerir devolutiva com IA
                </button>
              )}
            </form>
          </div>
        </Modal>
      )}
    </div>
  )
}
