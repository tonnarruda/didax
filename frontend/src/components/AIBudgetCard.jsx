import { getAIBudget } from '../api/aiBudget.js'
import { useAsync } from '../hooks/useAsync.js'
import { aiBudgetView } from '../lib/aiBudget.js'
import { Banner } from './ui.jsx'
import './AIBudgetCard.css'

/**
 * IA do Didax neste mês (DIDAX-COM-003 §6): a franquia que a Didax libera para
 * a escola secando, em percentual. Só para a gestão; sem franquia, sem
 * permissão ou com erro, o cartão não aparece (não é o assunto da tela).
 */
export default function AIBudgetCard() {
  const { data, error } = useAsync((signal) => getAIBudget(signal))
  if (error) return null
  const view = aiBudgetView(data)
  if (!view) return null

  return (
    <section className={`card ai-budget ai-budget--${view.tone}`} aria-labelledby="ai-budget-title">
      <header className="ai-budget__head">
        <h2 id="ai-budget-title" className="ai-budget__title">IA do Didax neste mês</h2>
        <span className="ai-budget__resets">{view.resets}</span>
      </header>
      <div
        className="ai-budget__track"
        role="progressbar"
        aria-label="IA do mês usada"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={view.bar}
        aria-valuetext={`${view.used}. ${view.forecast}.`}
      >
        <div className="ai-budget__fill" style={{ width: `${view.bar}%` }} />
      </div>
      <p className="ai-budget__line">
        <strong>{view.used}</strong>
        <span aria-hidden="true"> · </span>
        <span>{view.forecast}</span>
      </p>
      {view.alert && <Banner tone={view.tone === 'danger' ? 'error' : 'warning'} autoCloseMs={0}>{view.alert}</Banner>}
      <p className="ai-budget__note">Vale para toda a IA do Didax, exceto o Letramento, que usa o pacote de correções.</p>
    </section>
  )
}
