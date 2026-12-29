import { useEffect, useState } from 'react'

import { getTerm, putTerm } from '../api/terms.js'
import { useAsync } from '../hooks/useAsync.js'
import { periodsProblem, presetPeriods } from '../lib/termPresets.js'
import { PanelError, PanelLoading } from './PanelState.jsx'
import { Banner, Field, Spinner } from './ui.jsx'
import './TermSettings.css'

const MAX_PERIODS = 6

/** Ano letivo da escola: períodos e mínimos do boletim (SPEC-017 BL-01, BL-02). Só coordenação. */
export default function TermSettings() {
  const { data, error, loading, reload, setData } = useAsync((signal) => getTerm(undefined, signal))
  const [form, setForm] = useState(null)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState(null)

  useEffect(() => {
    if (data) {
      setForm({
        min_grade: String(data.min_grade),
        min_attendance: String(data.min_attendance),
        periods: data.periods.map(({ name, start, end }) => ({ name, start, end })),
      })
    }
  }, [data])

  if (loading) return <section className="card module-card"><PanelLoading rows={4} /></section>
  if (error) return <section className="card module-card"><PanelError error={error} onRetry={reload} /></section>
  if (!form) return null

  const problem = periodsProblem(form.periods)
  const setPeriod = (i, patch) =>
    setForm((f) => ({ ...f, periods: f.periods.map((p, idx) => (idx === i ? { ...p, ...patch } : p)) }))

  async function save(e) {
    e.preventDefault()
    if (problem) return
    setBusy(true)
    setFeedback(null)
    try {
      const saved = await putTerm(data.year, {
        periods: form.periods,
        min_grade: Number(String(form.min_grade).replace(',', '.')),
        min_attendance: Number(String(form.min_attendance).replace(',', '.')),
      })
      setData(saved)
      setFeedback({ tone: 'success', text: 'Ano letivo salvo.' })
    } catch (err) {
      setFeedback({ tone: 'error', text: err.userMessage || err.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="card module-card term-settings" onSubmit={save} noValidate>
      <header className="term-settings__head">
        <h2 className="term-settings__title">Ano letivo {data.year}</h2>
        {!data.custom && <span className="chip chip--neutral">Padrão do Didax</span>}
      </header>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

      <section className="term-settings__group" aria-labelledby="term-approval">
        <div>
          <h3 id="term-approval" className="term-settings__subtitle">Aprovação</h3>
          <p className="term-settings__hint">O boletim marca quem ficou abaixo destes mínimos. A média mínima também é o corte de “alunos abaixo da média mínima” nos painéis e relatórios.</p>
        </div>
        <div className="term-settings__mins">
          <Field label="Média mínima" htmlFor="term-min-grade" hint="De 0 a 10.">
            <input id="term-min-grade" className="module-input" inputMode="decimal" value={form.min_grade}
              onChange={(e) => setForm((f) => ({ ...f, min_grade: e.target.value }))} required />
          </Field>
          <Field label="Frequência mínima (%)" htmlFor="term-min-att" hint="A LDB exige 75%.">
            <input id="term-min-att" className="module-input" inputMode="decimal" value={form.min_attendance}
              onChange={(e) => setForm((f) => ({ ...f, min_attendance: e.target.value }))} required />
          </Field>
        </div>
      </section>

      <section className="term-settings__group" aria-labelledby="term-periods">
        <div className="term-settings__grouphead">
          <div>
            <h3 id="term-periods" className="term-settings__subtitle">Períodos do boletim</h3>
            <p className="term-settings__hint">Cada avaliação entra no período escolhido pelo professor.</p>
          </div>
          <div className="term-settings__presets" role="group" aria-label="Preencher com um modelo">
            <span>Modelo:</span>
            <button type="button" className="btn btn--ghost btn--sm" onClick={() => setForm((f) => ({ ...f, periods: presetPeriods('bimestre', data.year) }))}>4 bimestres</button>
            <button type="button" className="btn btn--ghost btn--sm" onClick={() => setForm((f) => ({ ...f, periods: presetPeriods('trimestre', data.year) }))}>3 trimestres</button>
          </div>
        </div>

        <div className="term-settings__table">
          <div className="term-settings__row term-settings__row--head" aria-hidden="true">
            <span>Período</span>
            <span>Início</span>
            <span>Fim</span>
            <span />
          </div>
          <ol className="term-settings__periods">
            {form.periods.map((p, i) => (
              <li key={i} className="term-settings__row">
                <div className="term-settings__cell">
                  <label className="term-settings__cell-label" htmlFor={`term-p${i}-name`}>Nome<span className="term-settings__sr"> do {i + 1}º período</span></label>
                  <input id={`term-p${i}-name`} className="module-input" value={p.name} onChange={(e) => setPeriod(i, { name: e.target.value })} required />
                </div>
                <div className="term-settings__cell">
                  <label className="term-settings__cell-label" htmlFor={`term-p${i}-start`}>Início<span className="term-settings__sr"> de {p.name || `${i + 1}º período`}</span></label>
                  <input id={`term-p${i}-start`} type="date" className="module-input" value={p.start} onChange={(e) => setPeriod(i, { start: e.target.value })} required />
                </div>
                <div className="term-settings__cell">
                  <label className="term-settings__cell-label" htmlFor={`term-p${i}-end`}>Fim<span className="term-settings__sr"> de {p.name || `${i + 1}º período`}</span></label>
                  <input id={`term-p${i}-end`} type="date" className="module-input" value={p.end} onChange={(e) => setPeriod(i, { end: e.target.value })} required />
                </div>
                <button type="button" className="term-settings__remove" aria-label={`Remover ${p.name || 'período'}`}
                  title={form.periods.length === 1 ? 'O ano letivo precisa de pelo menos um período' : `Remover ${p.name || 'período'}`}
                  disabled={form.periods.length === 1}
                  onClick={() => setForm((f) => ({ ...f, periods: f.periods.filter((_, idx) => idx !== i) }))}>
                  <span aria-hidden="true">×</span>
                  <span className="term-settings__remove-text">Remover</span>
                </button>
              </li>
            ))}
          </ol>
        </div>
        {form.periods.length < MAX_PERIODS && (
          <div>
            <button type="button" className="btn btn--ghost btn--sm term-settings__add"
              onClick={() => setForm((f) => ({ ...f, periods: [...f.periods, { name: `${f.periods.length + 1}º período`, start: '', end: '' }] }))}>
              + Adicionar período
            </button>
          </div>
        )}
        {problem && <p className="term-settings__problem" role="alert">{problem}</p>}
      </section>

      <div className="term-settings__actions">
        <button type="submit" className="btn btn--primary" disabled={busy || Boolean(problem)}>
          {busy ? <Spinner /> : null} Salvar ano letivo
        </button>
      </div>
    </form>
  )
}
