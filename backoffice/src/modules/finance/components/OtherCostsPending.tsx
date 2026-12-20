import { PendingFeature } from '@/components'

/** "Outros custos variáveis" (§3.6) não têm cadastro nem API no backend. */
export function OtherCostsPending() {
  return (
    <PendingFeature
      title="Outros custos variáveis"
      reason="O backend só mede o custo de IA. Não há cadastro nem API para outros custos variáveis (infraestrutura, meios de pagamento etc.), então eles não entram na margem mostrada aqui."
      phase="Fase 5 — Financeiro e Custos (depende da especificação Financeiro e Custos v1.1, que não está no repositório)"
    />
  )
}
