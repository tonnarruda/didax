import { useState } from 'react'

import * as questions from '../api/questions.js'
import { useAsync } from '../hooks/useAsync.js'
import { authorLabel } from '../lib/questionOwner.js'
import { IconSearch } from './icons/Icons.jsx'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { Modal } from './ui.jsx'
import './QuestionBankPicker.css'

const TYPE_LABEL = { mcq: 'Múltipla escolha', open: 'Aberta', true_false: 'Verdadeiro ou falso' }
const DIFFICULTY_LABEL = { easy: 'Fácil', medium: 'Médio', hard: 'Difícil' }

/** Questão do banco → item de avaliação, mantendo o vínculo pelo question_id. */
export function bankQuestionToItem(question) {
  return {
    prompt: question.prompt,
    type: question.type,
    choices: [...(question.choices ?? [])],
    answer: question.answer,
    points: 1,
    question_id: question.id,
    difficulty: question.difficulty || 'medium',
    skill_codes: [...(question.skill_codes ?? [])],
    suggested_skill_codes: [...(question.suggested_skill_codes ?? [])],
    saeb_codes: [...(question.saeb_codes ?? [])],
    suggested_saeb_codes: [...(question.suggested_saeb_codes ?? [])],
  }
}

/**
 * Escolhe questões do banco para a avaliação. Os filtros partem da disciplina
 * e da série da avaliação; o professor pode limpar para ver o banco todo.
 * Questões que já estão na avaliação aparecem marcadas e travadas.
 */
export default function QuestionBankPicker({ subject = '', grade = '', usedIds = [], onAdd, onClose }) {
  const [filters, setFilters] = useState({ q: '', subject, grade })
  const [selected, setSelected] = useState(() => new Set())
  const used = new Set(usedIds.filter(Boolean))
  const { data, error, loading, reload } = useAsync(
    (signal) => questions.list(filters, signal),
    { deps: [filters.q, filters.subject, filters.grade] },
  )
  const items = data?.items ?? []
  const toggle = (id) => setSelected((current) => {
    const next = new Set(current)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    return next
  })
  const add = () => onAdd(items.filter((item) => selected.has(item.id)))
  const filtered = Boolean(filters.q || filters.subject || filters.grade)
  const n = selected.size

  return (
    <Modal
      wide
      title="Adicionar do banco de questões"
      onClose={onClose}
      footer={(
        <>
          <button className="btn btn--ghost" type="button" onClick={onClose}>Cancelar</button>
          <button className="btn btn--primary" type="button" disabled={n === 0} onClick={add}>
            {n === 0 ? 'Adicionar' : `Adicionar ${n} ${n === 1 ? 'questão' : 'questões'}`}
          </button>
        </>
      )}
    >
      <div className="bank-picker">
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
        </div>

        {loading && <PanelLoading rows={4} />}
        {!loading && error && <PanelError error={error} onRetry={reload} />}
        {!loading && !error && items.length === 0 && (
          filtered ? (
            <PanelEmpty
              message="Nenhuma questão do banco com esses filtros."
              actionLabel="Ver o banco todo"
              onAction={() => setFilters({ q: '', subject: '', grade: '' })}
            />
          ) : (
            <PanelEmpty message="Seu banco ainda não tem questões. Crie ou gere questões no Banco de questões." />
          )
        )}
        {!loading && !error && items.length > 0 && (
          <ul className="bank-picker__list">
            {items.map((item) => {
              const inAssessment = used.has(item.id)
              const checked = inAssessment || selected.has(item.id)
              return (
                <li key={item.id}>
                  <label className={`bank-picker__item${checked ? ' is-checked' : ''}${inAssessment ? ' is-used' : ''}`}>
                    <input
                      type="checkbox"
                      checked={checked}
                      disabled={inAssessment}
                      onChange={() => toggle(item.id)}
                    />
                    <span className="bank-picker__body">
                      <span className="bank-picker__prompt">{item.prompt}</span>
                      <span className="bank-picker__meta">
                        {[
                          DIFFICULTY_LABEL[item.difficulty] || 'Médio',
                          TYPE_LABEL[item.type],
                          item.subject,
                          item.grade,
                          authorLabel(item),
                        ].filter(Boolean).join(' • ')}
                      </span>
                    </span>
                    {inAssessment && <span className="bank-picker__tag">Já na avaliação</span>}
                  </label>
                </li>
              )
            })}
          </ul>
        )}
      </div>
    </Modal>
  )
}
