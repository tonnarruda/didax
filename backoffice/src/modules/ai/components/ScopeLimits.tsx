/** "Limites desta versão" (§3.5): o que o backoffice não faz. */
export function ScopeLimits() {
  return (
    <p className="notice" role="note">
      Nesta versão não há roteamento inteligente, escolha automática do modelo mais barato, fallback automático, balanceamento de chamadas nem comparação
      automática de qualidade. Cada funcionalidade usa um modelo fixo, definido na configuração da API.
    </p>
  )
}
