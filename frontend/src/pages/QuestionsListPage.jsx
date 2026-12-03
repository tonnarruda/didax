import { useState } from 'react'

import * as questions from '../api/questions.js'
import { acceptSuggestion, dismissSuggestion } from '../lib/questionEdit.js'
import { listClasses } from '../api/classes.js'
import GenerateExamForm, {
  blankGenerateForm,
  canSubmitGenerate,
  GenerateProgress,
  GenerateSubmitLabel,
  mergeProgress,
  toGeneratePayload,
} from '../components/GenerateExamForm.jsx'
import Pagination from '../components/Pagination.jsx'
import QuestionCard from '../components/QuestionCard.jsx'
import { IconPlus, IconSearch, IconSparkles } from '../components/icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal, ModalFeedback, Spinner } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { usePagination } from '../hooks/usePagination.js'
import './ModulePages.css'
import { useAIBlocked, useCreditCheck } from '../hooks/useAICredits.jsx'
import AICost from '../components/AICost.jsx'
import { useConfirm } from '../components/Confirm.jsx'

const blankQuestion = {
  prompt: '', type: 'open', choices: [], answer: '', difficulty: 'medium',
  subject: '', grade: '', skill_codes: [], tags: [],
}
const typeLabel = { mcq: 'Múltipla escolha', open: 'Aberta', true_false: 'Verdadeiro ou falso' }
const difficultyLabel = { easy: 'Fácil', medium: 'Médio', hard: 'Difícil' }

