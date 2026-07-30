import { useState } from 'react'

import { IconChevronDown, IconPencil, IconTrash } from './icons/Icons.jsx'
import './QuestionCard.css'

const DIFFICULTY_LABEL = {
  easy: 'Fácil',
  medium: 'Médio',
  hard: 'Difícil',
}

const LETTERS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'

function isCorrectChoice(choice, answer) {
  return String(choice).trim() === String(answer).trim()
}

function formatAnswer(question) {
  if (question.type === 'true_false') {
    const value = String(question.answer).trim().toLowerCase()
    if (value === 'true' || value === 'verdadeiro' || value === 'v') return 'Verdadeiro'
    if (value === 'false' || value === 'falso' || value === 'f') return 'Falso'
  }
  return question.answer
}

/** Card de questão no formato de prova (dificuldade, alternativas, gabarito, BNCC). */
export default function QuestionCard({
  question,
  index,
  onEdit,
  onRemove,
  defaultGabaritoOpen = false,
}) {
  const [gabaritoOpen, setGabaritoOpen] = useState(defaultGabaritoOpen)
  const difficulty = question.difficulty || 'medium'
  const skills = question.skill_codes ?? []
  const choices = (question.choices ?? []).filter((value) => String(value).trim() !== '')
  const showChoices = question.type === 'mcq' || question.type === 'true_false'
  const options = question.type === 'true_false' && choices.length === 0
    ? ['Verdadeiro', 'Falso']
    : choices

  return (
    <article className="qcard">
      <header className="qcard__head">
        <div className="qcard__meta">
          <span className={`qcard__diff qcard__diff--${difficulty}`}>
            {DIFFICULTY_LABEL[difficulty] || 'Médio'}
          </span>
          {typeof index === 'number' && (
            <span className="qcard__index">Questão {index + 1}</span>
          )}
        </div>
        {(onEdit || onRemove) && (
          <div className="qcard__actions">
            {onEdit && (
              <button className="module-icon-button" type="button" aria-label="Editar questão" onClick={onEdit}>
                <IconPencil />
              </button>
            )}
            {onRemove && (
              <button className="module-icon-button" type="button" aria-label="Remover questão" onClick={onRemove}>
                <IconTrash />
              </button>
            )}
          </div>
        )}
      </header>

      <p className="qcard__prompt">{question.prompt}</p>

      {showChoices && options.length > 0 && (
        <ul className="qcard__choices">
          {options.map((choice, choiceIndex) => {
            const correct = isCorrectChoice(choice, question.answer)
              || (question.type === 'true_false' && (
                (choice === 'Verdadeiro' && ['true', 'verdadeiro', 'v'].includes(String(question.answer).trim().toLowerCase()))
                || (choice === 'Falso' && ['false', 'falso', 'f'].includes(String(question.answer).trim().toLowerCase()))
              ))
            return (
              <li key={`${choiceIndex}-${choice}`} className={`qcard__choice${correct ? ' is-correct' : ''}`}>
                <span className="qcard__radio" aria-hidden="true" />
                <span className="qcard__choice-label">{LETTERS[choiceIndex]}.</span>
                <span className="qcard__choice-text">{choice}</span>
                {correct && <span className="qcard__check" aria-label="Resposta correta">✓</span>}
              </li>
            )
          })}
        </ul>
      )}

      <div className="qcard__gabarito">
        <button
          type="button"
          className="qcard__gabarito-toggle"
          aria-expanded={gabaritoOpen}
          onClick={() => setGabaritoOpen((open) => !open)}
        >
          <span>Gabarito</span>
          <IconChevronDown className={`qcard__chevron${gabaritoOpen ? ' is-open' : ''}`} />
        </button>
        {gabaritoOpen && (
          <div className="qcard__gabarito-body">
            {formatAnswer(question) || '—'}
          </div>
        )}
      </div>

      {skills.length > 0 && (
        <footer className="qcard__skills">
          {skills.map((code) => (
            <span className="qcard__skill" key={code}>{code}</span>
          ))}
        </footer>
      )}
    </article>
  )
}
