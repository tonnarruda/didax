/**
 * Aviso padrão das telas financeiras (§3.6): o custo de IA é estimado pelo
 * preço de lista e pelo câmbio; receita contratada não é valor recebido; a
 * margem de contribuição não é resultado líquido.
 */
export function EstimateNotice({ exchange = true }: { exchange?: boolean }) {
  return (
    <p className="notice" role="note">
      Valores <strong>estimados</strong>: o custo de IA vem do consumo reportado pela Anthropic, a preço de lista em US$
      {exchange ? ', convertido em reais pela cotação do cadastro de câmbio em vigor em cada dia' : ''}. Receita contratada é o valor
      mensal dos contratos, não o valor recebido. Margem de contribuição = receita contratada − custos variáveis de IA; não é o resultado líquido da DIDAX.
    </p>
  )
}