export default function QuestionsListPage() {
  const confirm = useConfirm()
  const checkCredits = useCreditCheck()
  const [filters, setFilters] = useState({ q: '', subject: '', grade: '', missing_skills: '' })
  // Tipo e dificuldade filtram no navegador: a API do banco só filtra por
  // texto, disciplina e série, e a lista já vem inteira (paginação local).
  const [localFilters, setLocalFilters] = useState({ type: '', difficulty: '' })
  const [editing, setEditing] = useState(null)
  const [generating, setGenerating] = useState(false)
  const [generateForm, setGenerateForm] = useState(() => blankGenerateForm())
  const [busy, setBusy] = useState(false)
  const [progress, setProgress] = useState(null)
  const [feedback, setFeedback] = useState(null)
  // Erro de ação feita dentro de um modal: aparece no próprio modal, porque o
  // banner da página fica atrás do overlay e ninguém lê.
  const [modalError, setModalError] = useState(null)
  const { data, error, loading, reload } = useAsync(
    (signal) => questions.list(filters, signal),
    { deps: [filters.q, filters.subject, filters.grade, filters.missing_skills] },
  )
  // Disciplina e série da geração vêm das turmas do professor.
  const { data: classes, loading: classesLoading } = useAsync((signal) => listClasses(signal))

  const save = async (event) => {
    event.preventDefault()
    setBusy(true)
    setModalError(null)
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
      setModalError({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  const remove = async (item) => {
    const ok = await confirm({
      title: 'Excluir questão?',
      message: 'A questão sai do banco. As avaliações que já usam esta questão não mudam. Não dá para desfazer.',
      confirmLabel: 'Excluir questão',
      tone: 'danger',
    })
    if (!ok) return
    try {
      await questions.remove(item.id)
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }

  const runGenerate = async (event) => {
    event.preventDefault()
    const payload = toGeneratePayload(generateForm)
    delete payload.class_ids
    delete payload.rubric
    setModalError(null)
    // Ocupado já na conferência: um segundo clique não dispara outra geração.
    setBusy(true)
    // Sem crédito para a ação, não chama a IA.
    const short = await checkCredits([{ feature: 'questoes' }])
    if (short) {
      setModalError({ tone: 'error', text: short })
      setBusy(false)
      return
    }
    setProgress(null)
    try {
      const result = await questions.generate(payload, undefined, (p) => setProgress((prev) => mergeProgress(prev, p)))
      const n = result.items?.length ?? 0
      setGenerating(false)
      setFeedback({ tone: 'success', text: `${n} ${n === 1 ? 'questão gerada e salva' : 'questões geradas e salvas'} no banco.` })
      await reload()
    } catch (err) {
      setModalError({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
      setProgress(null)
    }
  }

  const all = data?.items ?? []
  const items = all.filter((item) => (
    (!localFilters.type || item.type === localFilters.type)
    && (!localFilters.difficulty || item.difficulty === localFilters.difficulty)
  ))
  const filtering = Boolean(filters.q || filters.subject || filters.grade || filters.missing_skills || localFilters.type || localFilters.difficulty)
  const pager = usePagination(items, [filters.q, filters.subject, filters.grade, filters.missing_skills, localFilters.type, localFilters.difficulty].join('|'))
  const openNew = () => setEditing({ ...blankQuestion })
  // Aceitar ou descartar uma sugestão da IA salva na hora (F1-17).
  const reviewSuggestion = async (item, next) => {
    try {
      await questions.update(item.id, { skill_codes: next.skill_codes, suggested_skill_codes: next.suggested_skill_codes })
      await reload()
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    }
  }
  const clearFilters = () => {
    setFilters({ q: '', subject: '', grade: '', missing_skills: '' })
    setLocalFilters({ type: '', difficulty: '' })
  }

  return (
    <div className="module-page">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Banco de questões</h1>
          <p className="page-head__subtitle">Suas questões salvas, prontas para reaproveitar nas avaliações.</p>
        </div>
        <div className="module-actions">
          <button className="btn btn--ghost" type="button" onClick={() => setGenerating(true)}>
            <IconSparkles /> Gerar questões com IA
          </button>
          <button className="btn btn--primary" type="button" onClick={openNew}>
            <IconPlus /> Nova questão
          </button>
        </div>
      </header>

      <div className="module-toolbar module-toolbar--dense">
        <div className="plans__search">
          <IconSearch className="plans__search-icon" />
          <input
            className="plans__search-input"
            type="search"
            placeholder="Buscar por enunciado"
            aria-label="Buscar por enunciado"
            value={filters.q}
            onChange={(e) => setFilters((value) => ({ ...value, q: e.target.value }))}
          />
        </div>
        <input className="module-input" placeholder="Disciplina" aria-label="Disciplina" value={filters.subject} onChange={(e) => setFilters((value) => ({ ...value, subject: e.target.value }))} />
        <input className="module-input" placeholder="Série" aria-label="Série" value={filters.grade} onChange={(e) => setFilters((value) => ({ ...value, grade: e.target.value }))} />
        <select className="module-select" aria-label="Tipo" value={localFilters.type} onChange={(e) => setLocalFilters((value) => ({ ...value, type: e.target.value }))}>
          <option value="">Todos os tipos</option>
          {Object.entries(typeLabel).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
        </select>
        <select className="module-select" aria-label="Dificuldade" value={localFilters.difficulty} onChange={(e) => setLocalFilters((value) => ({ ...value, difficulty: e.target.value }))}>
          <option value="">Todas as dificuldades</option>
          {Object.entries(difficultyLabel).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
        </select>
        <select className="module-select" aria-label="Habilidade BNCC" value={filters.missing_skills} onChange={(e) => setFilters((value) => ({ ...value, missing_skills: e.target.value }))}>
          <option value="">Com e sem habilidade BNCC</option>
          <option value="1">Sem habilidade BNCC</option>
        </select>
      </div>

      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      {loading && <section className="card module-card"><PanelLoading rows={5} /></section>}
      {!loading && error && <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>}
      {!loading && !error && items.length === 0 && (
        <section className="card module-card">
          {filtering ? (
            <PanelEmpty message="Nenhuma questão com esses filtros." actionLabel="Limpar filtros" onAction={clearFilters} />
          ) : (
            <PanelEmpty
              message="Seu banco ainda não tem questões. Gere com IA ou escreva a primeira."
              actionLabel="Gerar questões com IA"
              onAction={() => setGenerating(true)}
            />
          )}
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
                details={[item.subject, item.grade, typeLabel[item.type]]}
                flagMissingSkills
                onAcceptSuggestion={(code) => reviewSuggestion(item, acceptSuggestion(item, code))}
                onDismissSuggestion={(code) => reviewSuggestion(item, dismissSuggestion(item, code))}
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

      {editing && (
        <QuestionModal
          question={editing}
          onChange={setEditing}
          onClose={() => {
            if (busy) return
            setEditing(null)
            setModalError(null)
          }}
          onSubmit={save}
          busy={busy}
          error={modalError}
          onDismissError={() => setModalError(null)}
        />
      )}
      {generating && (
        <GenerateQuestionsModal
          form={generateForm}
          setForm={setGenerateForm}
          classes={classes?.items ?? []}
          classesLoading={classesLoading}
          busy={busy}
          progress={progress}
          onClose={() => {
            if (busy) return
            setGenerating(false)
            setModalError(null)
          }}
          onSubmit={runGenerate}
          error={modalError}
          onDismissError={() => setModalError(null)}
        />
      )}
    </div>
  )
}

/** Gera questões direto no banco, sem montar avaliação: por isso sem turmas nem rubrica. */
function GenerateQuestionsModal({ form, setForm, classes, classesLoading, busy, progress, onClose, onSubmit, error, onDismissError }) {
  const aiBlocked = useAIBlocked()
  return (
    <Modal
      wide
      title="Gerar questões com IA"
      onClose={onClose}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" onClick={onClose}>Cancelar</button>
          <AICost feature="questoes" />
          <button
            className="btn btn--primary"
            type="submit"
            form="generate-questions"
            disabled={busy || aiBlocked || !canSubmitGenerate(form)}
          >
            <GenerateSubmitLabel busy={busy} label="Gerar questões" />
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={error} onDismiss={onDismissError} />
      {busy && <GenerateProgress progress={progress} total={form.count} />}
      {/* Escondido, não desmontado: um erro devolve o formulário como estava. */}
      <div hidden={busy}>
        <GenerateExamForm
          id="generate-questions"
          form={form}
          setForm={setForm}
          classes={classes}
          classesLoading={classesLoading}
          onSubmit={onSubmit}
        />
      </div>
    </Modal>
  )
}

function QuestionModal({ question, onChange, onClose, onSubmit, busy, error, onDismissError }) {
  const set = (key, value) => onChange((current) => ({ ...current, [key]: value }))
  return (
    <Modal wide title={question.id ? 'Editar questão' : 'Nova questão'} onClose={onClose} footer={<><button className="btn btn--ghost" type="button" onClick={onClose}>Cancelar</button><button className="btn btn--primary" type="submit" form="question-form" disabled={busy || !question.prompt.trim() || !question.answer.trim()}>{busy ? <Spinner /> : null} Salvar</button></>}>
      <ModalFeedback feedback={error} onDismiss={onDismissError} />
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
