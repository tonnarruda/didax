import { useAICredits } from '../hooks/useAICredits.jsx'
import { IconSparkles } from './icons/Icons.jsx'
import { AI_ACTIONS, costLabel } from '../lib/aiCredits.js'
import './AICost.css'

/**
 * Custo de uma ação de IA, ao lado do botão que a dispara. O valor vem do
 * servidor; sem ele (aluno, módulo desligado), não mostra nada.
 */
export default function AICost({ feature, className = '' }) {
  const { data } = useAICredits()
  const n = data?.credits_per_action?.[feature]
  if (!Number.isFinite(n)) return null
  const perFile = AI_ACTIONS.find((a) => a.feature === feature)?.perFile
  // Só informação: texto sem fundo, sem foco e sem clique, para não parecer botão.
  return (
    <span className={`ai-cost ${className}`.trim()} title="Quanto esta ação desconta dos seus créditos de IA">
      <IconSparkles aria-hidden="true" />
      {costLabel(n, perFile)}
    </span>
  )
}
