import { useEffect, useRef, useState } from 'react'

import { chartRuns, chartScale, shortPeriod, spread } from '../../lib/classEvolution.js'
import { score } from '../../lib/management.js'
import { studentsCount } from '../../lib/pendingInterventions.js'

const HEIGHT = 200
const LABEL = 52
// Folga para o número do topo da escala.
const PAD = 8

/**
 * A média de cada turma em cada período. Cada ponto é roxo na média mínima e vermelho
 * abaixo dela; o nome vai ao lado do último ponto, porque a cor não diz a
 * turma. A tabela embaixo tem os mesmos números.
 */
export default function HistoryChart({ data, s }) {
  const box = useRef(null)
  const [width, setWidth] = useState(640)
  useEffect(() => {
    const watch = new ResizeObserver(([e]) => setWidth(e.contentRect.width))
    watch.observe(box.current)
    return () => watch.disconnect()
  }, [])
  const small = width < 520
  const { lo, hi, y } = chartScale(s.drawn, data.min_grade)
  const top = (v) => PAD + (y(v) / 100) * (HEIGHT - PAD)
  const left = 24
  const right = small ? 92 : 132
  const step = (width - left - right) / data.periods.length
  // O último período com nota encosta no espaço dos rótulos.
  const x = (i) => left + step * (i + 0.5) + (small ? 0 : step * 0.25)
  const labelTop = spread(s.drawn.map((r) => top(r.average) - 12), small ? 36 : LABEL, HEIGHT - 20)
  const min = score(data.min_grade)
  const ticks = Array.from({ length: hi - lo + 1 }, (_, k) => lo + k)
  return (
    <figure className="hs-chart">
      <figcaption className="ov-key">
        {s.drawn.map((r) => <span key={r.id}><i className={r.low ? 'hs-fill--low' : 'hs-fill--ok'} />{r.name}</span>)}
        <span><i className="hs-dash" />Média mínima ({min})</span>
      </figcaption>
      <div ref={box} className="hs-plot" data-testid="history-chart">
        <svg width={width} height={HEIGHT + 24} aria-hidden="true">
          {ticks.map((t) => <text key={t} className="hs-tick" x="0" y={top(t) + 4}>{t}</text>)}
          <line className="hs-axis" x1={left} x2={width} y1={HEIGHT} y2={HEIGHT} />
          <line className="hs-min" x1={left} x2={width} y1={top(data.min_grade)} y2={top(data.min_grade)} />
          <line className="hs-now" x1={x(s.at)} x2={x(s.at)} y1={top(hi)} y2={HEIGHT} />
          {s.drawn.map((r) => chartRuns(r.points).map((run) => (
            <polyline key={`${r.id}|${run[0].i}`} className={`hs-line${r.low ? ' hs-line--low' : ''}`} points={run.map((p) => `${x(p.i)},${top(p.average)}`).join(' ')} />
          )))}
          {s.drawn.map((r) => r.points.map((p, i) => p.average !== null && (
            <circle key={`${r.id}|${p.period_id}`} className={`hs-dot${p.average < data.min_grade ? ' hs-dot--low' : ''}`} cx={x(i)} cy={top(p.average)} r="5">
              <title>{`${r.name}, ${p.name}: ${score(p.average)} (${studentsCount(p.students)})`}</title>
            </circle>
          )))}
          {data.periods.map((p, i) => <text key={p.id} className="hs-period" x={x(i)} y={HEIGHT + 20}>{small ? shortPeriod(p.name) : p.name}</text>)}
        </svg>
        <span className="hs-min__text" style={{ left, top: top(data.min_grade) - 20 }}>{small ? `Mínima ${min}` : `Média mínima da escola (${min})`}</span>
        {data.periods.map((p, i) => data.overall[i].average === null && (
          <span key={p.id} className="hs-none" style={{ left: x(i), top: HEIGHT - 44 }}>—<small>{small ? 'Sem' : p.future ? 'Não começou' : 'Sem dados'}{small && <br />}{small && 'dados'}</small></span>
        ))}
        {s.drawn.map((r, k) => (
          <span key={r.id} className={`hs-label${r.low ? ' ov-text--bad' : ''}`} style={{ left: x(s.at) + 14, top: labelTop[k] }}>
            <b>{r.name}: {score(r.average)}</b>
            {!small && <small>({studentsCount(r.students)}){r.low && <em> Abaixo da mínima</em>}</small>}
          </span>
        ))}
      </div>
      {s.hidden > 0 && <p className="hs-note">As {s.drawn.length} menores médias. Para ver outra turma, use o filtro.</p>}
    </figure>
  )
}
