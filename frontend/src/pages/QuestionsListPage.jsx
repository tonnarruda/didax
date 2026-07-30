import { useState } from 'react'

import * as questions from '../api/questions.js'
import { IconPencil, IconPlus, IconSearch, IconSparkles, IconTrash } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import './ModulePages.css'

const blankQuestion = {
  prompt: '', type: 'open', choices: [], answer: '', difficulty: 'medium',
  subject: '', grade: '', skill_codes: [], tags: [],
}
const typeLabel = { mcq: 'Múltipla escolha', open: 'Aberta', true_false: 'Verdadeiro ou falso' }
const difficultyLabel = { easy: 'Fácil', medium: 'Média', hard: 'Difícil' }

export default function QuestionsListPage() {
  const [filters, setFilters] = useState({ q: '', subject: '', grade: '' })
  const [editing, setEditing] = useState(null)
  const [generating, setGenerating] = useState(false)
  const [generateForm, setGenerateForm] = useState({ theme: '', subject: '', grade: '', count: 5, skill_codes: '' })
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => questions.list(filters, signal),
    { deps: [filters.q, filters.subject, filters.grade] },
  )

  const save = async (event) => {
    event.preventDefault()
    setBusy(true)
    try {
      const payload = {
        ...editing,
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

  const runGenerate = async (event) => {
    event.preventDefault()
    setBusy(true)
    try {
      const result = await questions.generate({
        ...generateForm,
        count: Number(generateForm.count),
        skill_codes: generateForm.skill_codes.split(',').map((value) => value.trim()).filter(Boolean),
      })
      setGenerating(false)
      setFeedback({ tone: 'success', text: `${result.items?.length ?? 0} questões geradas.` })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const items = data?.items ?? []
  return (
    <div className="module-page">
      <header className="page-head">
        <div><h1 className="page-head__title">Banco de Questões</h1><p className="page-head__subtitle">Crie e reutilize questões em suas avaliações.</p></div>
        <div className="module-actions">
          <button className="btn btn--ghost" type="button" onClick={() => setGenerating(true)}><IconSparkles /> Gerar com IA</button>
          <button className="btn btn--primary" type="button" onClick={() => setEditing({ ...blankQuestion })}><IconPlus /> Nova questão</button>
        </div>
      </header>
      <div className="module-toolbar">
        <div className="plans__search"><IconSearch className="plans__search-icon" /><input className="plans__search-input" type="search" placeholder="Buscar por enunciado" value={filters.q} onChange={(e) => setFilters((value) => ({ ...value, q: e.target.value }))} /></div>
        <input className="module-input" placeholder="Disciplina" value={filters.subject} onChange={(e) => setFilters((value) => ({ ...value, subject: e.target.value }))} />
        <input className="module-input" placeholder="Série" value={filters.grade} onChange={(e) => setFilters((value) => ({ ...value, grade: e.target.value }))} />
      </div>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}
      {loading && <section className="card module-card"><PanelLoading rows={5} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && <section className="card module-card"><PanelEmpty message="Nenhuma questão encontrada." actionLabel="Criar questão" onAction={() => setEditing({ ...blankQuestion })} /></section>}
      {!loading && !error && items.length > 0 && (
        <ul className="module-list">
          {items.map((item) => (
            <li className="module-list__item" key={item.id}>
              <div className="module-list__body"><strong className="module-list__title">{item.prompt}</strong><p className="module-list__meta">{typeLabel[item.type]} • {difficultyLabel[item.difficulty]} • {[item.subject, item.grade].filter(Boolean).join(' • ') || 'Sem classificação'}</p></div>
              <button className="module-icon-button" type="button" aria-label="Editar questão" onClick={() => setEditing({ ...item, choices: [...item.choices], skill_codes: [...item.skill_codes], tags: [...item.tags] })}><IconPencil /></button>
              <button className="module-icon-button" type="button" aria-label="Excluir questão" onClick={() => remove(item)}><IconTrash /></button>
            </li>
          ))}
        </ul>
      )}
      {editing && <QuestionModal question={editing} onChange={setEditing} onClose={() => !busy && setEditing(null)} onSubmit={save} busy={busy} />}
      {generating && (
        <Modal title="Gerar questões com IA" onClose={() => !busy && setGenerating(false)} footer={<><button className="btn btn--ghost" type="button" onClick={() => setGenerating(false)}>Cancelar</button><button className="btn btn--primary" type="submit" form="generate-questions" disabled={busy || !generateForm.theme || !generateForm.subject || !generateForm.grade}>{busy ? <Spinner /> : null} Gerar</button></>}>
          <form id="generate-questions" className="module-form" onSubmit={runGenerate}>
            <Field label="Tema" htmlFor="generate-theme"><input id="generate-theme" className="module-input" value={generateForm.theme} onChange={(e) => setGenerateForm((value) => ({ ...value, theme: e.target.value }))} required /></Field>
            <Field label="Disciplina" htmlFor="generate-subject"><input id="generate-subject" className="module-input" value={generateForm.subject} onChange={(e) => setGenerateForm((value) => ({ ...value, subject: e.target.value }))} required /></Field>
            <Field label="Série" htmlFor="generate-grade"><input id="generate-grade" className="module-input" value={generateForm.grade} onChange={(e) => setGenerateForm((value) => ({ ...value, grade: e.target.value }))} required /></Field>
            <Field label="Quantidade" htmlFor="generate-count"><input id="generate-count" className="module-input" type="number" min="1" max="20" value={generateForm.count} onChange={(e) => setGenerateForm((value) => ({ ...value, count: e.target.value }))} /></Field>
            <Field label="Habilidades BNCC" htmlFor="generate-skills" hint="Separe por vírgulas"><input id="generate-skills" className="module-input" value={generateForm.skill_codes} onChange={(e) => setGenerateForm((value) => ({ ...value, skill_codes: e.target.value }))} /></Field>
          </form>
        </Modal>
      )}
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
