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
    <form className="card module-card module-form term-settings" onSubmit={save}>
      <header className="term-settings__head">
        <h2 className="module-section-title">Ano letivo {data.year}</h2>
        {!data.custom && <span className="chip chip--neutral">Padrão do Didax</span>}
      </header>
      <p className="term-settings__hint">
        Os períodos organizam o boletim: cada avaliação entra no período escolhido pelo professor.
      </p>
      {feedback && <Banner tone={feedback.tone} onClose={() => setFeedback(null)}>{feedback.text}</Banner>}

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

      <div className="term-settings__presets">
        <span>Começar de:</span>
        <button type="button" className="btn btn--ghost" onClick={() => setForm((f) => ({ ...f, periods: presetPeriods('bimestre', data.year) }))}>4 bimestres</button>
        <button type="button" className="btn btn--ghost" onClick={() => setForm((f) => ({ ...f, periods: presetPeriods('trimestre', data.year) }))}>3 trimestres</button>
      </div>

      <ol className="term-settings__periods">
        {form.periods.map((p, i) => (
          <li key={i} className="term-settings__period">
            <Field label="Nome" htmlFor={`term-p${i}-name`}>
              <input id={`term-p${i}-name`} className="module-input" value={p.name} onChange={(e) => setPeriod(i, { name: e.target.value })} required />
            </Field>
            <Field label="Início" htmlFor={`term-p${i}-start`}>
              <input id={`term-p${i}-start`} type="date" className="module-input" value={p.start} onChange={(e) => setPeriod(i, { start: e.target.value })} required />
            </Field>
            <Field label="Fim" htmlFor={`term-p${i}-end`}>
              <input id={`term-p${i}-end`} type="date" className="module-input" value={p.end} onChange={(e) => setPeriod(i, { end: e.target.value })} required />
            </Field>
            <button type="button" className="btn btn--ghost term-settings__remove" aria-label={`Remover ${p.name || 'período'}`}
              disabled={form.periods.length === 1}
              onClick={() => setForm((f) => ({ ...f, periods: f.periods.filter((_, idx) => idx !== i) }))}>
              Remover
            </button>
          </li>
        ))}
      </ol>
      {form.periods.length < MAX_PERIODS && (
        <div>
          <button type="button" className="btn btn--ghost"
            onClick={() => setForm((f) => ({ ...f, periods: [...f.periods, { name: `${f.periods.length + 1}º período`, start: '', end: '' }] }))}>
            Adicionar período
          </button>
        </div>
      )}

      {problem && <p className="term-settings__problem" role="alert">{problem}</p>}
      <div>
        <button type="submit" className="btn btn--primary" disabled={busy || Boolean(problem)}>
          {busy ? <Spinner /> : null} Salvar ano letivo
        </button>
      </div>
    </form>
  )
}
