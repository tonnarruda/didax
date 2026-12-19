import { useEffect, useId, useRef, useState } from 'react'

import { listPlans } from '../api/lessonPlans.js'
import { MAX_PLANS, planUpdatedLabel, plansCoverageWarning, togglePlan } from '../lib/examPlans.js'
import { IconPlus, IconTrash } from './icons/Icons.jsx'

/**
 * Planos de aula como base da prova: o professor escolhe até 10 dos planos
 * dele e dos compartilhados com ele, da disciplina e da série do briefing. A
 * IA cobre o que foi ensinado neles, com ao menos uma questão por plano.
 *
 * Mesmo desenho do seletor de BNCC logo abaixo no formulário (lista com
 * lixeira + botão "+", busca com resultados marcáveis), para o professor não
 * aprender dois controles para a mesma ideia.
 */
export default function PlanSourcePicker({ subject, grade, plans = [], count, onChange }) {
  const uid = useId()
  const ref = useRef(null)
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [hits, setHits] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const ready = Boolean(subject && grade)
  const full = plans.length >= MAX_PLANS
  const warning = plansCoverageWarning(plans.length, count)

  useEffect(() => {
    if (!open) return undefined
    const onDown = (event) => {
      if (ref.current && !ref.current.contains(event.target)) setOpen(false)
    }
    // Escape fecha só a lista: sem parar o evento aqui (document), ele chega à
    // janela e o assistente da avaliação fecha inteiro, perdendo o briefing.
    const onKey = (event) => {
      if (event.key !== 'Escape') return
      event.stopPropagation()
      setOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDown)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  useEffect(() => {
    if (!open || !ready) return undefined
    const ctrl = new AbortController()
    const timer = setTimeout(
      async () => {
        setLoading(true)
        setError('')
        try {
          const res = await listPlans({ subject, grade, q: query.trim() || undefined, limit: 30 }, ctrl.signal)
          setHits(res.items ?? [])
        } catch (err) {
          if (!ctrl.signal.aborted) {
            setHits([])
            setError(err?.message || 'Não foi possível carregar seus planos.')
          }
        } finally {
          if (!ctrl.signal.aborted) setLoading(false)
        }
      },
      query.trim() ? 250 : 0,
    )
    return () => {
      clearTimeout(timer)
      ctrl.abort()
    }
  }, [open, ready, subject, grade, query])

  const selected = new Set(plans.map((p) => p.id))

  return (
    <div className="gen-exam__bncc gen-exam__plans" ref={ref}>
      <span className="gen-exam__bncc-label" id={`${uid}-label`}>
        Planos de aula <span className="ac-field__opt">opcional</span>
      </span>
      <p className="gen-exam__hint">A prova cobre o que foi trabalhado nos planos escolhidos, com ao menos uma questão de cada.</p>
      <div className="wz-bncc__panel">
        <ul className="wz-bncc__list" aria-labelledby={`${uid}-label`}>
          {plans.length === 0 && <li className="wz-bncc__empty">Nenhum plano escolhido</li>}
          {plans.map((p) => (
            <li key={p.id} className="wz-bncc__item">
              <span className="wz-bncc__text" title={p.title}>
                <strong>{p.title}</strong>
                {planUpdatedLabel(p.updated_at) && <span className="gen-exam__plan-meta"> · {planUpdatedLabel(p.updated_at)}</span>}
              </span>
              <button type="button" className="wz-bncc__remove" onClick={() => onChange(plans.filter((x) => x.id !== p.id))} aria-label={`Tirar o plano ${p.title}`}>
                <IconTrash />
              </button>
            </li>
          ))}
        </ul>
        <button
          type="button"
          className="wz-bncc__add"
          onClick={() => setOpen((v) => !v)}
          aria-label="Escolher planos de aula"
          aria-expanded={open}
          aria-controls={`${uid}-picker`}
        >
          <IconPlus />
        </button>
      </div>
      {warning && (
        <p className="gen-exam__warn" role="status">
          {warning}
        </p>
      )}
      {open && (
        <div className="wz-bncc__picker" id={`${uid}-picker`}>
          <input
            className="input wz-bncc__search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={ready ? 'Buscar pelo título do plano…' : 'Escolha a disciplina e o ano para ver seus planos'}
            aria-label="Buscar plano de aula"
            disabled={!ready}
            autoFocus
          />
          {loading && <span className="wz-bncc__loading">Buscando…</span>}
          {full && (
            <p className="wz-bncc__scope" role="status">
              Você já escolheu {MAX_PLANS} planos, o máximo por prova. Tire um para escolher outro.
            </p>
          )}
          {error ? (
            <p className="wz-bncc__hits-empty" role="alert">
              {error}
            </p>
          ) : (
            <ul className="wz-bncc__hits" aria-label="Seus planos de aula">
              {ready && !loading && hits.length === 0 && (
                <li className="wz-bncc__hits-empty">
                  {query.trim() ? 'Nenhum plano com esse título.' : `Nenhum plano de ${subject} do ${grade} ainda.`}
                </li>
              )}
              {hits.map((plan) => {
                const on = selected.has(plan.id)
                const blocked = !on && full
                const title = plan.info?.title || 'Plano sem título'
                return (
                  <li key={plan.id}>
                    <button
                      type="button"
                      className={`wz-bncc__hit${on ? ' wz-bncc__hit--on' : ''}`}
                      aria-pressed={on}
                      disabled={blocked}
                      onClick={() => onChange(togglePlan(plans, plan))}
                    >
                      <span className="wz-bncc__check">{on ? '✓' : ''}</span>
                      <span className="wz-bncc__hit-text">
                        <strong>{title}</strong>
                        <span>{[plan.kind === 'anual' ? 'Plano anual' : '', planUpdatedLabel(plan.updated_at)].filter(Boolean).join(' · ')}</span>
                      </span>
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
