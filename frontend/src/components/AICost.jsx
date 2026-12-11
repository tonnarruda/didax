import { useAICredits } from '../hooks/useAICredits.jsx'
import { IconSparkles } from './icons/Icons.jsx'
import { actionCostLabel, flowCostLabel, quantityCostLabel } from '../lib/aiCredits.js'
import './AICost.css'

/**
 * Custo de uma ação de IA, ao lado do botão que a dispara. O valor vem do
 * servidor; sem ele (aluno, módulo desligado), não mostra nada.
 *
 * next: o fluxo cobra de novo numa etapa seguinte (ex.: perguntas agora, plano
 * depois); mostra o total das duas. charged=false: esta etapa não vai cobrar
 * (resultado reaproveitado), só a seguinte entra na soma. quantity: questões
 * pedidas, para a ação cobrada por lote mostrar o total ("8 créditos (20 questões)").
 * title: troca a dica padrão, quando o fluxo com next não é um plano.
 */
export default function AICost({ feature, next, charged = true, quantity, title: customTitle, className = '' }) {
  const { data } = useAICredits()
  const costs = data?.credits_per_action
  const n = costs?.[feature]
  let label
  if (next) {
    label = flowCostLabel(charged ? n : 0, costs?.[next])
  } else if (Number.isFinite(n)) {
    label = quantity ? quantityCostLabel(feature, quantity, costs, data?.credits_per_units) : actionCostLabel(feature, costs, data?.credits_per_units)
  }
  if (!label) return null
  const title =
    customTitle || (next ? 'Quanto o plano inteiro desconta dos seus créditos de IA' : 'Quanto esta ação desconta dos seus créditos de IA')
  // Só informação: texto sem fundo, sem foco e sem clique, para não parecer botão.
  return (
    <span className={`ai-cost ${className}`.trim()} title={title}>
      <IconSparkles aria-hidden="true" />
      {label}
    </span>
  )
}
