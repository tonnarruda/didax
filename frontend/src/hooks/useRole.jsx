import { useMemo } from 'react'

import { useAuth } from './useAuth.jsx'
import { hrefForRole } from '../lib/rolePath.js'

/**
 * Papel/área atual — vem da sessão JWT (diretório da escola), não da URL.
 */
export function useRole() {
  const { user } = useAuth()
  const role = user?.role ?? 'professor'
  return useMemo(() => {
    const isCoordinator = role === 'coordenador'
    const isStudent = role === 'aluno'
    const area = isStudent ? 'aluno' : isCoordinator ? 'coordenador' : 'professor'
    return {
      area,
      isCoordinator,
      isStudent,
      readOnly: isCoordinator || isStudent,
      basePath: isStudent ? '/aluno' : isCoordinator ? '/coordenador' : '',
      href: (path) => hrefForRole(area, path),
    }
  }, [role])
}

/** Mantido por compatibilidade. */
export function RoleProvider({ children }) {
  return children
}

/** Atalho: áreas coordenador e aluno são somente leitura para mutações. */
export function useReadOnly() {
  return useRole().readOnly
}
