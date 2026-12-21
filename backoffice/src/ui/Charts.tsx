/**
 * Gráficos simples em SVG, sem biblioteca. Cores da escala violeta dos
 * tokens (--chart-level-*). Cada gráfico tem tabela de dados para leitor de tela.
 */
export interface SeriesPoint {
  label: string
  value: number
}

function maxOf(values: number[]): number {
  const m = Math.max(0, ...values)
  return m === 0 ? 1 : m
}

export function ColumnChart({ title, points, format, secondary, secondaryLabel, primaryLabel }: {
  title: string
  points: SeriesPoint[]
  format: (v: number) => string
  /** Segunda série (ex.: custo contra receita), mesma escala. */
  secondary?: SeriesPoint[]
  primaryLabel?: string
  secondaryLabel?: string
}) {
  const all = [...points.map((p) => p.value), ...(secondary ?? []).map((p) => p.value)]
  const max = maxOf(all)
  const w = 640
  const h = 180
  const pad = 24
  const slot = (w - pad) / Math.max(points.length, 1)
  const barW = secondary ? Math.max(4, slot * 0.32) : Math.max(6, slot * 0.6)
  return (
    <figure className="chart">
      <figcaption className="chart__title">{title}</figcaption>
      {secondary && (
        <div className="chart__legend">
          <span className="legend legend--1">{primaryLabel}</span>
          <span className="legend legend--2">{secondaryLabel}</span>
        </div>
      )}
      <svg viewBox={`0 0 ${w} ${h + 20}`} className="chart__svg" role="img" aria-label={title} preserveAspectRatio="none">
        <line x1={pad} x2={w} y1={h} y2={h} className="chart__axis" />
        {points.map((p, i) => {
          const x = pad + i * slot + (slot - (secondary ? barW * 2 + 2 : barW)) / 2
          const bh = (p.value / max) * (h - 8)
          const s = secondary?.[i]
          const sh = s ? (s.value / max) * (h - 8) : 0
          return (
            <g key={p.label}>
              <rect x={x} y={h - bh} width={barW} height={bh} rx={2} className="chart__bar">
                <title>{`${p.label}: ${format(p.value)}`}</title>
              </rect>
              {s && (
                <rect x={x + barW + 2} y={h - sh} width={barW} height={sh} rx={2} className="chart__bar chart__bar--2">
                  <title>{`${s.label}: ${format(s.value)}`}</title>
                </rect>
              )}
              {(points.length <= 12 || i % 2 === 0) && (
                <text x={pad + i * slot + slot / 2} y={h + 14} textAnchor="middle" className="chart__tick">
                  {p.label}
                </text>
              )}
            </g>
          )
        })}
      </svg>
      <table className="sr-only">
        <caption>{title}</caption>
        <tbody>
          {points.map((p, i) => (
            <tr key={p.label}>
              <th>{p.label}</th>
              <td>{format(p.value)}</td>
              {secondary && <td>{format(secondary[i]?.value ?? 0)}</td>}
            </tr>
          ))}
        </tbody>
      </table>
    </figure>
  )
}

/** Ranking horizontal (ex.: funcionalidades mais usadas). */
export function BarList({ title, items, format }: { title: string; items: { label: string; value: number; extra?: string }[]; format: (v: number) => string }) {
  const max = maxOf(items.map((i) => i.value))
  return (
    <figure className="chart">
      <figcaption className="chart__title">{title}</figcaption>
      <ul className="barlist">
        {items.map((i) => (
          <li key={i.label} className="barlist__row">
            <span className="barlist__label">
              {i.label}
              {i.extra && <small> · {i.extra}</small>}
            </span>
            <span className="barlist__track" aria-hidden>
              <span className="barlist__fill" style={{ width: `${(i.value / max) * 100}%` }} />
            </span>
            <span className="barlist__value">{format(i.value)}</span>
          </li>
        ))}
      </ul>
    </figure>
  )
}

/** Medidor 0–100 (licença, limite). */
export function Meter({ value, label, tone }: { value: number; label: string; tone?: 'ok' | 'warn' | 'danger' }) {
  const v = Math.max(0, Math.min(100, value))
  return (
    <span className={`meter meter--${tone ?? 'ok'}`} role="meter" aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(value)} aria-label={label}>
      <span className="meter__fill" style={{ width: `${v}%` }} />
    </span>
  )
}
