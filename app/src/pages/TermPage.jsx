import { useEffect, useState } from 'react'
import { request } from '../api/client.js'
import { Banner, Loading, Spinner } from '../components/ui.jsx'
import { canOrganize } from '../lib/campus.js'

export default function TermPage({ role, support }) {
  const [term, setTerm] = useState(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const manage = canOrganize(role, support)

  useEffect(() => {
    request('/v1/terms').then(setTerm).catch((err) => setError(err.message))
  }, [])

  async function save(event) {
    event.preventDefault()
    if (!manage) return
    setBusy(true)
    try {
      const saved = await request(`/v1/terms/${term.year}`, {
        method: 'PUT',
        body: {
          ...term,
          min_grade: Number(String(term.min_grade).replace(',', '.')),
          min_attendance: Number(String(term.min_attendance).replace(',', '.')),
        },
      })
      setTerm(saved)
      setError('')
      setNotice('Ano letivo salvo.')
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  if (!term && !error) return <section className="card module-card"><Loading /></section>
  if (!term) return <Banner tone="error">{error}</Banner>

  const setPeriod = (index, patch) => {
    const periods = term.periods.map((period, i) => (i === index ? { ...period, ...patch } : period))
    setTerm({ ...term, periods })
  }

  return (
    <form className="card module-card term-settings" onSubmit={save} noValidate>
      <header className="term-settings__head">
        <h2 className="term-settings__title">Ano letivo {term.year}</h2>
      </header>
      {error ? <Banner tone="error">{error}</Banner> : null}
      {notice ? <Banner>{notice}</Banner> : null}

      <section className="term-settings__group" aria-labelledby="term-approval">
        <div>
          <h3 id="term-approval" className="term-settings__subtitle">Aprovação</h3>
          <p className="term-settings__hint">O boletim marca quem ficou abaixo destes mínimos. A média mínima também é o corte de “aluno em atenção” nos painéis e relatórios.</p>
        </div>
        <div className="term-settings__mins">
          <label className="pe-field" htmlFor="term-min-grade">
            <span className="pe-field__label">Média mínima</span>
            <input id="term-min-grade" className="module-input" inputMode="decimal" value={term.min_grade ?? ''} disabled={!manage} onChange={(e) => setTerm({ ...term, min_grade: e.target.value })} />
            <p className="pe-field__hint">De 0 a 10.</p>
          </label>
          <label className="pe-field" htmlFor="term-min-att">
            <span className="pe-field__label">Frequência mínima (%)</span>
            <input id="term-min-att" className="module-input" inputMode="decimal" value={term.min_attendance ?? ''} disabled={!manage} onChange={(e) => setTerm({ ...term, min_attendance: e.target.value })} />
            <p className="pe-field__hint">A LDB exige 75%.</p>
          </label>
        </div>
      </section>

      <section className="term-settings__group" aria-labelledby="term-periods">
        <div className="term-settings__grouphead">
          <div>
            <h3 id="term-periods" className="term-settings__subtitle">Períodos do boletim</h3>
            <p className="term-settings__hint">Cada avaliação entra no período escolhido pelo professor.</p>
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
            {(term.periods ?? []).map((period, index) => (
              <li key={period.id ?? index} className="term-settings__row">
                <div className="term-settings__cell">
                  <label className="term-settings__cell-label" htmlFor={`term-p${index}-name`}>Nome<span className="term-settings__sr"> do {index + 1}º período</span></label>
                  <input id={`term-p${index}-name`} className="module-input" value={period.name} disabled={!manage} onChange={(e) => setPeriod(index, { name: e.target.value })} required />
                </div>
                <div className="term-settings__cell">
                  <label className="term-settings__cell-label" htmlFor={`term-p${index}-start`}>Início<span className="term-settings__sr"> de {period.name || `${index + 1}º período`}</span></label>
                  <input id={`term-p${index}-start`} type="date" className="module-input" value={period.start} disabled={!manage} onChange={(e) => setPeriod(index, { start: e.target.value })} required />
                </div>
                <div className="term-settings__cell">
                  <label className="term-settings__cell-label" htmlFor={`term-p${index}-end`}>Fim<span className="term-settings__sr"> de {period.name || `${index + 1}º período`}</span></label>
                  <input id={`term-p${index}-end`} type="date" className="module-input" value={period.end} disabled={!manage} onChange={(e) => setPeriod(index, { end: e.target.value })} required />
                </div>
              </li>
            ))}
          </ol>
        </div>
      </section>

      {manage ? (
        <div className="term-settings__actions">
          <button type="submit" className="btn btn--primary" disabled={busy}>
            {busy ? <Spinner /> : null} Salvar ano letivo
          </button>
        </div>
      ) : null}
    </form>
  )
}
