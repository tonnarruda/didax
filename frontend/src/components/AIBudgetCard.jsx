import { getAIBudget } from '../api/aiBudget.js'
import { useAsync } from '../hooks/useAsync.js'
import { aiBudgetView } from '../lib/aiBudget.js'
import { Banner } from './ui.jsx'
import './AIBudgetCard.css'

/**
 * Franquia IA neste mês (DIDAX-COM-003 §6), no padrão que a gestão já conhece
 * da franquia de internet do celular: anel com o que resta, data de renovação
 * e, se o ritmo esgota antes, quando acaba. Só para a gestão; sem franquia,
 * sem permissão ou com erro, o cartão não aparece (não é o assunto da tela).
 */
export default function AIBudgetCard() {
  const { data, error } = useAsync((signal) => getAIBudget(signal))
  if (error) return null
  const view = aiBudgetView(data)
  if (!view) return null

  return (
    <section className={`card ai-budget ai-budget--${view.tone}`} aria-labelledby="ai-budget-title">
      <div className="ai-budget__main">
        <div
          className="ai-budget__ring"
          role="meter"
          aria-label="Franquia de IA disponível no mês"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={view.left}
          aria-valuetext={view.label}
        >
          <svg viewBox="0 0 88 88" aria-hidden="true" focusable="false">
            <circle className="ai-budget__ring-track" cx="44" cy="44" r="38" pathLength="100" />
            {view.left > 0 && (
              <circle
                className="ai-budget__ring-fill"
                cx="44"
                cy="44"
                r="38"
                pathLength="100"
                strokeDasharray={`${view.left} 100`}
              />
            )}
          </svg>
          <span className="ai-budget__value" aria-hidden="true">
            <strong>{view.value}</strong>
            <span>disponível</span>
          </span>
        </div>
        <div className="ai-budget__text">
          <h2 id="ai-budget-title" className="ai-budget__title">Franquia IA neste mês</h2>
          <p className="ai-budget__renews">
            {view.renews}
            {view.countdown && <span className="ai-budget__countdown"> · {view.countdown}</span>}
          </p>
          {view.forecast && <p className="ai-budget__forecast">{view.forecast}</p>}
        </div>
      </div>
      {view.alert && <Banner tone={view.level === 'exhausted' ? 'error' : 'warning'} autoCloseMs={0}>{view.alert}</Banner>}
    </section>
  )
}
