import { useId, useState } from 'react'

import { useSkillDescriptions } from '../hooks/useSkillDescriptions.js'

import { IconChevronDown, IconPencil, IconTrash } from './icons/Icons.jsx'
import SkillChip from './SkillChip.jsx'
import './QuestionCard.css'
import { answerLabel } from '../lib/answerLabel.js'
import { pointsLabel, questionTypeLabel, shortChoices } from '../lib/questionLabels.js'

const DIFFICULTY_LABEL = {
  easy: 'Fácil',
  medium: 'Médio',
  hard: 'Difícil',
}

const LETTERS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
const TRUTHY = ['true', 'verdadeiro', 'v']
const FALSY = ['false', 'falso', 'f']

function normalizeAnswer(value) {
  return String(value ?? '').trim().toLowerCase().replace(/\s+/g, ' ')
}

/** A alternativa é o gabarito (texto igual; em V/F, o valor lógico). */
function isKeyChoice(choice, question) {
  if (String(choice).trim() === String(question.answer ?? '').trim()) return true
  if (question.type !== 'true_false') return false
  const key = normalizeAnswer(question.answer)
  return (choice === 'Verdadeiro' && TRUTHY.includes(key)) || (choice === 'Falso' && FALSY.includes(key))
}

/** Remove comentário de correção embutido na resposta (ex.: "30 321 (errado, gabarito: …)"). */
function primaryStudentAnswer(studentAnswer) {
  let answer = normalizeAnswer(studentAnswer)
  const cut = answer.search(/\s*\((?:errado|correto|gabarito)\b/i)
  if (cut > 0) answer = answer.slice(0, cut).trim()
  return answer
}

/** Verifica se a alternativa corresponde à resposta do aluno (texto, letra ou V/F). */
function isStudentChoice(choice, studentAnswer, question, choiceIndex) {
  const answer = primaryStudentAnswer(studentAnswer)
  if (!answer) return false
  const choiceNorm = normalizeAnswer(choice)
  if (answer === choiceNorm) return true

  const letter = LETTERS[choiceIndex]?.toLowerCase()
  if (letter) {
    if (
      answer === letter
      || answer === `${letter}.`
      || answer === `${letter})`
      || answer.startsWith(`${letter}) `)
      || answer.startsWith(`${letter}. `)
    ) {
      return true
    }
  }

  if (question.type === 'true_false') {
    if (choice === 'Verdadeiro' || TRUTHY.includes(choiceNorm)) return TRUTHY.includes(answer)
    if (choice === 'Falso' || FALSY.includes(choiceNorm)) return FALSY.includes(answer)
  }

  return false
}

/**
 * Questão: número, tipo, enunciado, alternativas e gabarito.
 *
 * Na revisão (professor) a alternativa correta aparece marcada, sem botão de
 * radio: radio sugeria que dava para escolher ali. O gabarito da discursiva
 * fica à mostra, como "Resposta esperada"; na objetiva ele já é a alternativa
 * marcada, por isso não há mais o acordeão "Gabarito".
 *
 * @param {object} props
 * @param {'review'|'take'} [props.mode] review = professor (gabarito); take = aluno responde
 * @param {number} [props.index] posição na lista (0…); mostra o número index + 1
 * @param {number} [props.number] número mostrado, quando não é index + 1 (prova embaralhada)
 * @param {boolean} [props.collapsible] banco de questões: só o enunciado até abrir
 * @param {string} [props.value] resposta do aluno (modo take ou revisão de correção)
 */
export default function QuestionCard({
  question,
  index,
  number,
  onEdit,
  onRemove,
  // Mantido por compatibilidade: a correção abria o acordeão do gabarito.
  // Agora o gabarito está sempre visível na revisão.
  defaultGabaritoOpen: _defaultGabaritoOpen = false,
  mode = 'review',
  value = '',
  onAnswerChange,
  disabled = false,
  showPoints = false,
  studentTagLabel = 'resposta do aluno',
  // Contexto extra (disciplina, série, autor), usado no banco de questões.
  details = [],
  // Marca "Sem habilidade BNCC" (F1-16): onde o professor ainda pode associar.
  flagMissingSkills = false,
  // Sugestões da IA (F1-17): só onde o professor pode aceitar ou descartar.
  onAcceptSuggestion,
  onDismissSuggestion,
  collapsible = false,
  defaultOpen = false,
}) {
  const [open, setOpen] = useState(!collapsible || defaultOpen)
  const bodyId = useId()
  const difficulty = question.difficulty || 'medium'
  const skills = question.skill_codes ?? []
  const suggestions = question.suggested_skill_codes ?? []
  const canReview = Boolean(onAcceptSuggestion && onDismissSuggestion)
  const choices = (question.choices ?? []).filter((v) => String(v).trim() !== '')
  const showChoices = question.type === 'mcq' || question.type === 'true_false'
  const options = question.type === 'true_false' && choices.length === 0 ? ['Verdadeiro', 'Falso'] : choices
  const isTake = mode === 'take'
  // Só o código não diz nada ao professor: o tooltip mostra a descrição oficial.
  const descriptions = useSkillDescriptions([...skills, ...suggestions], !isTake && open)
  const points = Number(question.points)
  const hasStudentValue = String(value ?? '').trim() !== ''
  const shown = number ?? (typeof index === 'number' ? index + 1 : null)
  const expected = question.type === 'open' ? answerLabel(question.answer, question.type) : ''
  const meta = [
    questionTypeLabel(question.type),
    !isTake ? DIFFICULTY_LABEL[difficulty] || 'Médio' : '',
  ].filter(Boolean)
  const extra = details.filter(Boolean)
  const pointsText = (showPoints || (!isTake && points > 0)) && Number.isFinite(points) ? pointsLabel(points) : ''

  const actions = !isTake && (onEdit || onRemove) && (
    <div className="qcard__actions">
      {onEdit && (
        <button className="qcard__icon-btn" type="button" aria-label={`Editar questão${shown ? ` ${shown}` : ''}`} onClick={onEdit}>
          <IconPencil />
        </button>
      )}
      {onRemove && (
        <button className="qcard__icon-btn" type="button" aria-label={`Remover questão${shown ? ` ${shown}` : ''}`} onClick={onRemove}>
          <IconTrash />
        </button>
      )}
    </div>
  )

  return (
    <article className={`qcard${isTake ? ' qcard--take' : ''}${collapsible ? ' qcard--collapsible' : ''}${open ? ' is-open' : ''}`}>
      {shown != null && <span className="qcard__num" aria-hidden="true">{shown}</span>}
      <div className="qcard__main">
        <header className="qcard__head">
          <p className="qcard__meta">
            {shown != null && <span className="sr-only">Questão {shown}. </span>}
            {meta.map((m, i) => (
              <span key={m} className={i === 1 ? `qcard__diff qcard__diff--${difficulty}` : 'qcard__type'}>{m}</span>
            ))}
            {pointsText && <span className="qcard__points">{pointsText}</span>}
            {collapsible && extra.length > 0 && <span className="qcard__context">{extra.join(' · ')}</span>}
          </p>
          {actions}
        </header>

        {collapsible ? (
          <button
            type="button"
            className="qcard__toggle"
            aria-expanded={open}
            aria-controls={bodyId}
            onClick={() => setOpen((v) => !v)}
          >
            <span className={`qcard__prompt${open ? '' : ' qcard__prompt--clamp'}`}>{question.prompt}</span>
            <IconChevronDown className={`qcard__chevron${open ? ' is-open' : ''}`} aria-hidden="true" />
          </button>
        ) : (
          <p className="qcard__prompt">{question.prompt}</p>
        )}

        {!collapsible && extra.length > 0 && <p className="qcard__details">{extra.join(' · ')}</p>}

        {open && (
          <div className="qcard__body" id={collapsible ? bodyId : undefined}>
            {showChoices && options.length > 0 && (
              <ul
                className={`qcard__choices${!isTake && shortChoices(options) ? ' qcard__choices--grid' : ''}`}
                role={isTake ? 'radiogroup' : undefined}
                aria-label={isTake ? `Alternativas da questão ${shown ?? ''}`.trim() : undefined}
              >
                {options.map((choice, choiceIndex) => {
                  const letter = LETTERS[choiceIndex]
                  if (isTake) {
                    const selected = String(value) === String(choice)
                    return (
                      <li key={`${choiceIndex}-${choice}`}>
                        <label className={`qcard__option${selected ? ' is-selected' : ''}`}>
                          <input
                            type="radio"
                            className="qcard__input"
                            name={`q-${shown ?? index}`}
                            value={choice}
                            checked={selected}
                            disabled={disabled}
                            onChange={() => onAnswerChange?.(choice)}
                          />
                          <span className="qcard__letter" aria-hidden="true">{letter}</span>
                          <span className="qcard__choice-text">{choice}</span>
                        </label>
                      </li>
                    )
                  }
                  const correct = isKeyChoice(choice, question)
                  const studentPick = hasStudentValue && isStudentChoice(choice, value, question, choiceIndex)
                  const studentClass = studentPick ? (correct ? ' is-student-correct' : ' is-student-wrong') : ''
                  return (
                    <li key={`${choiceIndex}-${choice}`} className={`qcard__choice${correct ? ' is-correct' : ''}${studentClass}`}>
                      <span className="qcard__letter" aria-hidden="true">{letter}</span>
                      <span className="qcard__choice-text">
                        <span className="sr-only">{letter}) </span>
                        {choice}
                      </span>
                      {studentPick && <span className="qcard__student-tag">{studentTagLabel}</span>}
                      {correct && <span className="qcard__key">Correta</span>}
                    </li>
                  )
                })}
              </ul>
            )}

            {isTake && question.type === 'open' && (
              <textarea
                className="module-textarea qcard__answer-input"
                rows="4"
                aria-label={`Resposta da questão ${shown ?? ''}`.trim()}
                placeholder="Escreva sua resposta"
                value={value}
                disabled={disabled}
                onChange={(e) => onAnswerChange?.(e.target.value)}
              />
            )}

            {!isTake && question.type === 'open' && (
              <div className="qcard__expected">
                <span className="qcard__expected-label">Resposta esperada</span>
                <p className="qcard__expected-text">{expected || 'Sem resposta esperada. A correção segue a rubrica da avaliação.'}</p>
              </div>
            )}

            {!isTake && (skills.length > 0 || flagMissingSkills) && (
              <footer className="qcard__skills" aria-label="Habilidades BNCC">
                {skills.length > 0
                  ? skills.map((code) => <SkillChip key={code} code={code} description={descriptions[code]} />)
                  : <span className="qcard__skill qcard__skill--missing">Sem habilidade BNCC</span>}
              </footer>
            )}
            {suggestions.length > 0 && !isTake && canReview && (
              <footer className="qcard__suggestions" aria-label="Habilidades sugeridas pela IA">
                <span className="qcard__suggestions-label">Sugestão da IA</span>
                {suggestions.map((code) => (
                  <span className="qcard__suggestion" key={code}>
                    <SkillChip code={code} description={descriptions[code]} className="qcard__skill--suggested" />
                    <button type="button" className="qcard__suggestion-btn" onClick={() => onAcceptSuggestion(code)} aria-label={`Aceitar ${code}`}>Aceitar</button>
                    <button type="button" className="qcard__suggestion-btn qcard__suggestion-btn--ghost" onClick={() => onDismissSuggestion(code)} aria-label={`Descartar ${code}`}>Descartar</button>
                  </span>
                ))}
              </footer>
            )}
          </div>
        )}
      </div>
    </article>
  )
}
