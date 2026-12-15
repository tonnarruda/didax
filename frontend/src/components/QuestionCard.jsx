import { useState } from 'react'

import { useSaebDescriptions } from '../hooks/useSaebDescriptions.js'
import { useSkillDescriptions } from '../hooks/useSkillDescriptions.js'

import { IconChevronDown, IconPencil, IconTrash } from './icons/Icons.jsx'
import SkillChip from './SkillChip.jsx'
import './QuestionCard.css'
import './SaebField.css'

const DIFFICULTY_LABEL = {
  easy: 'Fácil',
  medium: 'Médio',
  hard: 'Difícil',
}

const LETTERS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'

function isCorrectChoice(choice, answer) {
  return String(choice).trim() === String(answer).trim()
}

function normalizeAnswer(value) {
  return String(value ?? '').trim().toLowerCase().replace(/\s+/g, ' ')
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
    const truthy = ['true', 'verdadeiro', 'v']
    const falsy = ['false', 'falso', 'f']
    if (choice === 'Verdadeiro' || truthy.includes(choiceNorm)) {
      return truthy.includes(answer)
    }
    if (choice === 'Falso' || falsy.includes(choiceNorm)) {
      return falsy.includes(answer)
    }
  }

  return false
}

function formatAnswer(question) {
  if (question.type === 'true_false') {
    const value = String(question.answer).trim().toLowerCase()
    if (value === 'true' || value === 'verdadeiro' || value === 'v') return 'Verdadeiro'
    if (value === 'false' || value === 'falso' || value === 'f') return 'Falso'
  }
  return question.answer
}

/**
 * Card de questão.
 * @param {object} props
 * @param {'review'|'take'} [props.mode] review = professor (gabarito); take = aluno responde
 * @param {string} [props.value] resposta do aluno (modo take ou revisão de correção)
 * @param {(value: string) => void} [props.onAnswerChange]
 * @param {boolean} [props.disabled]
 */
