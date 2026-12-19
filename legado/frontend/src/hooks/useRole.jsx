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
    // Direção (F1-01): área própria, só leitura da escola inteira.
    const isDirector = role === 'diretor'
    // Coordenação com turmas atribuídas (F1-01b) vê só elas.
    const scoped = isCoordinator && Boolean(user?.scoped)
    const area = isStudent ? 'aluno' : isCoordinator ? 'coordenador' : isDirector ? 'diretor' : 'professor'
    return {
      area,
      isCoordinator,
      isStudent,
      isDirector,
      readOnly: isCoordinator || isStudent || isDirector,
      scoped,
      /** "da escola" ou, com recorte, "das suas turmas" (subtítulos de lista). */
      scopeLabel: scoped ? 'das suas turmas' : 'da escola',
      basePath: { coordenador: '/coordenador', aluno: '/aluno', diretor: '/diretor' }[area] ?? '',
      href: (path) => hrefForRole(area, path),
    }
  }, [role, user?.scoped])
}

/** Mantido por compatibilidade. */
export function RoleProvider({ children }) {
  return children
}

/** Atalho: áreas coordenador e aluno são somente leitura para mutações. */
export function useReadOnly() {
  return useRole().readOnly
}
