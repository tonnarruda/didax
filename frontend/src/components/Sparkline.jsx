/**
 * Mini gráfico de tendência dos cards de analytics.
 * Desenha a linha com a seta na ponta, como no mockup.
 */
export default function Sparkline({ serie = [], tone = 'positive' }) {
  const W = 74
  const H = 40
  const max = Math.max(...serie)
  const min = Math.min(...serie)
  const span = max - min || 1

  const pontos = serie.map((v, i) => [
    (i / (serie.length - 1)) * (W - 8) + 2,
    H - 8 - ((v - min) / span) * (H - 16),
  ])

  const d = pontos
    .map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${x.toFixed(1)} ${y.toFixed(1)}`)
    .join(' ')

  const [px, py] = pontos[pontos.length - 1]
  const [ax, ay] = pontos[pontos.length - 2]
  const ang = Math.atan2(py - ay, px - ax)
  const len = 7
  const spread = 0.62
  const arrow = `M${(px - len * Math.cos(ang - spread)).toFixed(1)} ${(
    py -
    len * Math.sin(ang - spread)
  ).toFixed(1)} L${px.toFixed(1)} ${py.toFixed(1)} L${(
    px -
    len * Math.cos(ang + spread)
  ).toFixed(1)} ${(py - len * Math.sin(ang + spread)).toFixed(1)}`

  const cor = tone === 'negative' ? 'var(--negative)' : 'var(--positive)'

  return (
    <svg
      className="sparkline"
      viewBox={`0 0 ${W} ${H}`}
      fill="none"
      stroke={cor}
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={d} />
      <path d={arrow} />
    </svg>
  )
}
