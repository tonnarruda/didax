/**
 * Gráficos simples em SVG, sem biblioteca. Cores da escala violeta dos
 * tokens (--chart-level-*). Cada gráfico tem tabela de dados para leitor de tela.
 */
import { useEffect, useRef, useState } from 'react'

export interface SeriesPoint {
  label: string
  value: number
}

function maxOf(values: number[]): number {
  const m = Math.max(0, ...values)
  return m === 0 ? 1 : m
}

/** Largura real do elemento, acompanhando redimensionamentos. */
function useWidth<T extends HTMLElement>(fallback: number): [React.RefObject<T>, number] {
  const ref = useRef<T>(null)
  const [width, setWidth] = useState(fallback)
  useEffect(() => {
    const el = ref.current
    if (!el) return
    const read = () => setWidth(Math.max(240, Math.round(el.getBoundingClientRect().width) || fallback))
    read()
    if (typeof ResizeObserver === 'undefined') return
    const ro = new ResizeObserver(read)
    ro.observe(el)
    return () => ro.disconnect()
  }, [fallback])
  return [ref, width]
}

/**
 * Colunas desenhadas na largura real do contêiner (o texto nunca estica):
 * escala à esquerda com 3 linhas de grade, barras com largura máxima e valor
 * em cima de cada barra quando cabe.
 */
export function ColumnChart({ title, points, format, secondary, secondaryLabel, primaryLabel, hideTitle }: {
  title: string
  /** O cartão em volta já mostra o título: fica só para leitor de tela. */
  hideTitle?: boolean
  points: SeriesPoint[]
  format: (v: number) => string
  /** Segunda série (ex.: custo contra receita), mesma escala. */
  secondary?: SeriesPoint[]
  primaryLabel?: string
  secondaryLabel?: string
}) {
  const [ref, w] = useWidth<HTMLDivElement>(640)
  const all = [...points.map((p) => p.value), ...(secondary ?? []).map((p) => p.value)]
  const max = maxOf(all)
  const h = 200
  const top = 20 // espaço do valor acima da barra mais alta
  const bottom = 24 // rótulos do eixo x
  const left = 72 // escala
  const plotH = h - top - bottom
  const plotW = w - left - 8
  const slot = plotW / Math.max(points.length, 1)
  const maxBar = secondary ? 28 : 48
  const barW = Math.max(4, Math.min(maxBar, secondary ? slot * 0.32 : slot * 0.6))
  const groupW = secondary ? barW * 2 + 4 : barW
  const showValues = !secondary && slot >= 56
  // Rótulo do eixo x a cada `step` colunas, para não sobrepor (~56 px cada).
  const step = Math.max(1, Math.ceil(56 / Math.max(slot, 1)))
  const y = (v: number) => top + plotH - (v / max) * plotH
  return (
    <figure className="chart">
      <figcaption className={hideTitle ? 'sr-only' : 'chart__title'}>{title}</figcaption>
      {secondary && (
        <div className="chart__legend">
          <span className="legend legend--1">{primaryLabel}</span>
          <span className="legend legend--2">{secondaryLabel}</span>
        </div>
      )}
      <div ref={ref} className="chart__box">
        <svg width={w} height={h} viewBox={`0 0 ${w} ${h}`} className="chart__svg" role="img" aria-label={title}>
          {[0, 0.5, 1].map((f) => (
            <g key={f}>
              <line x1={left} x2={w - 8} y1={y(max * f)} y2={y(max * f)} className={f === 0 ? 'chart__axis' : 'chart__grid'} />
              <text x={left - 8} y={y(max * f) + 4} textAnchor="end" className="chart__tick">
                {format(max * f)}
              </text>
            </g>
          ))}
          {points.map((p, i) => {
            const cx = left + i * slot + slot / 2
            const x = cx - groupW / 2
            const s = secondary?.[i]
            return (
              <g key={p.label}>
                <rect x={x} y={y(p.value)} width={barW} height={top + plotH - y(p.value)} rx={3} className="chart__bar">
                  <title>{`${p.label}: ${format(p.value)}`}</title>
                </rect>
                {s && (
                  <rect x={x + barW + 4} y={y(s.value)} width={barW} height={top + plotH - y(s.value)} rx={3} className="chart__bar chart__bar--2">
                    <title>{`${s.label}: ${format(s.value)}`}</title>
                  </rect>
                )}
                {showValues && p.value > 0 && (
                  <text x={cx} y={y(p.value) - 6} textAnchor="middle" className="chart__value">
                    {format(p.value)}
                  </text>
                )}
                {i % step === 0 && (
                  <text x={cx} y={h - 6} textAnchor="middle" className="chart__tick">
                    {p.label}
                  </text>
                )}
              </g>
            )
          })}
        </svg>
      </div>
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
