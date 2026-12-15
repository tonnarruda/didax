import { useEffect, useId, useRef, useState } from 'react'

import * as ai from '../../api/ai.js'
import { useSession } from '../../app/session.jsx'
import { cx } from '../../lib/cx.js'
import { LIMITS } from '../../lib/plans.js'

/** O backend devolve no máximo 100 por busca (SPEC-004 SkillSearchMax). */
const SKILL_LIST_MAX = 100
import { Button, Field, Icon, Menu, Spinner } from '../ui'
import './PlanParts.css'

/**
 * Peças do editor do plano (SPEC-005 FR-89). Toda peça tem modo leitura
 * (readOnly): quem não é o autor vê o mesmo plano como texto, sem campos.
 */

/** Seção do plano com título. Em leitura, seção vazia some. */
export function Section({ title, hint, children, empty = false, readOnly = false, aside }) {
  const id = useId()
  if (readOnly && empty) return null
  return (
    <section className="plan-section" aria-labelledby={id}>
      <div className="plan-section__head">
        <h2 id={id} className="plan-section__title">
          {title}
        </h2>
        {aside && <span className="plan-section__aside">{aside}</span>}
      </div>
      {hint && !readOnly && <p className="plan-section__hint">{hint}</p>}
      {children}
    </section>
  )
}

/** Texto longo. Em leitura, parágrafo com as quebras de linha. */
export function TextBlock({ label, value, onChange, readOnly, error, rows = 4, max = LIMITS.text, hideLabel = false }) {
  if (readOnly) return value?.trim() ? <p className="plan-text">{value}</p> : null
  return (
    <Field
      label={label}
      className={cx(hideLabel && 'plan-field--bare')}
      control="textarea"
      rows={rows}
      maxLength={max}
      value={value}
      error={error}
      onChange={(e) => onChange(e.target.value)}
    />
  )
}

/** Lista de frases (objetivos, recursos, avaliação). err(i) dá o erro do item. */
export function ListEditor({ label, itemLabel, items, onChange, readOnly, err = () => undefined, addLabel, max = 200 }) {
  if (readOnly) {
    const shown = items.filter((t) => t.trim())
    return shown.length ? (
      <ul className="plan-list">
        {shown.map((t, i) => (
          <li key={i}>{t}</li>
        ))}
      </ul>
    ) : null
  }
  const set = (i, v) => onChange(items.map((t, j) => (j === i ? v : t)))
  return (
    <div className="plan-items" role="group" aria-label={label}>
      {items.map((t, i) => (
        <div key={i} className="plan-items__row">
          <Field
            label={`${itemLabel} ${i + 1}`}
            className="plan-field--bare"
            control="textarea"
            rows={2}
            maxLength={LIMITS.item}
            value={t}
            error={err(i)}
            onChange={(e) => set(i, e.target.value)}
          />
          <Button
            variant="ghost"
            icon="close"
            iconOnly
            aria-label={`Remover ${itemLabel.toLowerCase()} ${i + 1}`}
            onClick={() => onChange(items.filter((_, j) => j !== i))}
          />
        </div>
      ))}
      {items.length < max && (
        <Button size="sm" variant="ghost" icon="plus" onClick={() => onChange([...items, ''])}>
          {addLabel}
        </Button>
      )}
    </div>
  )
}

/**
 * Item repetível (etapa, atividade, unidade) com mover e remover num menu.
 * O título mostra o nome do item para quem navega por leitor de tela.
 */
export function RepeatItem({ heading, index, count, onMove, onRemove, readOnly, error, children, meta }) {
  return (
    <article className={cx('plan-item', error && 'plan-item--error')} aria-label={heading}>
      <div className="plan-item__head">
        <h3 className="plan-item__title">{heading}</h3>
        {meta && <span className="plan-item__meta">{meta}</span>}
        {!readOnly && (
          <Menu
            label={`Ações de ${heading}`}
            items={[
              { label: 'Mover para cima', disabled: index === 0, onSelect: () => onMove(index, index - 1) },
              { label: 'Mover para baixo', disabled: index === count - 1, onSelect: () => onMove(index, index + 1) },
              { label: 'Remover', danger: true, onSelect: () => onRemove(index) },
            ]}
          />
        )}
      </div>
      {children}
    </article>
  )
}

/** Troca dois itens de lugar (mover para cima/baixo). */
export function move(items, from, to) {
  if (to < 0 || to >= items.length) return items
  const out = [...items]
  const [it] = out.splice(from, 1)
  out.splice(to, 0, it)
  return out
}

/** Número com rótulo; vazio vira 0 só no envio. */
export function NumberField({ label, value, onChange, min = 0, max, error, readOnly, suffix }) {
  if (readOnly) return null
  return (
    <Field
      label={label}
      type="number"
      inputMode="numeric"
      min={min}
      max={max}
      value={value}
      error={error}
      hint={suffix}
      onChange={(e) => onChange(e.target.value === '' ? '' : Number(e.target.value))}
    />
  )
}

/**
 * Habilidades BNCC escolhidas (SPEC-004 FR-67), como na main: "Adicionar
 * habilidade" abre a lista com todas as habilidades da série e disciplina da
 * turma; a busca filtra por código ou palavra; cada uma marca e desmarca sem
 * fechar a lista. errors: {código: texto} do 422 (habilidade fora da série).
 */
