import { useId, useState } from 'react'

import { discardSuggestion, suggestPlan } from '../../api/radar.js'
import { useAuth } from '../../hooks/useAuth.jsx'
import { planToForm } from '../../lib/radar.js'
import { IconSparkles } from '../icons/Icons.jsx'
import { Banner, Spinner } from '../ui.jsx'
import './Radar.css'

/**
 * Plano da intervenção: objetivo, estratégias, atividades e critério de
 * sucesso. A IA só preenche os campos, e só quando o professor pede: nada
 * vale antes de ele salvar. `ask` é o recorte da sugestão ({ classId, subject,
 * period, skillCodes, studentIds }).
 */
export default function PlanFields({ form, onChange, suggestionId, onSuggestion, ask, disabled = false }) {
  const ids = useId()
  const { user } = useAuth()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)
  const canAsk = user?.role === 'professor'
  const ready = ask?.classId && ask?.subject && ask.studentIds?.length > 0
  const set = (k) => (e) => onChange({ ...form, [k]: e.target.value })

  const suggest = async () => {
    setBusy(true)
    setError(null)
    try {
      const res = await suggestPlan(ask)
      // Pedir de novo descarta a anterior; se o aviso falhar, a nova já vale.
      if (suggestionId) discardSuggestion(suggestionId).catch(() => {})
      onSuggestion(res.id)
      onChange(planToForm(res.plan))
    } catch (err) {
      setError(err.userMessage || err.message)
    } finally {
      setBusy(false)
    }
  }

  const off = disabled || busy
  return (
    <div className="rd-planform" data-testid="plan-fields">
      {canAsk && (
        <div className="rd-stack">
          <div className="rd-actions">
            <button type="button" className="btn btn--ai" disabled={off || !ready} onClick={suggest} data-testid="suggest-plan">
              {busy ? <Spinner /> : <IconSparkles />} {busy ? 'Preparando a sugestão…' : suggestionId ? 'Sugerir outro plano' : 'Sugerir plano com IA'}
            </button>
          </div>
          {suggestionId && !busy && <p className="rd-muted" role="status">Sugestão da IA nos campos abaixo. Mude o que quiser: só vale quando você salvar.</p>}
        </div>
      )}
      {error && <Banner tone="error" onClose={() => setError(null)} autoCloseMs={0}>{error}</Banner>}
      <div className="pe-field">
        <label className="pe-field__label" htmlFor={`${ids}-goal`}>Objetivo</label>
        <textarea id={`${ids}-goal`} className="pe-textarea" rows="2" maxLength={300} value={form.objective} onChange={set('objective')} disabled={off} />
      </div>
      <div className="pe-field">
        <label className="pe-field__label" htmlFor={`${ids}-how`}>Estratégias</label>
        <textarea id={`${ids}-how`} className="pe-textarea" rows="3" value={form.strategies} onChange={set('strategies')} disabled={off} aria-describedby={`${ids}-how-hint`} />
        <p className="pe-field__hint" id={`${ids}-how-hint`}>Uma por linha.</p>
      </div>
      <div className="pe-field">
        <label className="pe-field__label" htmlFor={`${ids}-acts`}>Atividades</label>
        <textarea id={`${ids}-acts`} className="pe-textarea" rows="3" value={form.activities} onChange={set('activities')} disabled={off} aria-describedby={`${ids}-acts-hint`} />
        <p className="pe-field__hint" id={`${ids}-acts-hint`}>Uma por linha.</p>
      </div>
      <div className="pe-field">
        <label className="pe-field__label" htmlFor={`${ids}-done`}>Como saber que deu certo</label>
        <textarea id={`${ids}-done`} className="pe-textarea" rows="2" maxLength={300} value={form.success_criteria} onChange={set('success_criteria')} disabled={off} />
      </div>
    </div>
  )
}

/** O plano salvo, para ler. */
export function PlanView({ plan }) {
  const list = (items) => <ul>{items.map((x, i) => <li key={i}>{x}</li>)}</ul>
  return (
    <dl className="rd-plan" data-testid="plan-view">
      {plan.objective && <><dt>Objetivo</dt><dd>{plan.objective}</dd></>}
      {plan.strategies?.length > 0 && <><dt>Estratégias</dt><dd>{list(plan.strategies)}</dd></>}
      {plan.activities?.length > 0 && <><dt>Atividades</dt><dd>{list(plan.activities)}</dd></>}
      {plan.success_criteria && <><dt>Como saber que deu certo</dt><dd>{plan.success_criteria}</dd></>}
    </dl>
  )
}
