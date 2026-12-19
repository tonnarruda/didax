/** "Limites desta versão" (§3.5): o que o backoffice não faz. */
export function ScopeLimits() {
  return (
    <p className="notice" role="note">
      Cada funcionalidade usa um único provedor e modelo: o escolhido em Configuração de funcionalidades ou, sem escolha, o padrão da API. Não há troca
      automática de provedor nem fallback (se o provedor falhar, a funcionalidade falha), nem roteamento inteligente, escolha automática do modelo mais barato,
      balanceamento de chamadas ou comparação automática de qualidade.
    </p>
  )
}
