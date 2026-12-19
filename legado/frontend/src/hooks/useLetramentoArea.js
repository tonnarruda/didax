import { useCallback } from 'react'
import { useLocation } from 'react-router-dom'

import { useRole } from './useRole.jsx'

/**
 * Em que seção do Letramento a tela está: Redação ENEM ou Produção Textual.
 * Tudo do ENEM (propostas, atividades, correções) mora em /letramento/redacao-enem;
 * as mesmas telas servem às duas seções, e os links seguem a seção atual.
 * `path` é estável entre renders (pode entrar em dependências de efeito).
 */
export function useLetramentoArea() {
  const { pathname } = useLocation()
  const { href } = useRole()
  const area = pathname.includes('/letramento/redacao-enem') ? 'redacao-enem' : 'producao-textual'
  const path = useCallback((sub = '', a = area) => href(`/letramento/${a}${sub}`), [href, area])
  return { area, enem: area === 'redacao-enem', path }
}
