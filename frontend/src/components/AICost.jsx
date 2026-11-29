import { useAICredits } from '../hooks/useAICredits.jsx'
import { IconSparkles } from './icons/Icons.jsx'
import { AI_ACTIONS, costLabel, flowCostLabel } from '../lib/aiCredits.js'
import './AICost.css'

/**
 * Custo de uma ação de IA, ao lado do botão que a dispara. O valor vem do
 * servidor; sem ele (aluno, módulo desligado), não mostra nada.
 *
 * next: o fluxo cobra de novo numa etapa seguinte (ex.: perguntas agora, plano
 * depois); mostra o total das duas. charged=false: esta etapa não vai cobrar
 * (resultado reaproveitado), só a seguinte entra na soma.
 */
export default function AICost({ feature, next, charged = true, className = '' }) {
  const { data } = useAICredits()
  const costs = data?.credits_per_action
  const n = costs?.[feature]
  let label
  if (next) {
    label = flowCostLabel(charged ? n : 0, costs?.[next])
  } else if (Number.isFinite(n)) {
    label = costLabel(n, AI_ACTIONS.find((a) => a.feature === feature)?.perFile)
  }
  if (!label) return null
  const title = next ? 'Quanto o plano inteiro desconta dos seus créditos de IA' : 'Quanto esta ação desconta dos seus créditos de IA'
  // Só informação: texto sem fundo, sem foco e sem clique, para não parecer botão.
  return (
    <span className={`ai-cost ${className}`.trim()} title={title}>
      <IconSparkles aria-hidden="true" />
      {label}
    </span>
  )
}
