import { useMemo } from 'react'
import { useLocation } from 'react-router-dom'

import { roleFromPath } from '../lib/rolePath.js'

/**
 * Papel/área atual (professor / coordenador / aluno), sempre derivado da URL.
 * Não depende de Provider — seguro em qualquer rota sob o Router.
 */
export function useRole() {
  const { pathname } = useLocation()
  return useMemo(() => roleFromPath(pathname), [pathname])
}

/** Mantido por compatibilidade; o papel vem da URL via useRole. */
export function RoleProvider({ children }) {
  return children
}

/** Atalho: áreas coordenador e aluno são somente leitura para mutações. */
export function useReadOnly() {
  return useRole().readOnly
}
