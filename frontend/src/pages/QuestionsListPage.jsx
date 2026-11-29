import { useState } from 'react'
import { useNavigate } from 'react-router-dom'

import * as questions from '../api/questions.js'
import * as assessments from '../api/assessments.js'
import { listClasses } from '../api/classes.js'
import GenerateExamForm, {
  blankGenerateForm,
  canSubmitGenerate,
  GenerateSubmitLabel,
  toGeneratePayload,
} from '../components/GenerateExamForm.jsx'
import Pagination from '../components/Pagination.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import { IconPlus, IconSearch, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import './ModulePages.css'
import { useAIBlocked } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'

const blankQuestion = {
  prompt: '', type: 'open', choices: [], answer: '', difficulty: 'medium',
  subject: '', grade: '', skill_codes: [], tags: [],
}
const typeLabel = { mcq: 'Múltipla escolha', open: 'Aberta', true_false: 'Verdadeiro ou falso' }
const difficultyLabel = { easy: 'Fácil', medium: 'Médio', hard: 'Difícil' }

export default function QuestionsListPage() {
  const aiBlocked = useAIBlocked()
  const navigate = useNavigate()
  const [tab, setTab] = useState('generate')
  const [filters, setFilters] = useState({ q: '', subject: '', grade: '' })
  const [editing, setEditing] = useState(null)
  const [generateForm, setGenerateForm] = useState(() => blankGenerateForm())
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => questions.list(filters, signal),
    { deps: [filters.q, filters.subject, filters.grade], immediate: tab === 'bank' },
  )
  // Disciplina, série e turmas da prova vêm das turmas do professor.
  const { data: classes, loading: classesLoading } = useAsync((signal) => listClasses(signal))

  const save = async (event) => {
    event.preventDefault()
    setBusy(true)
    try {
      // Só os campos que a API aceita: o item da listagem traz id e datas, e o
      // backend recusa campo desconhecido (DisallowUnknownFields) com 422.
      const payload = {
        prompt: editing.prompt,
        type: editing.type,
        answer: editing.answer,
        difficulty: editing.difficulty,
        subject: editing.subject,
        grade: editing.grade,
        choices: editing.type === 'mcq' ? editing.choices.filter(Boolean) : [],
        skill_codes: editing.skill_codes.filter(Boolean),
        tags: editing.tags.filter(Boolean),
      }
      if (editing.id) await questions.update(editing.id, payload)
      else await questions.create(payload)
      setEditing(null)
      setFeedback({ tone: 'success', text: 'Questão salva.' })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (item) => {
    if (!window.confirm('Excluir esta questão?')) return
    try {
      await questions.remove(item.id)
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const runGenerateQuestions = async (event) => {
    event.preventDefault()
    const payload = toGeneratePayload(generateForm)
    delete payload.class_ids
    delete payload.rubric
    setBusy(true)
    try {
      const result = await questions.generate(payload)
      setFeedback({ tone: 'success', text: `${result.items?.length ?? 0} questões geradas no banco.` })
      setTab('bank')
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const runGenerateAssessment = async (event) => {
    event.preventDefault()
    const payload = toGeneratePayload(generateForm)
    setBusy(true)
    try {
      const created = await assessments.generate(payload)
      navigate(`/avaliacoes/${created.id}`, { replace: true })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const items = data?.items ?? []
  const pager = usePagination(items, [filters.q, filters.subject, filters.grade].join('|'))
  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Prova</h1>
          <p className="page-head__subtitle">Gere uma prova para avaliar seus alunos</p>
        </div>
        {tab === 'bank' && (
          <div className="module-actions">
            <button className="btn btn--ghost" type="button" onClick={() => setTab('generate')}>
              <IconSparkles /> Prova automática
            </button>
            <button className="btn btn--primary" type="button" onClick={() => setEditing({ ...blankQuestion })}>
              <IconPlus /> Nova questão
            </button>
          </div>
        )}
      </header>

      <nav className="gen-exam-page__tabs" aria-label="Seções de prova">
        <button
          type="button"
          className={`gen-exam-page__tab${tab === 'generate' ? ' is-active' : ''}`}
          onClick={() => setTab('generate')}
        >
          Prova automática
        </button>
        <button
          type="button"
          className={`gen-exam-page__tab${tab === 'bank' ? ' is-active' : ''}`}
          onClick={() => setTab('bank')}
        >
          Banco de questões
        </button>
      </nav>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {tab === 'generate' && (
        <section className="card module-card gen-exam-page__panel">
          <GenerateExamForm
            form={generateForm}
            setForm={setGenerateForm}
            classes={classes?.items ?? []}
            classesLoading={classesLoading}
            showClasses
            onSubmit={runGenerateAssessment}
          />
          <div className="gen-exam-page__actions">
            <AICost feature="questoes" />
            <button
              className="btn btn--ghost"
              type="button"
              disabled={busy || aiBlocked || !canSubmitGenerate(generateForm)}
              onClick={runGenerateQuestions}
            >
              {busy ? <Spinner /> : null} Só gerar no banco
            </button>
            <AICost feature="prova" />
            <button
              className="btn btn--primary"
              type="submit"
              form="generate-exam"
              disabled={busy || aiBlocked || !canSubmitGenerate(generateForm)}
            >
              <GenerateSubmitLabel busy={busy} label="Gerar prova" />
            </button>
          </div>
        </section>
      )}

      {tab === 'bank' && (
        <>
          <div className="module-toolbar">
            <div className="plans__search">
              <IconSearch className="plans__search-icon" />
              <input
                className="plans__search-input"
                type="search"
                placeholder="Buscar por enunciado"
                value={filters.q}
                onChange={(e) => setFilters((value) => ({ ...value, q: e.target.value }))}
              />
            </div>
            <input className="module-input" placeholder="Disciplina" value={filters.subject} onChange={(e) => setFilters((value) => ({ ...value, subject: e.target.value }))} />
            <input className="module-input" placeholder="Série" value={filters.grade} onChange={(e) => setFilters((value) => ({ ...value, grade: e.target.value }))} />
          </div>
          {loading && <section className="card module-card"><PanelLoading rows={5} /></section>}
          {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
          {!loading && !error && items.length === 0 && (
            <section className="card module-card">
              <PanelEmpty
                message="Nenhuma questão encontrada."
                actionLabel="Gerar com IA"
                onAction={() => setTab('generate')}
              />
            </section>
          )}
          {!loading && !error && items.length > 0 && (
            <>
            <div className="qcard-list">
              {pager.items.map((item, index) => (
                <QuestionCard
                  key={item.id}
                  question={item}
                  index={pager.offset + index}
                  onEdit={() => setEditing({
                    ...item,
                    choices: [...(item.choices ?? [])],
                    skill_codes: [...(item.skill_codes ?? [])],
                    tags: [...(item.tags ?? [])],
                  })}
                  onRemove={() => remove(item)}
                />
              ))}
            </div>
            <Pagination pager={pager} noun={['questão', 'questões']} label="Paginação do banco de questões" />
            </>
          )}
        </>
      )}

      {editing && <QuestionModal question={editing} onChange={setEditing} onClose={() => !busy && setEditing(null)} onSubmit={save} busy={busy} />}
    </div>
  )
}

function QuestionModal({ question, onChange, onClose, onSubmit, busy }) {
  const set = (key, value) => onChange((current) => ({ ...current, [key]: value }))
  return (
    <Modal wide title={question.id ? 'Editar questão' : 'Nova questão'} onClose={onClose} footer={<><button className="btn btn--ghost" type="button" onClick={onClose}>Cancelar</button><button className="btn btn--primary" type="submit" form="question-form" disabled={busy || !question.prompt.trim() || !question.answer.trim()}>{busy ? <Spinner /> : null} Salvar</button></>}>
      <form id="question-form" className="module-form module-form--columns question-editor" onSubmit={onSubmit}>
        <Field label="Enunciado" htmlFor="question-prompt"><textarea id="question-prompt" className="module-textarea" rows="4" value={question.prompt} onChange={(e) => set('prompt', e.target.value)} required /></Field>
        <Field label="Resposta" htmlFor="question-answer"><textarea id="question-answer" className="module-textarea" rows="4" value={question.answer} onChange={(e) => set('answer', e.target.value)} required /></Field>
        <Field label="Tipo" htmlFor="question-type"><select id="question-type" className="module-select" value={question.type} onChange={(e) => set('type', e.target.value)}>{Object.entries(typeLabel).map(([value, label]) => <option value={value} key={value}>{label}</option>)}</select></Field>
        <Field label="Dificuldade" htmlFor="question-difficulty"><select id="question-difficulty" className="module-select" value={question.difficulty} onChange={(e) => set('difficulty', e.target.value)}>{Object.entries(difficultyLabel).map(([value, label]) => <option value={value} key={value}>{label}</option>)}</select></Field>
        <Field label="Disciplina" htmlFor="question-subject"><input id="question-subject" className="module-input" value={question.subject} onChange={(e) => set('subject', e.target.value)} required /></Field>
        <Field label="Série" htmlFor="question-grade"><input id="question-grade" className="module-input" value={question.grade} onChange={(e) => set('grade', e.target.value)} required /></Field>
        {question.type === 'mcq' && <Field label="Alternativas" hint="Uma por linha"><textarea className="module-textarea" rows="4" value={question.choices.join('\n')} onChange={(e) => set('choices', e.target.value.split('\n'))} /></Field>}
        <Field label="Habilidades BNCC" hint="Separe por vírgulas"><input className="module-input" value={question.skill_codes.join(', ')} onChange={(e) => set('skill_codes', e.target.value.split(',').map((value) => value.trim()))} /></Field>
        <Field label="Tags" hint="Separe por vírgulas"><input className="module-input" value={question.tags.join(', ')} onChange={(e) => set('tags', e.target.value.split(',').map((value) => value.trim()))} /></Field>
      </form>
    </Modal>
  )
}
