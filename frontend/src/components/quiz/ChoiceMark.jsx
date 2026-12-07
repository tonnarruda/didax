import { CHOICE_STYLES } from '../../lib/quiz.js'

/**
 * Marca da alternativa: forma + letra. A cor sozinha nunca identifica a
 * alternativa (daltonismo, projetor desbotado).
 */
export function ChoiceMark({ index, size = 28 }) {
  const s = CHOICE_STYLES[index] ?? CHOICE_STYLES[0]
  const half = size / 2
  let shape
  if (s.shape === 'triangle') shape = <polygon points={`${half},3 ${size - 3},${size - 4} 3,${size - 4}`} />
  else if (s.shape === 'circle') shape = <circle cx={half} cy={half} r={half - 3} />
  else if (s.shape === 'square') shape = <rect x="4" y="4" width={size - 8} height={size - 8} rx="2" />
  else {
    const pts = []
    for (let i = 0; i < 10; i++) {
      const r = i % 2 === 0 ? half - 2 : half / 2.2
      const a = (Math.PI / 5) * i - Math.PI / 2
      pts.push(`${half + r * Math.cos(a)},${half + r * Math.sin(a)}`)
    }
    shape = <polygon points={pts.join(' ')} />
  }
  return (
    <span className="quiz-mark" aria-hidden="true">
      <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} fill="currentColor">{shape}</svg>
      <span className="quiz-mark__letter">{s.letter}</span>
    </span>
  )
}

/** Nome da alternativa para leitor de tela: "Alternativa A (triângulo)". */
export function choiceLabel(index) {
  const s = CHOICE_STYLES[index] ?? CHOICE_STYLES[0]
  return `Alternativa ${s.letter} (${s.name})`
}