export function SkillPicker({ label = 'Habilidades BNCC', skills, onChange, classGroupId, subjectId, readOnly, errors = {}, max = 50 }) {
  const s = useSession()
  const inputId = useId()
  const addRef = useRef(null)
  const [open, setOpen] = useState(false)
  const [q, setQ] = useState('')
  const [results, setResults] = useState({ loading: false, items: [], error: null })
  const chosen = new Set(skills.map((k) => k.code))

  useEffect(() => {
    if (!open || readOnly) return undefined
    const term = q.trim()
    const ctrl = new AbortController()
    setResults((r) => ({ ...r, loading: true, error: null }))
    const t = setTimeout(
      () => {
        ai.searchSkills(s.api, { classGroupId, subjectId, q: term, limit: SKILL_LIST_MAX }, { signal: ctrl.signal })
          .then((r) => setResults({ loading: false, items: r.items, error: null }))
          .catch((err) => err.code !== 'ABORTED' && setResults({ loading: false, items: [], error: err }))
      },
      term ? 250 : 0,
    )
    return () => {
      clearTimeout(t)
      ctrl.abort()
    }
  }, [open, q, readOnly, s.api, classGroupId, subjectId])

  const close = () => {
    setOpen(false)
    setQ('')
    addRef.current?.focus()
  }
  const toggle = (k) => {
    if (chosen.has(k.code)) onChange(skills.filter((x) => x.code !== k.code))
    else if (skills.length < max) onChange([...skills, { code: k.code, description: k.description }])
  }

  if (readOnly && !skills.length) return null
  return (
    <div className="skills">
      {skills.length > 0 && (
        <ul className="skills__list" aria-label={`${label} escolhidas`}>
          {skills.map((k) => (
            <li key={k.code} className={cx('skills__row', errors[k.code] && 'skills__row--error')}>
              <span className="skills__code">{k.code}</span>
              <span className="skills__desc">
                {k.description || <span className="skills__muted">Sem descrição</span>}
                {errors[k.code] && <span className="skills__error">{errors[k.code]}</span>}
              </span>
              {!readOnly && (
                <Button
                  variant="ghost"
                  icon="close"
                  iconOnly
                  aria-label={`Remover ${k.code}`}
                  onClick={() => onChange(skills.filter((x) => x.code !== k.code))}
                />
              )}
            </li>
          ))}
        </ul>
      )}
      {!readOnly && (
        <Button
          ref={addRef}
          size="sm"
          variant="ghost"
          icon="plus"
          className="skills__open"
          aria-expanded={open}
          onClick={() => (open ? close() : setOpen(true))}
        >
          Adicionar habilidade
        </Button>
      )}
      {!readOnly && open && (
        <div
          className="skills__panel"
          onKeyDown={(e) => {
            if (e.key === 'Escape') {
              e.stopPropagation()
              close()
            }
          }}
        >
          <div className="skills__panel-head">
            <label className="sr-only" htmlFor={inputId}>
              Buscar habilidade
            </label>
            <div className="skills__input">
              <Icon name="search" size={18} />
              <input
                id={inputId}
                type="search"
                value={q}
                placeholder="Filtrar por código ou palavra"
                autoComplete="off"
                autoFocus
                onChange={(e) => setQ(e.target.value)}
              />
              {results.loading && <Spinner size="sm" label="Carregando" />}
            </div>
            <Button size="sm" onClick={close}>
              Concluir
            </Button>
          </div>
          <div aria-live="polite" className="skills__count">
            {results.error
              ? 'Não deu para carregar as habilidades agora. Tente de novo.'
              : !results.loading && !results.items.length
                ? q.trim()
                  ? `Nenhuma habilidade desta série e disciplina com “${q.trim()}”.`
                  : 'A BNCC não tem habilidades para esta série e disciplina.'
                : !results.loading && results.items.length >= SKILL_LIST_MAX
                  ? `Mostrando as ${SKILL_LIST_MAX} primeiras. Digite para filtrar.`
                  : !results.loading
                    ? `${results.items.length} habilidades · ${chosen.size} no plano`
                    : ''}
          </div>
          {results.items.length > 0 && (
            <ul className="skills__found">
              {results.items.map((k) => {
                const on = chosen.has(k.code)
                return (
                  <li key={k.code}>
                    <button
                      type="button"
                      className={cx('skills__option', on && 'skills__option--on')}
                      aria-pressed={on}
                      disabled={!on && skills.length >= max}
                      onClick={() => toggle(k)}
                    >
                      <span className="skills__check" aria-hidden="true">
                        {on && <Icon name="check" size={14} />}
                      </span>
                      <span className="skills__code">{k.code}</span>
                      <span className="skills__desc">{k.description}</span>
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
        </div>
      )}
    </div>
  )
}

/** Habilidades de uma etapa: liga e desliga entre as do plano (aria-pressed). */
export function SkillToggles({ planSkills, value, onChange, readOnly, label }) {
  const codes = [...new Set([...planSkills.map((k) => k.code), ...value])]
  if (readOnly) return value.length ? <p className="plan-item__skills">{value.join(' · ')}</p> : null
  if (!codes.length) return null
  return (
    <div className="toggles" role="group" aria-label={label}>
      <span className="toggles__label">{label}</span>
      <div className="toggles__list">
        {codes.map((c) => {
          const on = value.includes(c)
          return (
            <button
              key={c}
              type="button"
              aria-pressed={on}
              className={cx('toggle', on && 'toggle--on')}
              onClick={() => onChange(on ? value.filter((x) => x !== c) : [...value, c])}
            >
              {on && <Icon name="check" size={14} />}
              {c}
            </button>
          )
        })}
      </div>
    </div>
  )
}
