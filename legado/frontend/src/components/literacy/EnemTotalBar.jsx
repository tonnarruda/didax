import { enemTotal } from '../../lib/correctionQueue.js'

/**
 * Total da matriz ENEM enquanto o professor escolhe os níveis (0 a 1.000). É a
 * conta da tela; a nota que vale é a do servidor, pela mesma matriz.
 */
export default function EnemTotalBar({ rubric, levels }) {
  const t = enemTotal(rubric, levels)
  const missing = t.count - t.chosen
  return (
    <p className="enem-total-bar" aria-live="polite">
      <span className="enem-total-bar__value">
        {t.total} <span className="enem-total-bar__max">/ {t.max.toLocaleString('pt-BR')}</span>
      </span>
      <span className="enem-total-bar__note">
        {missing > 0 ? `Total parcial: ${missing === 1 ? 'falta 1 competência' : `faltam ${missing} competências`}. ` : 'Total estimado. '}
        Estimativa DIDAX, não é a nota oficial do Inep.
      </span>
    </p>
  )
}
