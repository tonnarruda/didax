import { useEffect, useRef, useState } from 'react'

import { dayLabel, formatCount, formatPercent, niceTicks, pieSlices } from './format.js'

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
export function DailyColumns({
  data,
  unit,
  label,
  getValue = (d) => d.count,
  format = formatCount,
  tickFormat = formatCount,
  axisWidth = 36,
}) {
  const [ref, width] = useWidth()
  const [active, setActive] = useState(null)
  const height = 200
  // axisWidth: espaço dos rótulos do eixo; valores em dólar pedem mais que contagens.
  const m = { top: 20, right: 8, bottom: 24, left: axisWidth }
  const max = Math.max(0, ...data.map(getValue))
  const ticks = niceTicks(max)
  const top = ticks[ticks.length - 1]
  const plotW = Math.max(0, width - m.left - m.right)
  const plotH = height - m.top - m.bottom
  const band = data.length ? plotW / data.length : 0
  const barW = Math.max(2, Math.min(24, band - 2))
  const y = (v) => m.top + plotH - (v / top) * plotH
  const maxIndex = max > 0 ? data.findLastIndex((d) => getValue(d) === max) : -1
  const labelEvery = width < 480 ? 10 : 5

  return (
    <div className="bo__chart" ref={ref}>
      {width > 0 && (
        <svg width={width} height={height} role="group" aria-label={label}>
          {ticks.map((t) => (
            <g key={t}>
              <line x1={m.left} x2={width - m.right} y1={y(t)} y2={y(t)} className="bo__grid-line" />
              <text x={m.left - 8} y={y(t)} dy="0.32em" textAnchor="end" className="bo__axis">
                {tickFormat(t)}
              </text>
            </g>
          ))}
          {data.map((d, i) => {
            const x = m.left + i * band
            const h = Math.max(0, y(0) - y(getValue(d)))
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
                  <text x={bx + barW / 2} y={y(getValue(d)) - 6} textAnchor="middle" className="bo__value">
                    {format(getValue(d))}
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
                  aria-label={`${dayLabel(d.day)}: ${format(getValue(d))}${unit ? ` ${unit}` : ''}`}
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
          <strong>{dayLabel(data[active].day)}</strong> · {format(getValue(data[active]))}
          {unit ? ` ${unit}` : ''}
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

/**
 * Ranking em barras horizontais, uma série (sem legenda: o título diz o que
 * é). Barra proporcional ao maior valor, valor na ponta, dica com o detalhe
 * no hover e no foco do teclado. A ordem vem pronta de quem chama.
 */
export function RankBars({ items, label }) {
  const [active, setActive] = useState(null)
  const max = Math.max(0, ...items.map((it) => it.value))
  return (
    <div className="bo__ratebars bo__ratebars--rank" role="group" aria-label={label}>
      {items.map((it, i) => {
        const pct = max > 0 ? (it.value / max) * 100 : 0
        return (
          <div
            key={it.id}
            className={`bo__ratebar${active === i ? ' bo__ratebar--active' : ''}`}
            tabIndex={0}
            role="img"
            aria-label={`${it.name}: ${it.valueLabel}${it.detail ? ` (${it.detail})` : ''}`}
            onMouseEnter={() => setActive(i)}
            onMouseLeave={() => setActive(null)}
            onFocus={() => setActive(i)}
            onBlur={() => setActive(null)}
          >
            <span className="bo__ratebar-name" title={it.name}>
              {it.name}
            </span>
            <span className="bo__ratebar-track">
              {pct > 0 && <span className="bo__ratebar-fill" style={{ width: `${pct}%` }} />}
              <span className="bo__ratebar-value" style={{ left: `${pct}%` }}>
                {it.valueLabel}
              </span>
            </span>
            {active === i && it.detail && (
              <span className="bo__chart-tip bo__chart-tip--row" role="status">
                {it.detail}
              </span>
            )}
          </div>
        )
      })}
    </div>
  )
}

/** Caminho de um setor de rosca entre os ângulos a0 e a1 (radianos, 0 = topo). */
function arcPath(cx, cy, r0, r1, a0, a1) {
  const pt = (r, a) => [cx + r * Math.sin(a), cy - r * Math.cos(a)]
  const large = a1 - a0 > Math.PI ? 1 : 0
  const [x0, y0] = pt(r1, a0)
  const [x1, y1] = pt(r1, a1)
  const [x2, y2] = pt(r0, a1)
  const [x3, y3] = pt(r0, a0)
  return `M${x0},${y0} A${r1},${r1} 0 ${large} 1 ${x1},${y1} L${x2},${y2} A${r0},${r0} 0 ${large} 0 ${x3},${y3} Z`
}

/**
 * Rosca de parte do todo (opção à barra; a barra continua o padrão). No máximo
 * 6 fatias, o resto vira "Outras". 2px de folga entre fatias, total no centro,
 * legenda com valor e % (a identidade nunca depende só da cor) e dica no
 * hover/foco da fatia ou da linha da legenda.
 *
 * @param {{ id, name, value, valueLabel, detail }[]} items do maior para o menor
 */
export function Donut({ items, label, totalLabel, format }) {
  const [active, setActive] = useState(null)
  const slices = pieSlices(items)
  const size = 176
  const c = size / 2
  const r1 = 84
  const r0 = 54
  const gap = 2 / ((r0 + r1) / 2) // 2px de folga, medida no meio do anel
  let angle = 0
  const arcs = slices.map((sl) => {
    const sweep = sl.share * Math.PI * 2
    const a0 = angle + (slices.length > 1 ? gap / 2 : 0)
    const a1 = angle + sweep - (slices.length > 1 ? gap / 2 : 0)
    angle += sweep
    return { ...sl, a0, a1 }
  })
  const focus = active === null ? null : slices[active]
  const bind = (i) => ({
    onMouseEnter: () => setActive(i),
    onMouseLeave: () => setActive(null),
    onFocus: () => setActive(i),
    onBlur: () => setActive(null),
  })
  const detailOf = (sl) =>
    sl.others ? sl.others.map((o) => `${o.name}: ${format(o.value)}`).join(' · ') : sl.detail

  return (
    <div className="bo__donut" role="group" aria-label={label}>
      <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} className="bo__donut-svg" role="presentation">
        {arcs.map((a, i) =>
          slices.length === 1 ? (
            <circle
              key={a.id}
              cx={c}
              cy={c}
              r={(r0 + r1) / 2}
              strokeWidth={r1 - r0}
              className={`bo__slice bo__slice--${a.slot}${active === i ? ' bo__slice--active' : ''}`}
              fill="none"
              tabIndex={0}
              role="img"
              aria-label={`${a.name}: ${a.valueLabel ?? format(a.value)} (${formatPercent(a.share)})`}
              {...bind(i)}
            />
          ) : (
            <path
              key={a.id}
              d={arcPath(c, c, active === i ? r0 - 2 : r0, active === i ? r1 + 3 : r1, a.a0, a.a1)}
              className={`bo__slice bo__slice--${a.slot}${active === i ? ' bo__slice--active' : ''}`}
              tabIndex={0}
              role="img"
              aria-label={`${a.name}: ${a.valueLabel ?? format(a.value)} (${formatPercent(a.share)})`}
              {...bind(i)}
            />
          ),
        )}
        <text x={c} y={c - 4} textAnchor="middle" className="bo__donut-total">
          {focus ? formatPercent(focus.share) : totalLabel}
        </text>
        <text x={c} y={c + 14} textAnchor="middle" className="bo__axis">
          {focus ? 'do total' : 'total'}
        </text>
      </svg>
      <ul className="bo__donut-legend">
        {slices.map((sl, i) => (
          <li key={sl.id} className={active === i ? 'bo__donut-row--active' : undefined} {...bind(i)}>
            <span className={`bo__swatch bo__slice--${sl.slot}`} aria-hidden="true" />
            <span className="bo__donut-name" title={sl.name}>
              {sl.name}
            </span>
            <span className="bo__donut-value">
              {format(sl.value)} · {formatPercent(sl.share)}
            </span>
          </li>
        ))}
      </ul>
      {focus && detailOf(focus) && (
        <div className="bo__chart-tip bo__donut-tip" role="status">
          <strong>{focus.name}</strong> · {detailOf(focus)}
        </div>
      )}
    </div>
  )
}

/** Seletor de visão de um bloco (Barras | Pizza | Tabela): um grupo de botões com estado. */
export function ViewSwitch({ value, options, onChange, label }) {
  return (
    <div className="bo__viewswitch" role="group" aria-label={label}>
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          className="bo__viewswitch-btn"
          aria-pressed={value === o.value}
          onClick={() => onChange(o.value)}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}
