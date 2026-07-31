import './FluencyScoreLegend.css'

const LEVELS = [
  { level: 1, label: 'Não fluente', range: '0,0 – 3,9' },
  { level: 2, label: 'Pouco fluente', range: '4,0 – 5,9' },
  { level: 3, label: 'Em desenvolvimento', range: '6,0 – 7,9' },
  { level: 4, label: 'Fluente', range: '8,0 – 10,0' },
]

/** Legenda da escala de fluência (4 níveis → nota 0–10). */
export default function FluencyScoreLegend({ highlightLevel }) {
  return (
    <div className="fluency-legend" aria-label="Legenda da pontuação de fluência">
      <p className="fluency-legend__title">Escala de pontuação</p>
      <ul className="fluency-legend__list">
        {LEVELS.map((item) => (
          <li
            key={item.level}
            className={`fluency-legend__item${highlightLevel === item.level ? ' fluency-legend__item--active' : ''}`}
          >
            <span className="fluency-legend__level">{item.level}</span>
            <span className="fluency-legend__label">{item.label}</span>
            <span className="fluency-legend__range">{item.range}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}
