import { useEffect, useRef, useState } from 'react'

import { useSkillDescriptions } from '../hooks/useSkillDescriptions.js'
import {
  addChoice, addSkill, cleanItem, editChoice, itemProblems, markAnswer, removeChoice, removeSkill, setType, tfValue,
} from '../lib/questionEdit.js'
import { IconPlus, IconTrash } from './icons/Icons.jsx'
import SaebField from './SaebField.jsx'
import SkillChip from './SkillChip.jsx'
import './QuestionCard.css'
import './QuestionEditor.css'

const LETTERS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'
const TYPES = [
  { value: 'mcq', label: 'Múltipla escolha' },
  { value: 'true_false', label: 'Verdadeiro ou falso' },
  { value: 'open', label: 'Aberta' },
]

/**
 * Edição da questão no próprio cartão: mesma moldura do QuestionCard, com os
 * campos no lugar do texto. A alternativa correta é marcada no círculo, como
 * aparece na leitura.
 */
export default function QuestionEditor({ item, index, onChange, onDone, onRemove, locked = false, subject = '', grade = '' }) {
  const [tried, setTried] = useState(false)
  const [skillDraft, setSkillDraft] = useState('')
  const descriptions = useSkillDescriptions(item.skill_codes ?? [])
  const promptRef = useRef(null)
  // Como a questão estava ao abrir: voltar ao tipo original devolve as
  // alternativas e o gabarito, em vez de perdê-los na troca.
  const original = useRef(item)
  const problems = itemProblems(item)
  const n = index + 1
  const set = (next) => onChange(next)

  // Questão nova: o cursor já vai para o enunciado.
  useEffect(() => {
    if (!item.prompt) promptRef.current?.focus()
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const done = () => {
    if (problems.length) {
      setTried(true)
      return
    }
    onChange(cleanItem(skillDraft.trim() ? addSkill(item, skillDraft) : item))
    setSkillDraft('')
    onDone()
  }

  const commitSkill = () => {
    if (!skillDraft.trim()) return
    set(addSkill(item, skillDraft))
    setSkillDraft('')
  }

  return (
    <article
      className="qcard qedit"
      aria-label={`Editando questão ${n}`}
      onKeyDown={(e) => {
        // Ctrl/Cmd+Enter conclui de qualquer campo.
        if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
          e.preventDefault()
          done()
        }
      }}
    >
      <header className="qcard__head qedit__head">
        <div className="qedit__meta">
          <span className="qcard__index">Questão {n}</span>
          <select
            className="qedit__select"
            aria-label={`Tipo da questão ${n}`}
            value={item.type}
            disabled={locked}
            onChange={(e) => {
              const type = e.target.value
              const o = original.current
              set(type === o.type ? { ...item, type, choices: o.choices ?? [], answer: o.answer ?? '' } : setType(item, type))
            }}
          >
            {TYPES.map((t) => <option key={t.value} value={t.value}>{t.label}</option>)}
          </select>
          <select
            className="qedit__select"
            aria-label={`Dificuldade da questão ${n}`}
            value={item.difficulty || 'medium'}
            onChange={(e) => set({ ...item, difficulty: e.target.value })}
          >
            <option value="easy">Fácil</option>
            <option value="medium">Médio</option>
            <option value="hard">Difícil</option>
          </select>
          <label className="qedit__points">
            Peso
            <input
              className="qedit__input qedit__input--points"
              type="number"
              min="0.1"
              step="0.1"
              aria-label={`Peso da questão ${n}`}
              value={item.points}
              disabled={locked}
              onChange={(e) => set({ ...item, points: e.target.value })}
            />
          </label>
        </div>
        <div className="qcard__actions">
          <button className="btn btn--primary qedit__done" type="button" onClick={done}>
            Concluir
          </button>
          {!locked && (
            <button className="module-icon-button" type="button" aria-label={`Remover questão ${n}`} onClick={onRemove}>
              <IconTrash />
            </button>
          )}
        </div>
      </header>

      {locked && (
        <p className="qedit__locked">
          A prova já recebeu envios: dá para corrigir o enunciado, a dificuldade, a BNCC e o Saeb. Tipo, alternativas,
          gabarito e peso ficam travados para não mudar a nota de quem já respondeu.
        </p>
      )}

      <label className="qedit__field">
        <span className="qedit__label">Enunciado</span>
        <textarea
          ref={promptRef}
          className="qedit__input qedit__prompt"
          rows={Math.min(8, Math.max(2, String(item.prompt ?? '').split('\n').length + 1))}
          placeholder="Escreva a pergunta"
          value={item.prompt}
          onChange={(e) => set({ ...item, prompt: e.target.value })}
        />
      </label>

      {item.type === 'mcq' && (
        <fieldset className="qedit__field qedit__choices">
          <legend className="qedit__label">Alternativas {!locked && <span className="qedit__hint">clique no círculo da correta</span>}</legend>
          <ul className="qcard__choices">
            {(item.choices ?? []).map((choice, i) => {
              const correct = item.answer !== '' && choice === item.answer
              return (
                <li key={i} className={`qcard__choice qedit__choice${correct ? ' is-correct' : ''}`}>
                  <button
                    type="button"
                    className="qedit__mark"
                    role="radio"
                    aria-checked={correct}
                    aria-label={`Marcar alternativa ${LETTERS[i]} como correta`}
                    disabled={locked || !String(choice).trim()}
                    onClick={() => set(markAnswer(item, i))}
                  >
                    <span className="qcard__radio" aria-hidden="true" />
                  </button>
                  <span className="qcard__choice-label">{LETTERS[i]}.</span>
                  <input
                    className="qedit__input qedit__choice-input"
                    aria-label={`Alternativa ${LETTERS[i]} da questão ${n}`}
                    placeholder={`Alternativa ${LETTERS[i]}`}
                    value={choice}
                    readOnly={locked}
                    onChange={(e) => set(editChoice(item, i, e.target.value))}
                    onKeyDown={(e) => {
                      // Enter na última alternativa cria a próxima.
                      if (e.key === 'Enter' && !e.metaKey && !e.ctrlKey) {
                        e.preventDefault()
                        const list = e.currentTarget.closest('ul')
                        if (i === item.choices.length - 1) set(addChoice(item))
                        setTimeout(() => list?.querySelectorAll('.qedit__choice-input')[i + 1]?.focus(), 0)
                      }
                    }}
                  />
                  <span className="qcard__check qedit__check" aria-hidden="true">{correct ? '✓' : ''}</span>
                  <button
                    type="button"
                    className="qedit__remove"
                    aria-label={`Remover alternativa ${LETTERS[i]}`}
                    disabled={locked || item.choices.length <= 2}
                    onClick={() => set(removeChoice(item, i))}
                  >
                    ×
                  </button>
                </li>
              )
            })}
          </ul>
          {!locked && (item.choices ?? []).length < LETTERS.length && (
            <button type="button" className="qedit__add" onClick={() => set(addChoice(item))}>
              <IconPlus /> Adicionar alternativa
            </button>
          )}
        </fieldset>
      )}

      {item.type === 'true_false' && (
        <fieldset className="qedit__field">
          <legend className="qedit__label">A afirmação é</legend>
          <div className="qedit__tf" role="radiogroup" aria-label={`Resposta da questão ${n}`}>
            {[['true', 'Verdadeira'], ['false', 'Falsa']].map(([value, label]) => (
              <button
                key={value}
                type="button"
                role="radio"
                aria-checked={tfValue(item.answer) === value}
                className={`qedit__tf-opt${tfValue(item.answer) === value ? ' is-on' : ''}`}
                disabled={locked}
                onClick={() => set({ ...item, answer: value })}
              >
                <span className="qcard__radio" aria-hidden="true" />
                {label}
              </button>
            ))}
          </div>
        </fieldset>
      )}

      {item.type === 'open' && (
        <label className="qedit__field">
          <span className="qedit__label">Resposta esperada <span className="qedit__hint">gabarito, só para quem corrige</span></span>
          <textarea
            className="qedit__input"
            rows="2"
            placeholder="O que conta como resposta certa"
            value={item.answer}
            readOnly={locked}
            onChange={(e) => set({ ...item, answer: e.target.value })}
          />
        </label>
      )}

      <div className="qedit__field">
        <span className="qedit__label" id={`qedit-bncc-${index}`}>BNCC</span>
        <div className="qedit__skills">
          {(item.skill_codes ?? []).map((code) => (
            <SkillChip key={code} code={code} description={descriptions[code]} className="qedit__skill">
              <button type="button" aria-label={`Remover ${code}`} onClick={() => set(removeSkill(item, code))}>×</button>
            </SkillChip>
          ))}
          <input
            className="qedit__input qedit__skill-input"
            aria-labelledby={`qedit-bncc-${index}`}
            placeholder="Adicionar código (ex.: EI03EF01)"
            value={skillDraft}
            onChange={(e) => setSkillDraft(e.target.value)}
            onBlur={commitSkill}
            onKeyDown={(e) => {
              if ((e.key === 'Enter' && !e.metaKey && !e.ctrlKey) || e.key === ',') {
                e.preventDefault()
                commitSkill()
              }
            }}
          />
        </div>
      </div>

      <SaebField
        codes={item.saeb_codes ?? []}
        onChange={(saeb) => set({ ...item, saeb_codes: saeb })}
        subject={subject}
        grade={grade}
      />

      {tried && problems.length > 0 && (
        <ul className="qedit__problems" role="alert">
          {problems.map((p) => <li key={p}>{p}</li>)}
        </ul>
      )}
    </article>
  )
}
