import { useEffect, useRef, useState } from 'react'

import { dayLabel, formatCount, formatPercent, niceTicks } from './format.js'

/** Largura do contêiner, para o SVG desenhar em pixels reais (texto sem distorção). */
function useWidth() {
  const ref = useRef(null)
  const [width, setWidth] = useState(0)
  useEffect(() => {
    if (!ref.current) return undefined
    const ro = new ResizeObserver(([entry]) => setWidth(Math.floor(entry.contentRect.width)))
    ro.observe(ref.current)
    return () => ro.disconnect()
  }, [])
  return [ref, width]
}

/**
 * Colunas por dia, uma série (sem legenda: o título diz o que é). Colunas de
 * até 24px, ponta arredondada de 4px e base reta, 2px de folga entre vizinhas,
 * grade fina, rótulo só no máximo. Dica no hover e no foco do teclado.
 */
export function DailyColumns({ data, unit, label }) {
  const [ref, width] = useWidth()
  const [active, setActive] = useState(null)
  const height = 200
  const m = { top: 20, right: 8, bottom: 24, left: 36 }
  const max = Math.max(0, ...data.map((d) => d.count))
  const ticks = niceTicks(max)
  const top = ticks[ticks.length - 1]
  const plotW = Math.max(0, width - m.left - m.right)
  const plotH = height - m.top - m.bottom
  const band = data.length ? plotW / data.length : 0
  const barW = Math.max(2, Math.min(24, band - 2))
  const y = (v) => m.top + plotH - (v / top) * plotH
  const maxIndex = max > 0 ? data.findLastIndex((d) => d.count === max) : -1
  const labelEvery = width < 480 ? 10 : 5

  return (
    <div className="bo__chart" ref={ref}>
      {width > 0 && (
        <svg width={width} height={height} role="group" aria-label={label}>
          {ticks.map((t) => (
            <g key={t}>
              <line x1={m.left} x2={width - m.right} y1={y(t)} y2={y(t)} className="bo__grid-line" />
              <text x={m.left - 8} y={y(t)} dy="0.32em" textAnchor="end" className="bo__axis">
                {formatCount(t)}
              </text>
            </g>
          ))}
          {data.map((d, i) => {
            const x = m.left + i * band
            const h = Math.max(0, y(0) - y(d.count))
            const bx = x + (band - barW) / 2
            const r = Math.min(4, h)
            return (
              <g key={d.day}>
                {h > 0 && (
                  <path
                    className={`bo__bar${active === i ? ' bo__bar--active' : ''}`}
                    d={`M${bx},${y(0)} V${y(0) - h + r} Q${bx},${y(0) - h} ${bx + r},${y(0) - h} H${bx + barW - r} Q${bx + barW},${y(0) - h} ${bx + barW},${y(0) - h + r} V${y(0)} Z`}
                  />
                )}
                {i === maxIndex && (
                  <text x={bx + barW / 2} y={y(d.count) - 6} textAnchor="middle" className="bo__value">
                    {formatCount(d.count)}
                  </text>
                )}
                {(i % labelEvery === 0 || i === data.length - 1) && (
                  <text x={x + band / 2} y={height - 6} textAnchor="middle" className="bo__axis">
                    {dayLabel(d.day)}
                  </text>
                )}
                <rect
                  x={x}
                  y={m.top}
                  width={band}
                  height={plotH}
                  fill="transparent"
                  tabIndex={0}
                  role="img"
                  aria-label={`${dayLabel(d.day)}: ${formatCount(d.count)} ${unit}`}
                  onMouseEnter={() => setActive(i)}
                  onMouseLeave={() => setActive(null)}
                  onFocus={() => setActive(i)}
                  onBlur={() => setActive(null)}
                  className="bo__hit"
                />
              </g>
            )
          })}
          <line x1={m.left} x2={width - m.right} y1={y(0)} y2={y(0)} className="bo__baseline" />
        </svg>
      )}
      {active !== null && width > 0 && (
        <div
          className="bo__chart-tip"
          style={{ left: Math.min(width - 140, Math.max(0, m.left + active * band + band / 2 - 70)), top: 0 }}
          role="status"
        >
          <strong>{dayLabel(data[active].day)}</strong> · {formatCount(data[active].count)} {unit}
        </div>
      )}
    </div>
  )
}

/**
 * Barras horizontais de 0 a 100% (ativação por escola), uma série. Valor na
 * ponta, linha de referência fina, dica com o detalhe no hover e no foco.
 */
export function RateBars({ items, reference, referenceLabel, label }) {
  const [active, setActive] = useState(null)
  return (
    <div className="bo__ratebars" role="group" aria-label={label}>
      {items.map((it, i) => (
        <div
          key={it.id}
          className={`bo__ratebar${active === i ? ' bo__ratebar--active' : ''}`}
          tabIndex={0}
          role="img"
          aria-label={`${it.name}: ${formatPercent(it.rate)} (${it.detail})`}
          onMouseEnter={() => setActive(i)}
          onMouseLeave={() => setActive(null)}
          onFocus={() => setActive(i)}
          onBlur={() => setActive(null)}
        >
          <span className="bo__ratebar-name">{it.name}</span>
          <span className="bo__ratebar-track">
            {it.rate > 0 && <span className="bo__ratebar-fill" style={{ width: `${it.rate * 100}%` }} />}
            <span className="bo__ratebar-ref" style={{ left: `${reference * 100}%` }} aria-hidden="true" />
            <span className="bo__ratebar-value" style={{ left: `${it.rate * 100}%` }}>
              {formatPercent(it.rate)}
            </span>
          </span>
          {active === i && (
            <span className="bo__chart-tip bo__chart-tip--row" role="status">
              {it.detail}
            </span>
          )}
        </div>
      ))}
      <div className="bo__ratebar-legend">
        <span className="bo__ratebar-reflegend" aria-hidden="true" /> {referenceLabel}
      </div>
    </div>
  )
}
