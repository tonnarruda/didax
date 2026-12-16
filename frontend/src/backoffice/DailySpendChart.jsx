import { useId, useState } from 'react'

import { axisDays, dailyAverage, dailySeries, dailyTicks, spendBRL, tickLabel } from './aispend.js'
import { formatCount } from './format.js'
import { dayWithWeekday } from './statement.js'

const callsLabel = (n) => `${formatCount(n)} ${n === 1 ? 'chamada' : 'chamadas'}`

/**
 * Gasto de IA por dia do mês, em colunas (uma série, sem legenda). Cada coluna
 * é o alvo do ponteiro e do teclado e mostra o dia, o valor e as chamadas; a
 * linha tracejada é a média por dia. O maior dia leva o valor no topo. A
 * tabela logo abaixo tem todos os números, para quem não usa o gráfico.
 */
export default function DailySpendChart({ data }) {
  const uid = useId()
  const [active, setActive] = useState(null)
  const series = dailySeries(data)
  const max = Math.max(0, ...series.map((p) => p.cents))
  const ticks = dailyTicks(max)
  const top = ticks[ticks.length - 1]
  const pct = (cents) => (top ? (cents / top) * 100 : 0)
  const avg = dailyAverage(data)
  const peak = max > 0 ? series.find((p) => p.cents === max) : null
  const shown = new Set(axisDays(data.days_in_month))
  const shownMobile = new Set(axisDays(data.days_in_month, 10))
  const point = active === null ? null : series[active - 1]
  const used = series.filter((p) => p.calls > 0 || p.cents > 0)

  return (
    <section className="bo-section" aria-labelledby={`${uid}-title`}>
      <div className="bo-section__head">
        <h2 id={`${uid}-title`} className="bo-section__title">
          Gasto por dia
        </h2>
        <span className="bo-section__sub">
          Média de {spendBRL(avg)} por dia{data.current ? ` nos ${data.days_elapsed} dias até hoje` : ''}
        </span>
      </div>
      <div className="bo__card bo-daily">
        <div className="bo-daily__plot">
          <div className="bo-daily__grid" aria-hidden="true">
            {ticks.map((t) => (
              <div key={t} className="bo-daily__tick" style={{ bottom: `${pct(t)}%` }}>
                <span className="bo-daily__ticklabel">{tickLabel(t)}</span>
              </div>
            ))}
            {avg > 0 && (
              <div className="bo-daily__avg" style={{ bottom: `${pct(avg)}%` }}>
                <span className="bo-daily__avglabel">média {spendBRL(avg)}</span>
              </div>
            )}
          </div>
          <div className="bo-daily__cols" role="list" aria-label={`Gasto de IA por dia em ${data.period}`} onPointerLeave={() => setActive(null)}>
            {series.map((p) => {
              const label = `${dayWithWeekday(p.day)}: ${p.future ? 'ainda não chegou' : `${spendBRL(p.cents)}, ${callsLabel(p.calls)}`}`
              return (
                <div key={p.day} role="listitem" className="bo-daily__slot">
                  <button
                    type="button"
                    className={`bo-daily__hit${active === p.n ? ' is-active' : ''}`}
                    aria-label={label}
                    aria-describedby={active === p.n ? `${uid}-tip` : undefined}
                    disabled={p.future}
                    onPointerEnter={() => setActive(p.n)}
                    onFocus={() => setActive(p.n)}
                    onBlur={() => setActive(null)}
                  >
                    {p.cents > 0 && (
                      <span className="bo-daily__bar" style={{ height: `${pct(p.cents)}%` }}>
                        {peak?.n === p.n && <span className="bo-daily__peak">{spendBRL(p.cents)}</span>}
                      </span>
                    )}
                  </button>
                </div>
              )
            })}
          </div>
          {point && !point.future && (
            <div
              id={`${uid}-tip`}
              role="tooltip"
              className={`bo-daily__tip${point.n > data.days_in_month * 0.7 ? ' bo-daily__tip--left' : ''}`}
              style={{ left: `${((point.n - 0.5) / data.days_in_month) * 100}%` }}
            >
              <strong className="bo-daily__tipvalue">{spendBRL(point.cents)}</strong>
              <span>{dayWithWeekday(point.day)}</span>
              <span>{callsLabel(point.calls)}</span>
            </div>
          )}
        </div>
        <div className="bo-daily__axis" aria-hidden="true">
          {series.map((p) => (
            <span key={p.day} className={`bo-daily__day${shown.has(p.n) ? ' is-shown' : ''}${shownMobile.has(p.n) ? ' is-shown-sm' : ''}`}>
              {p.n}
            </span>
          ))}
        </div>
        <details className="bo-fold bo-daily__table">
          <summary className="bo-fold__summary">Ver os dias em tabela</summary>
          <div className="bo-fold__body">
            {used.length === 0 ? (
              <p className="bo__muted">Nenhum dia com uso.</p>
            ) : (
              <table className="bo__table" aria-label="Gasto de IA por dia">
                <thead>
                  <tr>
                    <th>Dia</th>
                    <th className="num">Chamadas</th>
                    <th className="num">Gasto</th>
                  </tr>
                </thead>
                <tbody>
                  {used.map((p) => (
                    <tr key={p.day}>
                      <td>{dayWithWeekday(p.day)}</td>
                      <td className="num">{formatCount(p.calls)}</td>
                      <td className="num">{spendBRL(p.cents)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </details>
      </div>
    </section>
  )
}