export default function QuestionCard({
  question,
  index,
  onEdit,
  onRemove,
  defaultGabaritoOpen = false,
  mode = 'review',
  value = '',
  onAnswerChange,
  disabled = false,
  showPoints = false,
  studentTagLabel = 'resposta do aluno',
  // Contexto extra no cabeçalho (ex.: disciplina, série, tipo), usado no banco
  // de questões, onde a questão aparece fora de uma avaliação.
  details = [],
  // Marca "Sem habilidade BNCC" (F1-16): no banco de questões e no editor de
  // avaliação, onde o professor ainda pode associar. Fora disso, só ruído.
  flagMissingSkills = false,
  // Sugestões da IA (F1-17): aparecem só onde o professor pode aceitar ou
  // descartar, ou seja, quando os dois callbacks vêm.
  onAcceptSuggestion,
  onDismissSuggestion,
  // Descritores do Saeb sugeridos pela IA (SPEC-022 SA-04), mesma regra.
  onAcceptSaebSuggestion,
  onDismissSaebSuggestion,
}) {
  const [gabaritoOpen, setGabaritoOpen] = useState(defaultGabaritoOpen)
  const difficulty = question.difficulty || 'medium'
  const skills = question.skill_codes ?? []
  const suggestions = question.suggested_skill_codes ?? []
  const canReview = Boolean(onAcceptSuggestion && onDismissSuggestion)
  const saeb = question.saeb_codes ?? []
  const saebSuggestions = question.suggested_saeb_codes ?? []
  const canReviewSaeb = Boolean(onAcceptSaebSuggestion && onDismissSaebSuggestion)
  const choices = (question.choices ?? []).filter((v) => String(v).trim() !== '')
  const showChoices = question.type === 'mcq' || question.type === 'true_false'
  const options = question.type === 'true_false' && choices.length === 0
    ? ['Verdadeiro', 'Falso']
    : choices
  const isTake = mode === 'take'
  // Só o código não diz nada ao professor: o tooltip mostra a descrição oficial.
  const descriptions = useSkillDescriptions([...skills, ...suggestions], !isTake)
  const saebDescriptions = useSaebDescriptions([...saeb, ...saebSuggestions], !isTake && (saeb.length + saebSuggestions.length) > 0)
  const hideGabarito = isTake
  const points = Number(question.points)
  const hasStudentValue = String(value ?? '').trim() !== ''

  return (
    <article className={`qcard${isTake ? ' qcard--take' : ''}`}>
      <header className="qcard__head">
        <div className="qcard__meta">
          <span className={`qcard__diff qcard__diff--${difficulty}`}>
            {DIFFICULTY_LABEL[difficulty] || 'Médio'}
          </span>
          {typeof index === 'number' && (
            <span className="qcard__index">Questão {index + 1}</span>
          )}
          {(showPoints || (!isTake && points > 0)) && (
            <span className="qcard__points">Peso {Number.isFinite(points) ? points : 1}</span>
          )}
          {details.filter(Boolean).length > 0 && (
            <span className="qcard__details">{details.filter(Boolean).join(' • ')}</span>
          )}
        </div>
        {!isTake && (onEdit || onRemove) && (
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
        <ul className="qcard__choices" role={isTake ? 'radiogroup' : undefined} aria-label={isTake ? `Alternativas da questão ${(index ?? 0) + 1}` : undefined}>
          {options.map((choice, choiceIndex) => {
            const selected = isTake && String(value) === String(choice)
            const studentPick = !isTake && hasStudentValue && isStudentChoice(choice, value, question, choiceIndex)
            const studentMatchesKey = studentPick && (
              isCorrectChoice(choice, question.answer)
              || (question.type === 'true_false' && (
                (choice === 'Verdadeiro' && ['true', 'verdadeiro', 'v'].includes(String(question.answer).trim().toLowerCase()))
                || (choice === 'Falso' && ['false', 'falso', 'f'].includes(String(question.answer).trim().toLowerCase()))
              ))
            )
            const correct = !isTake && (
              isCorrectChoice(choice, question.answer)
              || (question.type === 'true_false' && (
                (choice === 'Verdadeiro' && ['true', 'verdadeiro', 'v'].includes(String(question.answer).trim().toLowerCase()))
                || (choice === 'Falso' && ['false', 'falso', 'f'].includes(String(question.answer).trim().toLowerCase()))
              ))
            )
            if (isTake) {
              return (
                <li key={`${choiceIndex}-${choice}`}>
                  <label className={`qcard__choice qcard__choice--option${selected ? ' is-selected' : ''}`}>
                    <input
                      type="radio"
                      className="qcard__input"
                      name={`q-${index}`}
                      value={choice}
                      checked={selected}
                      disabled={disabled}
                      onChange={() => onAnswerChange?.(choice)}
                    />
                    <span className="qcard__radio" aria-hidden="true" />
                    <span className="qcard__choice-label">{LETTERS[choiceIndex]}.</span>
                    <span className="qcard__choice-text">{choice}</span>
                  </label>
                </li>
              )
            }
            const studentClass = studentPick
              ? (studentMatchesKey ? ' is-student-correct' : ' is-student-wrong')
              : ''
            return (
              <li key={`${choiceIndex}-${choice}`} className={`qcard__choice${correct ? ' is-correct' : ''}${studentClass}`}>
                <span className="qcard__radio" aria-hidden="true" />
                <span className="qcard__choice-label">{LETTERS[choiceIndex]}.</span>
                <span className="qcard__choice-text">{choice}</span>
                {studentPick && (
                  <span className="qcard__student-tag">{studentTagLabel}</span>
                )}
                {correct && <span className="qcard__check" aria-label="Resposta correta">✓</span>}
              </li>
            )
          })}
        </ul>
      )}

      {isTake && question.type === 'open' && (
        <textarea
          className="module-textarea qcard__answer-input"
          rows="4"
          aria-label={`Resposta da questão ${(index ?? 0) + 1}`}
          placeholder="Escreva sua resposta"
          value={value}
          disabled={disabled}
          onChange={(e) => onAnswerChange?.(e.target.value)}
        />
      )}

      {!hideGabarito && (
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
      )}

      {skills.length > 0 && !isTake && (
        <footer className="qcard__skills">
          {skills.map((code) => (
            <SkillChip key={code} code={code} description={descriptions[code]} />
          ))}
        </footer>
      )}
      {skills.length === 0 && !isTake && flagMissingSkills && (
        <footer className="qcard__skills">
          <span className="qcard__skill qcard__skill--missing">Sem habilidade BNCC</span>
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
      {saeb.length > 0 && !isTake && (
        <footer className="qcard__skills saeb-skills" aria-label="Descritores do Saeb">
          <span className="qcard__skills-label">Saeb</span>
          {saeb.map((code) => (
            <SkillChip key={code} code={code} description={saebDescriptions[code]} className="saeb-chip" />
          ))}
        </footer>
      )}
      {saebSuggestions.length > 0 && !isTake && canReviewSaeb && (
        <footer className="qcard__suggestions" aria-label="Descritores do Saeb sugeridos pela IA">
          <span className="qcard__suggestions-label">Saeb sugerido pela IA</span>
          {saebSuggestions.map((code) => (
            <span className="qcard__suggestion" key={code}>
              <SkillChip code={code} description={saebDescriptions[code]} className="qcard__skill--suggested saeb-chip" />
              <button type="button" className="qcard__suggestion-btn" onClick={() => onAcceptSaebSuggestion(code)} aria-label={`Aceitar descritor ${code}`}>Aceitar</button>
              <button type="button" className="qcard__suggestion-btn qcard__suggestion-btn--ghost" onClick={() => onDismissSaebSuggestion(code)} aria-label={`Descartar descritor ${code}`}>Descartar</button>
            </span>
          ))}
        </footer>
      )}
    </article>
  )
}
