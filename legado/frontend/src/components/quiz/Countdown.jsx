import { useEffect, useState } from 'react'

import { secondsLeft } from '../../lib/quiz.js'

/**
 * Contador da pergunta. O prazo é do servidor; offset corrige o relógio do
 * aparelho (princípio 1). O leitor de tela ouve só a cada 5 s e nos 3 finais,
 * para não falar a cada segundo.
 */
export default function Countdown({ deadline, offset = 0, total, big = false }) {
  const [left, setLeft] = useState(() => secondsLeft(deadline, offset))
  useEffect(() => {
    setLeft(secondsLeft(deadline, offset))
    const t = setInterval(() => setLeft(secondsLeft(deadline, offset)), 250)
    return () => clearInterval(t)
  }, [deadline, offset])
  const pct = total ? Math.max(0, Math.min(100, (left / total) * 100)) : 0
  const announce = left <= 3 || left % 5 === 0
  return (
    <div className={`quiz-countdown${big ? ' quiz-countdown--big' : ''}${left <= 5 ? ' quiz-countdown--late' : ''}`}>
      <span className="quiz-countdown__num" aria-hidden="true">{left}</span>
      <span className="sr-only" aria-live="polite">{announce ? `${left} segundos` : ''}</span>
      {total ? <span className="quiz-countdown__bar"><span style={{ width: `${pct}%` }} /></span> : null}
    </div>
  )
}
