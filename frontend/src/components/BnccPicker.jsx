import { useEffect, useId, useRef, useState } from 'react'

import { bnccSkillsByCodes, searchBNCCSkills } from '../api/lessonPlans.js'
import { bnccSearch, toggleCode, typedCode } from '../lib/bnccPicker.js'
import { stageOfGrade } from '../lib/schoolStage.js'
import { IconPlus, IconTrash } from './icons/Icons.jsx'
import './BnccPicker.css'

/**
 * Seletor de habilidades BNCC com o comportamento do assistente de plano de
 * aula: clicar na caixa abre a busca já com a lista da disciplina e da série
 * carregada; marcar na lista vincula, a lixeira desvincula. Um código
 * digitado que não está no recorte (revisão de outra série, por exemplo) é
 * conferido no catálogo inteiro e pode ser vinculado mesmo assim.
 *
 * `codes` é a lista de códigos da questão; `descriptions` ({ código: texto })
 * preenche o texto das que já estavam vinculadas. `single` aceita uma só: a
 * escolha troca a anterior e fecha a busca.
 */
export default function BnccPicker({ codes = [], descriptions = {}, onChange, subject = '', grade = '', labelledBy, single = false }) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [hits, setHits] = useState([])
  const [loading, setLoading] = useState(false)
  // Texto das habilidades marcadas nesta sessão, antes de a descrição oficial chegar.
  const [known, setKnown] = useState({})
  // Código digitado fora do recorte: { code, skill } (skill null = não existe na BNCC).
  const [outside, setOutside] = useState(null)
  const ref = useRef(null)
  const addRef = useRef(null)
  const listId = useId()
  const ready = Boolean(subject.trim() && grade.trim())

  useEffect(() => {
    if (!open) return undefined
    const onDown = (e) => {
      if (ref.current && !ref.current.contains(e.target)) setOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    return () => document.removeEventListener('mousedown', onDown)
  }, [open])

  useEffect(() => {
    if (!open) return undefined
    const search = bnccSearch({ query, subject, grade })
    if (!ready) {
      setHits([])
      return undefined
    }
    if (!search) return undefined
    const ctrl = new AbortController()
    const timer = setTimeout(async () => {
      setLoading(true)
      try {
        const res = await searchBNCCSkills(search.q, { ...search.options, signal: ctrl.signal })
        setHits(res.items ?? [])
      } catch {
        if (!ctrl.signal.aborted) setHits([])
      } finally {
        if (!ctrl.signal.aborted) setLoading(false)
      }
    }, search.delay)
    return () => {
      clearTimeout(timer)
      ctrl.abort()
    }
  }, [open, query, subject, grade, ready])

  const code = typedCode(query)
  const inHits = hits.some((h) => h.code === code)
  useEffect(() => {
    setOutside(null)
    if (!open || !code || inHits || loading) return undefined
    const ctrl = new AbortController()
    bnccSkillsByCodes([code], ctrl.signal)
      .then((res) => setOutside({ code, skill: (res.items ?? []).find((s) => s.code === code) ?? null }))
      .catch(() => {})
    return () => ctrl.abort()
  }, [open, code, inHits, loading])

  const textOf = (code) => descriptions[code] || known[code] || ''
  const toggle = (hit) => {
    if (!hit?.code) return
    setKnown((k) => ({ ...k, [hit.code]: hit.description || '' }))
    if (single) {
      onChange([hit.code])
      setOpen(false)
      addRef.current?.focus()
      return
    }
    onChange(toggleCode(codes, hit.code))
  }

  return (
    <div className="bncc-picker" ref={ref}>
      {/* A caixa toda abre a busca, como no plano de aula; o + é o controle de teclado. */}
      <div className="bncc-picker__panel" onClick={() => setOpen((o) => !o)}>
        <ul className="bncc-picker__list" aria-labelledby={labelledBy}>
          {codes.length === 0 && <li className="bncc-picker__empty">Nenhuma habilidade selecionada</li>}
          {codes.map((code) => (
            <li key={code} className="bncc-picker__item">
              <span className="bncc-picker__text" title={textOf(code) || code}>
                <strong>{code}</strong>
                {textOf(code) ? ` ${textOf(code)}` : ''}
              </span>
              <button
                type="button"
                className="bncc-picker__remove"
                aria-label={`Remover ${code}`}
                onClick={(e) => {
                  e.stopPropagation()
                  onChange(codes.filter((c) => c !== code))
                }}
              >
                <IconTrash />
              </button>
            </li>
          ))}
        </ul>
        <button
          type="button"
          ref={addRef}
          className="bncc-picker__add"
          aria-label="Adicionar habilidade BNCC"
          aria-expanded={open}
          aria-controls={open ? listId : undefined}
          onClick={(e) => {
            e.stopPropagation()
            setOpen((o) => !o)
          }}
        >
          <IconPlus />
        </button>
      </div>
      {open && (
        <div
          className="bncc-picker__picker"
          onKeyDown={(e) => {
            if (e.key === 'Escape') {
              e.stopPropagation()
              setOpen(false)
            }
          }}
        >
          <input
            className="input bncc-picker__search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={ready ? 'Buscar por código ou palavra-chave…' : 'Informe a disciplina e a série para buscar'}
            aria-label="Buscar habilidade BNCC"
            disabled={!ready}
            autoFocus
          />
          {ready && stageOfGrade(grade) === 'EI' && (
            <span className="bncc-picker__scope">
              Educação Infantil: todos os objetivos da etapa, começando pelo grupo etário da série.
            </span>
          )}
          {loading && <span className="bncc-picker__loading">Buscando…</span>}
          <ul className="bncc-picker__hits" id={listId}>
            {hits.length === 0 && !loading && !outside && (
              <li className="bncc-picker__hits-empty">
                {ready ? 'Nenhuma habilidade neste recorte.' : 'A lista aparece quando a disciplina e a série estiverem preenchidas.'}
              </li>
            )}
            {hits.map((hit) => {
              const on = codes.includes(hit.code)
              return (
                <li key={hit.code}>
                  <button
                    type="button"
                    className={`bncc-picker__hit${on ? ' bncc-picker__hit--on' : ''}`}
                    aria-pressed={on}
                    onClick={() => toggle(hit)}
                  >
                    <span className="bncc-picker__check" aria-hidden="true">{on ? '✓' : ''}</span>
                    <span className="bncc-picker__hit-text">
                      <strong>{hit.code}</strong>
                      <span>{hit.description}</span>
                    </span>
                  </button>
                </li>
              )
            })}
            {outside?.skill && (
              <li className="bncc-picker__outside">
                <span className="bncc-picker__outside-note">Fora de {subject} · {grade}</span>
                <button
                  type="button"
                  className={`bncc-picker__hit${codes.includes(outside.code) ? ' bncc-picker__hit--on' : ''}`}
                  aria-pressed={codes.includes(outside.code)}
                  onClick={() => toggle(outside.skill)}
                >
                  <span className="bncc-picker__check" aria-hidden="true">{codes.includes(outside.code) ? '✓' : ''}</span>
                  <span className="bncc-picker__hit-text">
                    <strong>{codes.includes(outside.code) ? `${outside.code} vinculada` : `Vincular ${outside.code} mesmo assim`}</strong>
                    <span>{outside.skill.description}</span>
                  </span>
                </button>
              </li>
            )}
            {outside && !outside.skill && (
              <li className="bncc-picker__hits-empty">{outside.code} não existe na BNCC. Confira o código.</li>
            )}
          </ul>
        </div>
      )}
    </div>
  )
}
